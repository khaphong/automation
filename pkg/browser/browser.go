package browser

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

type BrowserManager struct {
	ProfilePath string
	Port        int
	Proxy       string
	Headless    bool
	WindowSize  string // "width,height"
	WindowPos   string // "x,y"
	Cmd         *exec.Cmd
}

func NewBrowserManager(profilePath string, port int) *BrowserManager {
	return &BrowserManager{
		ProfilePath: profilePath,
		Port:        port,
	}
}

func (bm *BrowserManager) OpenEdge() error {
	var edgePath string
	switch runtime.GOOS {
	case "darwin":
		edgePath = "/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge"
	case "windows":
		edgePath = "C:\\Program Files (x86)\\Microsoft\\Edge\\Application\\msedge.exe" // Common path
	default:
		return fmt.Errorf("unsupported OS")
	}

	args := []string{
		fmt.Sprintf("--remote-debugging-port=%d", bm.Port),
		fmt.Sprintf("--user-data-dir=%s", bm.ProfilePath),
		"--no-first-run",
		"--no-default-browser-check",
	}

	if bm.Proxy != "" {
		args = append(args, fmt.Sprintf("--proxy-server=%s", bm.Proxy))
	}

	if bm.Headless {
		args = append(args, "--headless")
	}

	if bm.WindowSize != "" {
		args = append(args, fmt.Sprintf("--window-size=%s", bm.WindowSize))
	}
	if bm.WindowPos != "" {
		args = append(args, fmt.Sprintf("--window-position=%s", bm.WindowPos))
	}

	bm.Cmd = exec.Command(edgePath, args...)
	// Don't wait for it, just start it
	return bm.Cmd.Start()
}

func (bm *BrowserManager) Close() error {
	if bm.Cmd != nil && bm.Cmd.Process != nil {
		return bm.Cmd.Process.Kill()
	}
	return nil
}

func (bm *BrowserManager) CreateProfile(name string) error {
	// In this context, creating a profile is just ensuring the directory exists
	// The browser will create the files when it starts
	// If name is empty, use the ProfilePath directly
	var path string
	if name == "" {
		path = bm.ProfilePath
	} else {
		path = filepath.Join(bm.ProfilePath, name)
	}
	return os.MkdirAll(path, 0755)
}
