//go:build cgo && !js

package rune

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestNativeFontFamilies(t *testing.T) {
	var mono, sans []byte
	app := App{
		Options: Options{Width: 240, Height: 80, SansFamily: "ui-monospace"},
		Initial: Patch{
			Create(1, Text, Props{"text": "iiiiWWWW", "font_size": 22, "on_press": true}),
			SetRoot(1),
		},
		OnEvent: func(h *Host, e Event) error {
			if e.Type == Press {
				return h.SetFontFamilies("", "")
			}
			return nil
		},
	}
	if err := Replay(app, Settle(), Capture(1, &mono), Click(1), Settle(), Capture(1, &sans)); err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(mono, sans) {
		t.Fatal("the text did not change when the app restored the sans font")
	}
	app.Options.MonoFamily = "invalid\x00name"
	if err := Replay(app); err == nil {
		t.Fatal("Rune accepted an invalid font name")
	}
}

func TestPasteIntoFocusedField(t *testing.T) {
	var host *Host
	var value string
	app := App{
		Initial: Patch{
			Create(1, TextInput, Props{"w": 160, "h": 40, "on_input": true, "secure": true, "label": "Passphrase"}),
			SetRoot(1),
		},
		OnReady: func(h *Host) error {
			host = h
			return nil
		},
		OnEvent: func(h *Host, e Event) error {
			switch e.Type {
			case Error, ActionError:
				return errors.New(e.Message)
			case Input:
				value = e.Value
				return h.Apply(Patch{SetValue(e.ID, e.Value, e.Seq, nil)})
			}
			return nil
		},
	}
	paste := Check(func() error { return host.RequestPaste() })
	if err := Replay(app, Settle(), Check(func() error {
		return host.CopyText("a test value")
	}), Settle(), Click(1), Settle(), paste, Settle()); err != nil {
		t.Fatal(err)
	}
	if value != "a test value" || !errors.Is(host.RequestPaste(), ErrClosed) {
		t.Fatal("paste did not respect the focused field or host lifetime")
	}
	value = ""
	if err := Replay(app, Settle(), Click(1), Settle(), paste, Settle()); err != nil {
		t.Fatal(err)
	}
	if value != "" {
		t.Fatal("a new replay inherited clipboard data")
	}
}

func TestNativeOptionsAndActions(t *testing.T) {
	var host *Host
	var refused bool
	app := App{
		Options: Options{MinWidth: 300, MinHeight: 200, TitlebarHeight: 44, DisableFontSmoothing: true},
		Initial: Patch{Create(1, Col, nil), SetRoot(1)},
		OnReady: func(h *Host) error {
			host = h
			if h.SetColorScheme("auto") == nil || h.Haptic("unknown") == nil || h.CopyText("one\x00two") == nil {
				t.Fatal("host accepted an invalid request")
			}
			if err := h.SetTitle("Inbox"); err != nil {
				return err
			}
			if err := h.SetColorScheme(Dark); err != nil {
				return err
			}
			return h.OpenURL("invalid")
		},
		OnEvent: func(_ *Host, e Event) error {
			if e.Type == Error {
				return errors.New(e.Message)
			}
			if e.Type == ActionError {
				refused = strings.Contains(e.Message, "link")
			}
			return nil
		},
	}
	if err := Replay(app, Settle()); err != nil {
		t.Fatal(err)
	}
	if !refused || host == nil || !errors.Is(host.SetTitle("Closed"), ErrClosed) {
		t.Fatalf("link refusal=%v host=%v", refused, host)
	}
	if err := Replay(App{Options: Options{MinHeight: 20}}); err == nil {
		t.Fatal("expected missing minimum width")
	}
}
