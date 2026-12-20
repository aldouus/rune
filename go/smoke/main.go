//go:build cgo && !android && !ios

// Run a real desktop event loop. Close as soon as Rune reports both layouts.
package main

import (
	"errors"
	"fmt"
	"log"
	"runtime"

	ui "github.com/anomalyco/rune/go"
)

func init() { runtime.LockOSThread() }

func main() {
	var initial, updated, closed bool
	err := ui.Run(ui.App{
		Options: ui.Options{Title: "Rune Go smoke test", Width: 320, Height: 180},
		Initial: ui.Patch{
			ui.Create(1, ui.Col, ui.Props{"pad": 16}),
			ui.Create(2, ui.Text, ui.Props{"w": 140, "text": "Initial", "want_rect": true}),
			ui.AppendChild(1, 2), ui.SetRoot(1),
		},
		OnReady: func(h *ui.Host) error {
			return h.Apply(ui.Patch{ui.SetText(2, "Updated"), ui.PatchProps(2, ui.Props{"w": 180})})
		},
		OnEvent: func(h *ui.Host, e ui.Event) error {
			switch e.Type {
			case ui.Error:
				return errors.New(e.Message)
			case ui.Unmounted:
				closed = true
			case ui.LayoutRect:
				switch e.Rect[2] {
				case 140:
					initial = true
				case 180:
					updated = true
					return h.Close()
				default:
					return fmt.Errorf("unexpected layout %v", e.Rect)
				}
			}
			return nil
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	if !initial || !updated || !closed {
		log.Fatalf("initial=%v updated=%v closed=%v", initial, updated, closed)
	}
	fmt.Println("Rune delivered both layouts and closed the window.")
}
