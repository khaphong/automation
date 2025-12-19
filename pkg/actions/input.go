package actions

import (
	"context"
	"fmt"
	"runtime"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
)

type InputAction struct {
	Selector string
	Value    string
	Delay    int
}

func (a *InputAction) Execute(ctx context.Context) error {
	if a.Delay > 0 {
		time.Sleep(time.Duration(a.Delay) * time.Millisecond)
	}
	fmt.Printf("Executing Input: %s -> %s\n", a.Selector, a.Value)

	// Determine Select All key combination
	selectAll := kb.Control + "a"
	if runtime.GOOS == "darwin" {
		selectAll = kb.Meta + "a"
	}

	// Clear the field first using SelectAll + Backspace
	// This is more robust than SetValue for some sites (like YouTube)
	if err := chromedp.Run(ctx,
		chromedp.WaitVisible(a.Selector, chromedp.ByQuery),
		chromedp.Click(a.Selector, chromedp.ByQuery), // Ensure focus
		chromedp.SendKeys(a.Selector, selectAll+kb.Backspace, chromedp.ByQuery),
	); err != nil {
		// If clearing fails, log it but try to continue typing (or maybe it was already empty)
		fmt.Printf("Warning: failed to clear input: %v\n", err)
	}

	// Type character by character
	for _, r := range a.Value {
		char := string(r)
		if err := chromedp.Run(ctx,
			chromedp.SendKeys(a.Selector, char, chromedp.ByQuery),
		); err != nil {
			return err
		}
		// Sleep 50-150ms between keystrokes
		time.Sleep(100 * time.Millisecond)
	}
	return nil
}
