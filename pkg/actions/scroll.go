package actions

import (
	"context"
	"fmt"
	"time"

	"github.com/chromedp/chromedp"
)

type ScrollAction struct {
	Selector string
	X, Y     float64
	Delay    int
}

func (a *ScrollAction) Execute(ctx context.Context) error {
	if a.Delay > 0 {
		time.Sleep(time.Duration(a.Delay) * time.Millisecond)
	}
	fmt.Printf("Executing Scroll: %f, %f (Selector: %s)\n", a.X, a.Y, a.Selector)

	if a.Selector != "" {
		// Scroll specific element
		// We use a JS function to safely find and scroll the element
		script := fmt.Sprintf(`
			(function() {
				let el = document.querySelector('%s');
				if (el) {
					el.scrollTo(%f, %f);
				} else {
					console.warn("Scroll target not found: %s");
				}
			})()
		`, a.Selector, a.X, a.Y, a.Selector)
		return chromedp.Run(ctx,
			chromedp.Evaluate(script, nil),
		)
	}

	// Scroll window
	return chromedp.Run(ctx,
		chromedp.Evaluate(fmt.Sprintf(`window.scrollTo(%f, %f)`, a.X, a.Y), nil),
	)
}
