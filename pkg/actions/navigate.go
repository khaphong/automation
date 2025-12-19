package actions

import (
	"context"
	"fmt"
	"time"

	"github.com/chromedp/chromedp"
)

type NavigateAction struct {
	URL   string
	Delay int
}

func (a *NavigateAction) Execute(ctx context.Context) error {
	if a.Delay > 0 {
		time.Sleep(time.Duration(a.Delay) * time.Millisecond)
	}
	fmt.Printf("Navigating to: %s\n", a.URL)
	return chromedp.Run(ctx, chromedp.Navigate(a.URL))
}
