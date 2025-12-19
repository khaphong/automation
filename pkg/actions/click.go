package actions

import (
	"context"
	"fmt"
	"time"

	"github.com/chromedp/chromedp"
)

type ClickAction struct {
	Selector string
	Delay    int
}

func (a *ClickAction) Execute(ctx context.Context) error {
	if a.Delay > 0 {
		time.Sleep(time.Duration(a.Delay) * time.Millisecond)
	}
	fmt.Printf("Executing Click: %s\n", a.Selector)
	return chromedp.Run(ctx,
		chromedp.WaitVisible(a.Selector, chromedp.ByQuery),
		chromedp.Click(a.Selector, chromedp.ByQuery),
	)
}
