package replayer

import (
	"context"
	"encoding/json"
	"fmt"
	"go_auto/pkg/factory"
	"go_auto/pkg/models"
	"os"

	"github.com/chromedp/chromedp"
)

func Replay(inputFile string, port int) error {
	// Read scenario
	data, err := os.ReadFile(inputFile)
	if err != nil {
		return fmt.Errorf("failed to read scenario file: %v", err)
	}

	var scenario models.Scenario
	if err := json.Unmarshal(data, &scenario); err != nil {
		return fmt.Errorf("failed to parse scenario: %v", err)
	}

	var ctx context.Context
	var cancel context.CancelFunc

	if port > 0 {
		// Connect to existing browser
		allocCtx, cancelAlloc := chromedp.NewRemoteAllocator(context.Background(), fmt.Sprintf("ws://127.0.0.1:%d", port))
		defer cancelAlloc()
		ctx, cancel = chromedp.NewContext(allocCtx)
	} else {
		// Launch new browser
		opts := append(chromedp.DefaultExecAllocatorOptions[:],
			chromedp.Flag("headless", false),
			chromedp.WindowSize(1200, 900),
		)
		allocCtx, cancelAlloc := chromedp.NewExecAllocator(context.Background(), opts...)
		defer cancelAlloc()
		ctx, cancel = chromedp.NewContext(allocCtx)
	}
	defer cancel()

	// Navigate first
	if err := chromedp.Run(ctx, chromedp.Navigate(scenario.URL)); err != nil {
		return fmt.Errorf("failed to navigate: %v", err)
	}

	fmt.Printf("Replaying scenario: %s\n", scenario.Name)

	// Execute actions
	for i, actionData := range scenario.Actions {
		fmt.Printf("Step %d: %s\n", i+1, actionData.Type)
		action, err := factory.CreateAction(actionData)
		if err != nil {
			return fmt.Errorf("failed to create action at step %d: %v", i+1, err)
		}

		if err := action.Execute(ctx); err != nil {
			return fmt.Errorf("failed to execute action at step %d: %v", i+1, err)
		}
	}

	fmt.Println("Replay completed successfully.")
	return nil
}
