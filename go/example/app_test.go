//go:build cgo && !js

package main

import (
	"testing"

	ui "github.com/anomalyco/rune/go"
)

func TestCounter(t *testing.T) {
	app := counter()
	handle := app.OnEvent
	var presses int
	var value string
	app.OnEvent = func(h *ui.Host, e ui.Event) error {
		if e.Type == ui.Press {
			presses++
		}
		if e.Type == ui.Submit {
			value = e.Value
		}
		return handle(h, e)
	}
	if err := ui.Replay(app, ui.Click(button), ui.Frame(0), ui.Click(name), ui.Type("Rune"), ui.Frame(0), ui.Enter(), ui.Frame(0), ui.Click(button), ui.Frame(0)); err != nil {
		t.Fatal(err)
	}
	if presses != 2 || value != "Rune" {
		t.Fatalf("presses=%d value=%q", presses, value)
	}
}
