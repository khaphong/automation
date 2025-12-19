package gui

import (
	"fmt"
	"go_auto/pkg/browser"
	"go_auto/pkg/recorder"
	"go_auto/pkg/replayer"
	"image/color"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

type AppGUI struct {
	app            fyne.App
	window         fyne.Window
	browserManager *browser.BrowserManager
	recorder       *recorder.Recorder

	// State
	isRecording          bool
	profileName          string
	savePath             string
	profiles             []string
	selectedProfileIndex widget.ListItemID
	selectedProfiles     map[string]bool // For checkboxes

	// Per-profile state
	profileScripts  map[string]string                  // Profile Name -> Script Path
	profilePorts    map[string]int                     // Profile Name -> Port (if open)
	profileProxies  map[string]string                  // Profile Name -> Proxy
	profileHeadless map[string]bool                    // Profile Name -> Headless
	profileStatus   map[string]string                  // Profile Name -> Status (Open, Handling, Closed)
	activeBrowsers  map[string]*browser.BrowserManager // Profile Name -> Browser Manager

	// UI Components
	statusLabel        *widget.Label
	recordBtn          *widget.Button
	profileList        *widget.List
	selectAllCheck     *widget.Check
	maxConcurrentEntry *widget.Entry
	windowWidthEntry   *widget.Entry
	windowHeightEntry  *widget.Entry
	windowColsEntry    *widget.Entry
}

func NewAppGUI() *AppGUI {
	a := app.NewWithID("com.daokhaphong.goauto")
	w := a.NewWindow("Go Auto Automation")
	w.Resize(fyne.NewSize(1100, 600))

	return &AppGUI{
		app:                  a,
		window:               w,
		recorder:             recorder.NewRecorder(),
		savePath:             "scenario.json", // Default
		selectedProfileIndex: -1,
		selectedProfiles:     make(map[string]bool),
		profileScripts:       make(map[string]string),
		profilePorts:         make(map[string]int),
		profileProxies:       make(map[string]string),
		profileHeadless:      make(map[string]bool),
		profileStatus:        make(map[string]string),
		activeBrowsers:       make(map[string]*browser.BrowserManager),
	}
}

func (g *AppGUI) Run() {
	g.setupUI()
	g.window.ShowAndRun()
}

func (g *AppGUI) refreshProfileList() {
	cwd, _ := filepath.Abs(".")
	profilesDir := filepath.Join(cwd, "profiles")
	os.MkdirAll(profilesDir, 0755)

	entries, _ := os.ReadDir(profilesDir)
	g.profiles = []string{}
	for _, entry := range entries {
		if entry.IsDir() {
			name := entry.Name()
			g.profiles = append(g.profiles, name)

			// Load proxy
			proxyPath := filepath.Join(profilesDir, name, "proxy.txt")
			if content, err := os.ReadFile(proxyPath); err == nil {
				g.profileProxies[name] = string(content)
			} else {
				g.profileProxies[name] = ""
			}

			// Load headless
			headlessPath := filepath.Join(profilesDir, name, "headless.txt")
			if content, err := os.ReadFile(headlessPath); err == nil {
				g.profileHeadless[name] = string(content) == "true"
			} else {
				g.profileHeadless[name] = false
			}

			// Load script
			scriptPath := filepath.Join(profilesDir, name, "script.txt")
			if content, err := os.ReadFile(scriptPath); err == nil {
				g.profileScripts[name] = string(content)
			} else {
				g.profileScripts[name] = ""
			}

			// Initialize status
			if _, ok := g.profileStatus[name]; !ok {
				g.profileStatus[name] = ""
			}
		}
	}
	g.selectedProfileIndex = -1
	g.selectedProfiles = make(map[string]bool)
	if g.selectAllCheck != nil {
		g.selectAllCheck.SetChecked(false)
	}

	if g.profileList != nil {
		g.profileList.Refresh()
	}
}

func (g *AppGUI) selectProfile(name string) {
	g.profileName = name
	cwd, _ := filepath.Abs(".")
	profilePath := filepath.Join(cwd, "profiles", name)

	// If already open, use existing port
	port := 9222
	if p, ok := g.profilePorts[name]; ok && p > 0 {
		port = p
	}

	g.browserManager = browser.NewBrowserManager(profilePath, port)
	g.browserManager.CreateProfile("")
	g.statusLabel.SetText(fmt.Sprintf("Profile '%s' selected (Port: %d)", name, port))
}

func (g *AppGUI) deleteProfile(name string) {
	cwd, _ := filepath.Abs(".")
	profilePath := filepath.Join(cwd, "profiles", name)
	os.RemoveAll(profilePath)

	delete(g.profileScripts, name)
	delete(g.profilePorts, name)

	g.refreshProfileList()
	if g.profileName == name {
		g.profileName = ""
		g.browserManager = nil
		g.statusLabel.SetText("Profile deleted")
	}
}

func (g *AppGUI) setupUI() {
	g.statusLabel = widget.NewLabel("Ready")
	g.statusLabel.Truncation = fyne.TextTruncateEllipsis
	g.refreshProfileList()

	// Left Panel: Profile Management
	g.profileList = widget.NewList(
		func() int { return len(g.profiles) },
		func() fyne.CanvasObject {
			// Background rectangle
			bg := canvas.NewRectangle(color.Transparent)

			// Components
			check := widget.NewCheck("", nil)

			label := widget.NewLabel("Template Profile Name")
			label.TextStyle = fyne.TextStyle{Bold: true}
			label.Truncation = fyne.TextTruncateEllipsis
			labelContainer := container.NewGridWrap(fyne.NewSize(200, 36), label)

			statusLabel := widget.NewLabel("Handling")
			statusContainer := container.NewGridWrap(fyne.NewSize(80, 36), statusLabel)

			headlessCheck := widget.NewCheck("", nil)
			headlessContainer := container.NewGridWrap(fyne.NewSize(100, 36), container.NewCenter(headlessCheck))

			proxyEntry := widget.NewEntry()
			proxyEntry.SetPlaceHolder("")
			proxyContainer := container.NewGridWrap(fyne.NewSize(150, 36), proxyEntry)

			scriptBtn := widget.NewButton("Select", nil)
			scriptContainer := container.NewGridWrap(fyne.NewSize(150, 36), scriptBtn)

			// Layout: Check | Label | Spacer | Sep | Status | Sep | Headless | Sep | Proxy | Sep | Script
			content := container.NewHBox(
				check,
				labelContainer,
				layout.NewSpacer(),
				widget.NewSeparator(),
				statusContainer,
				widget.NewSeparator(),
				headlessContainer,
				widget.NewSeparator(),
				proxyContainer,
				widget.NewSeparator(),
				scriptContainer,
			)

			return container.NewMax(bg, content)
		},
		func(i widget.ListItemID, o fyne.CanvasObject) {
			name := g.profiles[i]

			// Unpack
			maxContainer := o.(*fyne.Container)
			bg := maxContainer.Objects[0].(*canvas.Rectangle)
			contentHBox := maxContainer.Objects[1].(*fyne.Container)

			// Zebra Striping & Selection
			isSelected := i == g.selectedProfileIndex || g.selectedProfiles[name]

			if isSelected {
				bg.FillColor = theme.SelectionColor()
			} else if i%2 == 0 {
				bg.FillColor = color.NRGBA{R: 0, G: 0, B: 0, A: 20}
			} else {
				bg.FillColor = color.Transparent
			}
			bg.Refresh()

			// Identify components by index in HBox
			// 0: Check
			// 1: LabelContainer
			// 2: Spacer
			// 3: Separator
			// 4: StatusContainer
			// 5: Separator
			// 6: HeadlessContainer
			// 7: Separator
			// 8: ProxyContainer
			// 9: Separator
			// 10: ScriptContainer

			check := contentHBox.Objects[0].(*widget.Check)

			labelContainer := contentHBox.Objects[1].(*fyne.Container)
			label := labelContainer.Objects[0].(*widget.Label)

			statusContainer := contentHBox.Objects[4].(*fyne.Container)
			statusLabel := statusContainer.Objects[0].(*widget.Label)

			headlessContainer := contentHBox.Objects[6].(*fyne.Container)
			headlessCheck := headlessContainer.Objects[0].(*fyne.Container).Objects[0].(*widget.Check)

			proxyContainer := contentHBox.Objects[8].(*fyne.Container)
			proxyEntry := proxyContainer.Objects[0].(*widget.Entry)

			scriptContainer := contentHBox.Objects[10].(*fyne.Container)
			scriptBtn := scriptContainer.Objects[0].(*widget.Button)

			// Set values
			label.SetText(name)
			statusLabel.SetText(g.profileStatus[name])

			check.SetChecked(g.selectedProfiles[name])
			check.OnChanged = func(checked bool) {
				g.selectedProfiles[name] = checked
				if checked {
					g.selectedProfileIndex = i
					g.selectProfile(name)
				}
				g.profileList.Refresh()
			}

			headlessCheck.SetChecked(g.profileHeadless[name])
			headlessCheck.OnChanged = func(checked bool) {
				g.profileHeadless[name] = checked
				cwd, _ := filepath.Abs(".")
				headlessPath := filepath.Join(cwd, "profiles", name, "headless.txt")
				val := "false"
				if checked {
					val = "true"
				}
				os.WriteFile(headlessPath, []byte(val), 0644)
			}

			proxyEntry.SetText(g.profileProxies[name])
			proxyEntry.OnChanged = func(text string) {
				g.profileProxies[name] = text
				cwd, _ := filepath.Abs(".")
				proxyPath := filepath.Join(cwd, "profiles", name, "proxy.txt")
				os.WriteFile(proxyPath, []byte(text), 0644)
			}

			// Show script name
			scriptText := "Select"
			if path, ok := g.profileScripts[name]; ok && path != "" {
				base := filepath.Base(path)
				if len(base) > 15 {
					scriptText = base[:12] + "..."
				} else {
					scriptText = base
				}
			}
			scriptBtn.SetText(scriptText)

			scriptBtn.OnTapped = func() {
				dialog.ShowFileOpen(func(reader fyne.URIReadCloser, err error) {
					if err != nil || reader == nil {
						return
					}
					path := reader.URI().Path()
					g.profileScripts[name] = path

					// Save script path
					cwd, _ := filepath.Abs(".")
					scriptPath := filepath.Join(cwd, "profiles", name, "script.txt")
					os.WriteFile(scriptPath, []byte(path), 0644)

					g.profileList.Refresh()
				}, g.window)
			}
		},
	)

	g.profileList.OnSelected = func(id widget.ListItemID) {
		if id >= 0 && id < len(g.profiles) {
			name := g.profiles[id]
			// Toggle selection
			g.selectedProfiles[name] = !g.selectedProfiles[name]
			g.profileList.Refresh()
			// Unselect to allow re-clicking the same row to toggle
			g.profileList.Unselect(id)
		}
	}

	// Header with Select All
	g.selectAllCheck = widget.NewCheck("", func(checked bool) {
		for _, p := range g.profiles {
			g.selectedProfiles[p] = checked
		}
		g.profileList.Refresh()
	})

	createProfileBtn := widget.NewButtonWithIcon("New Profile", theme.ContentAddIcon(), func() {
		entry := widget.NewEntry()
		dialog.ShowForm("Create New Profile", "Create", "Cancel",
			[]*widget.FormItem{widget.NewFormItem("Name", entry)},
			func(confirm bool) {
				if confirm && entry.Text != "" {
					cwd, _ := filepath.Abs(".")
					profilePath := filepath.Join(cwd, "profiles")
					bm := browser.NewBrowserManager(profilePath, 9222)
					if err := bm.CreateProfile(entry.Text); err != nil {
						dialog.ShowError(err, g.window)
					} else {
						g.refreshProfileList()
					}
				}
			}, g.window)
	})

	assignScriptBtn := widget.NewButtonWithIcon("Assign Script", theme.DocumentIcon(), func() {
		count := 0
		for _, selected := range g.selectedProfiles {
			if selected {
				count++
			}
		}
		if count == 0 {
			dialog.ShowInformation("Info", "Please select profiles to assign script.", g.window)
			return
		}

		dialog.ShowFileOpen(func(reader fyne.URIReadCloser, err error) {
			if err != nil || reader == nil {
				return
			}
			path := reader.URI().Path()
			for name, selected := range g.selectedProfiles {
				if selected {
					g.profileScripts[name] = path

					// Save script path
					cwd, _ := filepath.Abs(".")
					scriptPath := filepath.Join(cwd, "profiles", name, "script.txt")
					os.WriteFile(scriptPath, []byte(path), 0644)
				}
			}
			g.profileList.Refresh()
			dialog.ShowInformation("Success", fmt.Sprintf("Assigned script to %d profiles.", count), g.window)
		}, g.window)
	})

	openSelectedBtn := widget.NewButtonWithIcon("Open Selected", theme.LoginIcon(), func() {
		count := 0
		for _, selected := range g.selectedProfiles {
			if selected {
				count++
			}
		}
		if count == 0 {
			dialog.ShowInformation("Info", "Please select profiles to open.", g.window)
			return
		}

		for i, name := range g.profiles {
			if g.selectedProfiles[name] {
				// Open specific profile
				cwd, _ := filepath.Abs(".")
				profilePath := filepath.Join(cwd, "profiles", name)

				// Determine port
				port := 9222 + i
				g.profilePorts[name] = port

				bm := browser.NewBrowserManager(profilePath, port)
				bm.Proxy = g.profileProxies[name]
				bm.Headless = g.profileHeadless[name]
				bm.CreateProfile("")

				g.profileStatus[name] = "Open"
				g.activeBrowsers[name] = bm
				g.profileList.Refresh()

				if err := bm.OpenEdge(); err != nil {
					fmt.Printf("Error opening %s: %v\n", name, err)
					g.profileStatus[name] = "Error"
					delete(g.activeBrowsers, name)
					g.profileList.Refresh()
				} else {
					// Set the last opened one as active for recording (if needed)
					g.browserManager = bm
				}
			}
		}
	})

	closeSelectedBtn := widget.NewButtonWithIcon("Close Selected", theme.CancelIcon(), func() {
		count := 0
		for _, selected := range g.selectedProfiles {
			if selected {
				count++
			}
		}
		if count == 0 {
			dialog.ShowInformation("Info", "Please select profiles to close.", g.window)
			return
		}

		for name, selected := range g.selectedProfiles {
			if selected {
				if bm, ok := g.activeBrowsers[name]; ok {
					if err := bm.Close(); err != nil {
						fmt.Printf("Error closing %s: %v\n", name, err)
					}
					delete(g.activeBrowsers, name)
					g.profileStatus[name] = "Closed"
				} else {
					// Try to kill by port if we have it?
					// For now just mark closed if we don't have the handle
					g.profileStatus[name] = "Closed"
				}
			}
		}
		g.profileList.Refresh()
	})

	runSelectedBtn := widget.NewButtonWithIcon("Run Selected", theme.MediaPlayIcon(), func() {
		// Collect tasks first
		type task struct {
			name   string
			index  int
			script string
		}
		var tasks []task

		for i, name := range g.profiles {
			if g.selectedProfiles[name] {
				scriptPath := g.profileScripts[name]
				if scriptPath == "" {
					continue
				}
				tasks = append(tasks, task{name: name, index: i, script: scriptPath})
			}
		}

		if len(tasks) == 0 {
			dialog.ShowInformation("Info", "No profiles selected or scripts assigned.", g.window)
			return
		}

		maxThreads, _ := strconv.Atoi(g.maxConcurrentEntry.Text)
		if maxThreads < 1 {
			maxThreads = 1
		}

		winW, _ := strconv.Atoi(g.windowWidthEntry.Text)
		if winW < 100 {
			winW = 400
		}
		winH, _ := strconv.Atoi(g.windowHeightEntry.Text)
		if winH < 100 {
			winH = 600
		}

		cols, _ := strconv.Atoi(g.windowColsEntry.Text)
		if cols < 1 {
			cols = 3
		}

		dialog.ShowInformation("Started", fmt.Sprintf("Started automation for %d profiles (Max %d concurrent).", len(tasks), maxThreads), g.window)

		go func() {
			var wg sync.WaitGroup
			sem := make(chan int, maxThreads) // Use int to pass slot ID

			// Initialize slots
			for i := 0; i < maxThreads; i++ {
				sem <- i
			}

			for _, t := range tasks {
				wg.Add(1)
				slotID := <-sem // Acquire slot

				go func(t task, slot int) {
					defer wg.Done()
					defer func() { sem <- slot }() // Release slot

					// Update status
					g.profileStatus[t.name] = "Open"
					g.profileList.Refresh()

					// 1. Determine Port
					port := 9222 + t.index

					// 2. Open Browser (if not already open)
					cwd, _ := filepath.Abs(".")
					profilePath := filepath.Join(cwd, "profiles", t.name)
					bm := browser.NewBrowserManager(profilePath, port)
					bm.Proxy = g.profileProxies[t.name]
					bm.Headless = g.profileHeadless[t.name]

					// Store active browser
					g.activeBrowsers[t.name] = bm

					// Calculate Window Position
					row := slot / cols
					col := slot % cols

					// Add padding to avoid overlap (e.g. window borders/shadows)
					padding := 10
					posX := col * (winW + padding)
					posY := row * (winH + padding)

					bm.WindowSize = fmt.Sprintf("%d,%d", winW, winH)
					bm.WindowPos = fmt.Sprintf("%d,%d", posX, posY)

					// Start browser
					if err := bm.OpenEdge(); err != nil {
						fmt.Printf("Failed to open browser for %s: %v\n", t.name, err)
						g.profileStatus[t.name] = "Error"
						delete(g.activeBrowsers, t.name)
						g.profileList.Refresh()
						return
					}

					// Wait for port to be ready
					ready := false
					for i := 0; i < 20; i++ {
						conn, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), 500*time.Millisecond)
						if err == nil {
							conn.Close()
							ready = true
							break
						}
						time.Sleep(500 * time.Millisecond)
					}

					if !ready {
						fmt.Printf("Timeout waiting for browser port %d on profile %s\n", port, t.name)
						g.profileStatus[t.name] = "Timeout"
						delete(g.activeBrowsers, t.name)
						g.profileList.Refresh()
						return
					}

					// 3. Run Replayer
					g.profileStatus[t.name] = "Handling"
					g.profileList.Refresh()
					fmt.Printf("Running script %s on profile %s (Port %d)\n", t.script, t.name, port)
					if err := replayer.Replay(t.script, port); err != nil {
						fmt.Printf("Error running profile %s: %v\n", t.name, err)
						g.profileStatus[t.name] = "Failed"
					} else {
						fmt.Printf("Finished profile %s\n", t.name)
						g.profileStatus[t.name] = "Done"
					}
					g.profileList.Refresh()

					// 4. Close Browser after delay
					time.Sleep(2 * time.Second)
					if err := bm.Close(); err != nil {
						fmt.Printf("Error closing browser for %s: %v\n", t.name, err)
					} else {
						fmt.Printf("Closed browser for %s\n", t.name)
					}
					g.profileStatus[t.name] = "Closed"
					delete(g.activeBrowsers, t.name)
					g.profileList.Refresh()
				}(t, slotID)
			}
			wg.Wait()
			fmt.Println("All profiles finished.")
		}()
	})

	deleteSelectedBtn := widget.NewButtonWithIcon("Delete Selected", theme.DeleteIcon(), func() {
		count := 0
		for _, selected := range g.selectedProfiles {
			if selected {
				count++
			}
		}
		if count == 0 {
			dialog.ShowInformation("Delete Selected", "No profiles selected.", g.window)
			return
		}

		dialog.ShowConfirm("Delete Selected", fmt.Sprintf("Are you sure you want to delete %d profiles?", count), func(b bool) {
			if b {
				// Collect names first to avoid map iteration issues while deleting
				toDelete := []string{}
				for name, selected := range g.selectedProfiles {
					if selected {
						toDelete = append(toDelete, name)
					}
				}

				for _, name := range toDelete {
					g.deleteProfile(name)
				}
				g.selectAllCheck.SetChecked(false)
			}
		}, g.window)
	})

	// Header Labels
	nameLabel := widget.NewLabel("Name")
	nameLabel.TextStyle = fyne.TextStyle{Bold: true}
	nameContainer := container.NewGridWrap(fyne.NewSize(200, 36), nameLabel)

	statusLabel := widget.NewLabel("Status")
	statusLabel.TextStyle = fyne.TextStyle{Bold: true}
	statusContainer := container.NewGridWrap(fyne.NewSize(80, 36), statusLabel)

	headlessLabel := widget.NewLabel("Headless")
	headlessLabel.TextStyle = fyne.TextStyle{Bold: true}
	headlessContainer := container.NewGridWrap(fyne.NewSize(100, 36), headlessLabel)

	proxyLabel := widget.NewLabel("Proxy")
	proxyLabel.TextStyle = fyne.TextStyle{Bold: true}
	proxyContainer := container.NewGridWrap(fyne.NewSize(150, 36), proxyLabel)

	scriptLabel := widget.NewLabel("Script")
	scriptLabel.TextStyle = fyne.TextStyle{Bold: true}
	scriptContainer := container.NewGridWrap(fyne.NewSize(150, 36), scriptLabel)

	header := container.NewHBox(
		g.selectAllCheck,
		nameContainer,
		layout.NewSpacer(),
		widget.NewSeparator(),
		statusContainer,
		widget.NewSeparator(),
		headlessContainer,
		widget.NewSeparator(),
		proxyContainer,
		widget.NewSeparator(),
		scriptContainer,
	)

	leftPanel := container.NewBorder(
		header,
		nil,
		nil,
		nil,
		g.profileList,
	)

	// Right Panel: Actions

	// Max Concurrent Input
	maxConcurrentLabel := widget.NewLabel("Max Threads:")
	g.maxConcurrentEntry = widget.NewEntry()
	g.maxConcurrentEntry.SetText("5")
	maxConcurrentRow := container.NewBorder(nil, nil, maxConcurrentLabel, nil, g.maxConcurrentEntry)

	// Window Size Input
	g.windowWidthEntry = widget.NewEntry()
	g.windowWidthEntry.SetText("400")
	g.windowWidthEntry.SetPlaceHolder("Width")

	g.windowHeightEntry = widget.NewEntry()
	g.windowHeightEntry.SetText("600")
	g.windowHeightEntry.SetPlaceHolder("Height")

	g.windowColsEntry = widget.NewEntry()
	g.windowColsEntry.SetText("3")
	g.windowColsEntry.SetPlaceHolder("Cols")

	windowSizeRow := container.NewHBox(
		widget.NewLabel("Size:"),
		container.NewGridWrap(fyne.NewSize(70, 36), g.windowWidthEntry),
		widget.NewLabel("x"),
		container.NewGridWrap(fyne.NewSize(70, 36), g.windowHeightEntry),
		widget.NewLabel("Cols:"),
		container.NewGridWrap(fyne.NewSize(50, 36), g.windowColsEntry),
	)

	// File Selection (Global - for recording)
	fileEntry := widget.NewEntry()
	fileEntry.SetText(g.savePath)
	fileEntry.OnChanged = func(s string) { g.savePath = s }

	fileSelectBtn := widget.NewButtonWithIcon("Select File (Record)", theme.FileIcon(), func() {
		dialog.ShowFileSave(func(writer fyne.URIWriteCloser, err error) {
			if err != nil || writer == nil {
				return
			}
			g.savePath = writer.URI().Path()
			fileEntry.SetText(g.savePath)
		}, g.window)
	})

	fileSelectionRow := container.NewBorder(nil, nil, nil, fileSelectBtn, fileEntry)

	// Record Button
	g.recordBtn = widget.NewButtonWithIcon("Record (Active Profile)", theme.MediaRecordIcon(), func() {
		if g.isRecording {
			if err := g.recorder.StopRecording(g.savePath); err != nil {
				dialog.ShowError(err, g.window)
			}
			g.isRecording = false
			g.recordBtn.SetText("Record (Active Profile)")
			g.statusLabel.SetText("Recording saved to " + g.savePath)
		} else {
			if g.browserManager == nil {
				dialog.ShowError(fmt.Errorf("please open a browser first"), g.window)
				return
			}
			if err := g.recorder.StartRecording(g.browserManager.Port); err != nil {
				dialog.ShowError(err, g.window)
				return
			}
			g.isRecording = true
			g.recordBtn.SetText("Stop Recording")
			g.statusLabel.SetText(fmt.Sprintf("Recording on port %d...", g.browserManager.Port))
		}
	})

	rightPanel := container.NewVBox(
		widget.NewLabel("Actions"),
		maxConcurrentRow,
		windowSizeRow,
		fileSelectionRow,
		g.recordBtn,
		widget.NewSeparator(),
		createProfileBtn,
		assignScriptBtn,
		openSelectedBtn,
		closeSelectedBtn,
		runSelectedBtn,
		deleteSelectedBtn,
		layout.NewSpacer(),
		g.statusLabel,
	)

	// Split Container
	split := container.NewHSplit(leftPanel, rightPanel)
	split.SetOffset(0.7)

	g.window.SetContent(split)
}
