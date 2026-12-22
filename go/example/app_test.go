//go:build cgo && !js

package main

import (
	"testing"

	"github.com/anomalyco/rune/go"
	"github.com/anomalyco/rune/go/ui"
)

func TestCounter(t *testing.T) {
	c := &Counter{greeting: "Hello, Go"}
	var r ui.Renderer
	app, err := r.App(rune.Options{Width: 440, Height: 440}, c.View)
	if err != nil {
		t.Fatal(err)
	}
	press := rune.Click(r.ID("add"))
	if err := rune.Replay(app, press, rune.Frame(0), rune.Click(r.ID("name")), rune.Type(" Rune "),
		rune.Frame(0), rune.Enter(), rune.Frame(0), press, rune.Frame(0)); err != nil {
		t.Fatal(err)
	}
	if c.Count != 2 || c.Name != " Rune " || c.greeting != "Hello, Rune" {
		t.Fatalf("counter: %+v", c)
	}
}
