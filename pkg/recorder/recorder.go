package recorder

import (
	"context"
	"encoding/json"
	"fmt"
	"go_auto/pkg/models"
	"os"
	"sync"

	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/chromedp"
)

type Recorder struct {
	ctx             context.Context
	cancel          context.CancelFunc
	recordedActions []models.ActionData
	mu              sync.Mutex
	url             string
}

func NewRecorder() *Recorder {
	return &Recorder{
		recordedActions: make([]models.ActionData, 0),
	}
}

func (r *Recorder) StartRecording(port int) error {
	// Connect to existing browser
	allocCtx, cancel := chromedp.NewRemoteAllocator(context.Background(), fmt.Sprintf("ws://127.0.0.1:%d", port))

	ctx, ctxCancel := chromedp.NewContext(allocCtx)

	r.ctx = ctx
	r.cancel = func() {
		ctxCancel()
		cancel()
	}

	// Define the function to be called from JS
	recordFunc := func(jsonStr string) {
		var action models.ActionData
		if err := json.Unmarshal([]byte(jsonStr), &action); err != nil {
			fmt.Printf("Error unmarshalling action: %v\n", err)
			return
		}
		r.mu.Lock()
		// Optimize Input actions: if the last action was Input on the same selector, update it
		if action.Type == models.ActionInput && len(r.recordedActions) > 0 {
			lastIdx := len(r.recordedActions) - 1
			lastAction := r.recordedActions[lastIdx]
			if lastAction.Type == models.ActionInput && lastAction.Selector == action.Selector {
				r.recordedActions[lastIdx].Value = action.Value
				r.mu.Unlock()
				fmt.Printf("Updated Input: %s -> %s\n", action.Selector, action.Value)
				return
			}
		}
		r.recordedActions = append(r.recordedActions, action)
		r.mu.Unlock()
		if action.Type == models.ActionScroll {
			sel := action.Selector
			if sel == "" {
				sel = "Window"
			}
			fmt.Printf("Recorded Scroll: %s (X:%.0f, Y:%.0f)\n", sel, action.X, action.Y)
		} else {
			fmt.Printf("Recorded: %s %s\n", action.Type, action.Selector)
		}
	}

	// JS to inject
	jsScript := `
    (function() {
        function getUniqueSelector(el) {
            if (el.nodeType !== Node.ELEMENT_NODE) return "";
            if (el.id) return "#" + el.id;
            let path = [];
            while (el.nodeType === Node.ELEMENT_NODE) {
                let selector = el.nodeName.toLowerCase();
                if (el.id) {
                    selector = "#" + el.id;
                    path.unshift(selector);
                    break;
                } else {
                    let sib = el, nth = 1;
                    while (sib = sib.previousElementSibling) {
                        if (sib.nodeName.toLowerCase() == selector) nth++;
                    }
                    if (nth != 1) selector += ":nth-of-type("+nth+")";
                }
                path.unshift(selector);
                el = el.parentNode;
            }
            return path.join(" > ");
        }

        document.addEventListener('click', function(e) {
            window.recordAction(JSON.stringify({
                type: 'click',
                selector: getUniqueSelector(e.target),
                delay: 1000
            }));
        }, true);

        let inputTimeout;
        let lastRecordedValues = {};
        function recordInput(target) {
             let selector = getUniqueSelector(target);
             let value = target.value;
             if (lastRecordedValues[selector] === value) return;
             lastRecordedValues[selector] = value;
             window.recordAction(JSON.stringify({
                type: 'input',
                selector: selector,
                value: value,
                delay: 500
            }));
        }

        document.addEventListener('input', function(e) {
            clearTimeout(inputTimeout);
            inputTimeout = setTimeout(function() {
                recordInput(e.target);
            }, 800); // Debounce 800ms to capture full phrase
        }, true);

        document.addEventListener('keydown', function(e) {
            if (e.key === 'Enter') {
                if (e.target.tagName === 'INPUT' || e.target.tagName === 'TEXTAREA') {
                    clearTimeout(inputTimeout);
                    recordInput(e.target);
                }
                window.recordAction(JSON.stringify({
                    type: 'keydown',
                    selector: getUniqueSelector(e.target),
                    value: e.key,
                    delay: 200
                }));
            } else if (e.key === 'Backspace') {
                window.recordAction(JSON.stringify({
                    type: 'keydown',
                    selector: getUniqueSelector(e.target),
                    value: e.key,
                    delay: 200
                }));
            }
        }, true);

        let scrollTimeout;
        document.addEventListener('scroll', function(e) {
            clearTimeout(scrollTimeout);
            scrollTimeout = setTimeout(function() {
                let target = e.target;
                let selector = getUniqueSelector(target);
                let x, y;

                if (target === document) {
                    x = window.scrollX || 0;
                    y = window.scrollY || 0;
                } else {
                    x = target.scrollLeft || 0;
                    y = target.scrollTop || 0;
                }

                window.recordAction(JSON.stringify({
                    type: 'scroll',
                    selector: selector,
                    x: x,
                    y: y,
                    delay: 500
                }));
            }, 500);
        }, true);
    })();
    `

	// Listen for binding calls and navigation events
	chromedp.ListenTarget(r.ctx, func(ev interface{}) {
		switch ev := ev.(type) {
		case *runtime.EventBindingCalled:
			if ev.Name == "recordAction" {
				recordFunc(ev.Payload)
			}
		case *page.EventFrameNavigated:
			// Check if it's the main frame (ParentID is empty)
			// And ensure we don't record "about:blank" or internal URLs if we don't want to
			if ev.Frame.ParentID == "" && ev.Frame.URL != "about:blank" {
				// We should avoid recording the initial reload if possible,
				// or just accept it.
				// If we want to be smart, we can check if this is the first event and matches r.url
				// But r.url is set later.

				// Let's just record it. The replayer can handle it.
				// Using Value field for URL
				action := models.ActionData{
					Type:  models.ActionNavigate,
					Value: ev.Frame.URL,
					Delay: 1000, // Give it some time
				}

				r.mu.Lock()
				// Simple de-duplication: don't record if it's the same as the last action's Value (if last action was navigate)
				if len(r.recordedActions) > 0 {
					last := r.recordedActions[len(r.recordedActions)-1]
					if last.Type == models.ActionNavigate && last.Value == ev.Frame.URL {
						r.mu.Unlock()
						return
					}
				}
				r.recordedActions = append(r.recordedActions, action)
				r.mu.Unlock()
				fmt.Printf("Recorded Navigation: %s\n", ev.Frame.URL)
			}
		}
	})

	// Inject script and binding
	// We don't navigate here, we assume the user is already on the page or will navigate
	// But we need to get the current URL for the scenario
	var currentURL string
	if err := chromedp.Run(r.ctx,
		chromedp.ActionFunc(func(ctx context.Context) error {
			if _, err := page.AddScriptToEvaluateOnNewDocument(jsScript).Do(ctx); err != nil {
				return err
			}
			if err := runtime.AddBinding("recordAction").Do(ctx); err != nil {
				return err
			}
			return nil
		}),
		chromedp.Evaluate(`window.location.href`, &currentURL),
		// Reload to ensure scripts are injected
		chromedp.Reload(),
	); err != nil {
		return err
	}
	r.url = currentURL

	return nil
}

func (r *Recorder) StopRecording(outputFile string) error {
	if r.cancel != nil {
		r.cancel()
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	// Save to file
	scenario := models.Scenario{
		Name:    "Recorded Scenario",
		URL:     r.url,
		Actions: r.recordedActions,
	}

	data, err := json.MarshalIndent(scenario, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(outputFile, data, 0644)
}

// Keep the old Record function for CLI compatibility if needed, or remove it.
// For now, I'll comment it out or leave it as a wrapper if I wanted to keep CLI working.
// But since I'm refactoring for GUI, I'll replace it.
func Record(url string, outputFile string) error {
	return fmt.Errorf("CLI recording is deprecated. Please use the GUI mode.")
}
