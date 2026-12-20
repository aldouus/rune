//go:build cgo && !js

package rune

import (
	"bytes"
	"errors"
	"testing"
)

func TestReplayMotionChangesPixelsAndSettles(t *testing.T) {
	var before, during, after, idle []byte
	var mid, end Bounds
	app := App{Options: Options{Width: 180, Height: 80}, Initial: Patch{
		Create(1, Col, Props{"w_full": true, "h_full": true, "fill": "#ffffff"}),
		Create(2, Box, Props{"w": 32, "h": 32, "on_press": true, "fill": "#082444",
			"motion": Spring{Duration: 0.3}, "transition": Transition{Fade: true, Y: 10},
			"press_fill": "#4080ff", "hover_fill": "#092456"}),
		AppendChild(1, 2), SetRoot(1),
	}, OnEvent: func(h *Host, e Event) error {
		switch e.Type {
		case Error:
			return errors.New(e.Message)
		case Press:
			return h.Apply(Patch{Animate(), PatchProps(2, Props{"offset": [2]float32{90, 0}})})
		}
		return nil
	}}
	err := Replay(app, Settle(), Capture(1, &before), Click(2),
		Frame(1.0/60), Frame(1.0/60), Frame(1.0/60), Inspect(2, &mid), Capture(1, &during),
		Settle(), Inspect(2, &end), Capture(1, &after), Frame(1.0/60), Capture(1, &idle))
	if err != nil {
		t.Fatal(err)
	}
	if !mid.Mounted || mid.Rect[0] <= 0 || mid.Rect[0] >= 90 || end.Rect[0] != 90 {
		t.Fatalf("motion did not interpolate to the target: mid=%v end=%v", mid, end)
	}
	if bytes.Equal(before, during) || bytes.Equal(during, after) || !bytes.Equal(after, idle) {
		t.Fatalf("initial frame persisted: %t, no motion left at midpoint: %t, changed while idle: %t",
			bytes.Equal(before, during), bytes.Equal(during, after), !bytes.Equal(after, idle))
	}
}

func TestInvalidMotionDoesNotReplaceNode(t *testing.T) {
	var rejected bool
	app := App{Initial: Patch{Create(0, Col, nil), Create(1, Box, Props{"w": 44, "h": 44}), AppendChild(0, 1), SetRoot(0)}, OnReady: func(h *Host) error {
		return h.Apply(Patch{PatchProps(1, Props{"w": 92, "motion": Spring{Duration: 1, Bounce: 1}})})
	}, OnEvent: func(_ *Host, e Event) error {
		rejected = rejected || e.Type == Error
		return nil
	}}
	var box Bounds
	if err := Replay(app, Settle(), Inspect(1, &box)); err != nil {
		t.Fatal(err)
	}
	if !rejected || box.Rect[2] != 44 {
		t.Fatalf("invalid spring: rejected=%v, box=%v", rejected, box)
	}
}
