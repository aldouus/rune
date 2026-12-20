package main

import (
	"errors"
	"fmt"
	"strings"

	ui "github.com/anomalyco/rune/go"
)

const (
	root ui.ID = iota + 1
	title
	count
	name
	button
	caption
)

func counter() ui.App {
	taps := 0
	who := ""
	return ui.App{
		Options: ui.Options{Title: "Rune · Go", Width: 440, Height: 440},
		Initial: ui.Patch{
			ui.Create(root, ui.Col, ui.Props{"w_full": true, "h_full": true, "pad": 28, "gap": 16,
				"align_items": "center", "justify": "center", "fill": "#f4f5fa"}),
			ui.Create(title, ui.Text, ui.Props{"text": "Hello, Go", "font_size": 24, "font_weight": 600, "color": "#24273d", "role": "heading"}),
			ui.Create(count, ui.Text, ui.Props{"text": "0", "font_size": 56, "font_weight": 700, "color": "#4942c8", "role": "status"}),
			ui.Create(name, ui.TextInput, ui.Props{"w": 240, "h": 44, "px": 12, "radius": 10, "fill": "#ffffff",
				"color": "#24273d", "placeholder": "Your name", "placeholder_color": "#646680",
				"label": "Your name", "single_line": true, "on_input": true, "on_submit": true}),
			ui.Create(button, ui.Box, ui.Props{"w": 240, "h": 48, "radius": 12, "fill": "#4942c8", "on_press": true,
				"cursor": "pointer", "focusable": true, "role": "button", "label": "Add one", "align_items": "center", "justify": "center"}),
			ui.Create(caption, ui.Text, ui.Props{"text": "Add one", "color": "#ffffff", "font_size": 16, "font_weight": 600}),
			ui.AppendChild(button, caption),
			ui.SetChildren(root, title, count, name, button),
			ui.SetRoot(root),
		},
		OnEvent: func(h *ui.Host, e ui.Event) error {
			switch e.Type {
			case ui.Error:
				return errors.New(e.Message)
			case ui.Press:
				taps++
				return h.Apply(ui.Patch{ui.SetText(count, fmt.Sprint(taps))})
			case ui.Input:
				who = e.Value
				return h.Apply(ui.Patch{ui.SetValue(name, who, e.Seq, nil)})
			case ui.Submit:
				who = strings.TrimSpace(e.Value)
				if who == "" {
					who = "Go"
				}
				return h.Apply(ui.Patch{ui.SetText(title, "Hello, "+who), ui.Blur()})
			}
			return nil
		},
	}
}
