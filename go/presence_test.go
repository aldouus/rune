//go:build cgo && !js

package rune

import (
	"errors"
	"testing"
	"time"
)

func TestHeadlessPresence(t *testing.T) {
	for _, verify := range []bool{false, true} {
		var done <-chan error
		var host *Host
		app := App{Initial: Patch{Create(1, Col, nil), SetRoot(1)}, OnReady: func(h *Host) error {
			host = h
			done = h.RequestPresence("Confirm your identity", true)
			return nil
		}}
		if err := Replay(app, Frame(0), ResolvePresence(verify), Frame(0), Settle()); err != nil {
			t.Fatal(err)
		}
		select {
		case err := <-done:
			if (verify && err != nil) || (!verify && !errors.Is(err, ErrPresenceCancelled)) {
				t.Fatal(err)
			}
		case <-time.After(time.Second):
			t.Fatal("lost result")
		}
		if err := <-host.RequestPresence("Closed", true); !errors.Is(err, ErrClosed) {
			t.Fatal(err)
		}
	}
}

func TestClosingWindowCancelsPresence(t *testing.T) {
	var done <-chan error
	app := App{Initial: Patch{Create(1, Col, nil), SetRoot(1)}, OnReady: func(h *Host) error {
		done = h.RequestPresence("Confirm identity", false)
		return nil
	}}
	if err := Replay(app, Frame(0)); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if !errors.Is(err, ErrPresenceCancelled) {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("pending request did not release its callback")
	}
}
