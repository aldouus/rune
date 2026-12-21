//go:build cgo && !js

package rune

import (
	"errors"
	"strings"
	"testing"
)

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
