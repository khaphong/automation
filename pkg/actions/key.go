package actions

import (
	"context"
	"fmt"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
)

type KeyAction struct {
	Selector string
	Value    string // "Enter" or "Backspace"
	Delay    int
}

func (a *KeyAction) Execute(ctx context.Context) error {
	if a.Delay > 0 {
		time.Sleep(time.Duration(a.Delay) * time.Millisecond)
	}
	fmt.Printf("Executing Key: %s -> %s\n", a.Selector, a.Value)

	var key string
	switch a.Value {
	case "Enter":
		key = kb.Enter
	case "Backspace":
		key = kb.Backspace
	default:
		key = a.Value
	}

	return chromedp.Run(ctx,
		chromedp.WaitVisible(a.Selector, chromedp.ByQuery),
		chromedp.SendKeys(a.Selector, key, chromedp.ByQuery),
	)
}
