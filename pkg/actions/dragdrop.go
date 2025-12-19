package actions

import (
	"context"
	"fmt"
	"time"

	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/chromedp"
)

type DragDropAction struct {
	StartX, StartY float64
	EndX, EndY     float64
	Delay          int
}

func (a *DragDropAction) Execute(ctx context.Context) error {
	if a.Delay > 0 {
		time.Sleep(time.Duration(a.Delay) * time.Millisecond)
	}
	fmt.Printf("Executing DragDrop: (%f,%f) -> (%f,%f)\n", a.StartX, a.StartY, a.EndX, a.EndY)
	return chromedp.Run(ctx,
		chromedp.ActionFunc(func(ctx context.Context) error {
			// Move to start
			if err := input.DispatchMouseEvent(input.MouseMoved, a.StartX, a.StartY).Do(ctx); err != nil {
				return err
			}
			// Mouse Down
			if err := input.DispatchMouseEvent(input.MousePressed, a.StartX, a.StartY).WithButton(input.Left).WithClickCount(1).Do(ctx); err != nil {
				return err
			}
			// Move to end
			if err := input.DispatchMouseEvent(input.MouseMoved, a.EndX, a.EndY).WithButton(input.Left).Do(ctx); err != nil {
				return err
			}
			// Mouse Up
			if err := input.DispatchMouseEvent(input.MouseReleased, a.EndX, a.EndY).WithButton(input.Left).WithClickCount(1).Do(ctx); err != nil {
				return err
			}
			return nil
		}),
	)
}
