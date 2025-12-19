package main

import (
	"flag"
	"fmt"
	"go_auto/pkg/gui"
	"go_auto/pkg/replayer"
	"log"
)

func main() {
	mode := flag.String("mode", "gui", "Mode: gui, record, or replay")
	flag.String("url", "https://google.com", "URL to start with") // Kept for flag parsing compatibility but unused
	file := flag.String("file", "scenario.json", "Scenario file path")
	flag.Parse()

	switch *mode {
	case "gui":
		app := gui.NewAppGUI()
		app.Run()
	case "record":
		fmt.Println("CLI recording is deprecated. Please use GUI mode.")
	case "replay":
		fmt.Printf("Starting Replayer from %s\n", *file)
		if err := replayer.Replay(*file, 0); err != nil {
			log.Fatalf("Replayer failed: %v", err)
		}
	default:
		fmt.Println("Usage: go run automation.go -mode=[gui|record|replay] -url=[url] -file=[path]")
	}
}
