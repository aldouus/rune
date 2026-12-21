//go:build cgo && !js

package rune

import (
	"errors"
	"testing"
)

func TestShortcutsDoNotEchoText(t *testing.T) {
	var keys []KeyStroke
	var up, back, edited bool
	app := App{Initial: Patch{
		Create(0, Col, Props{"on_key": true, "shortcuts": []string{"mod+enter", "mod+k"}, "on_back": true}),
		Create(1, TextInput, Props{"secure": true, "w": 150, "h": 38, "on_input": true, "single_line": true}),
		AppendChild(0, 1), SetRoot(0),
	}, OnEvent: func(h *Host, e Event) error {
		switch e.Type {
		case Error:
			return errors.New(e.Message)
		case KeyDown:
			keys = append(keys, e.Stroke)
		case KeyUp:
			up = e.Stroke.Name == "k"
		case BackGesture:
			back = e.Gesture.Phase == End
		case Input:
			edited = e.Value == "private"
			return h.Apply(Patch{SetValue(e.ID, e.Value, e.Seq, nil)})
		}
		return nil
	}}
	primary := Modifiers{Cmd: true}
	err := Replay(app, PressKey("k", primary), ReleaseKey("k", primary), Click(1), Settle(),
		Type("private"), Settle(), PressKey("Enter", primary), Settle(), Back(), Settle())
	if err != nil {
		t.Fatal(err)
	}
	if !edited || !back || !up || len(keys) != 2 || !keys[0].Mods.Cmd || keys[0].Shortcut != "mod+k" || keys[1].Shortcut != "mod+enter" {
		t.Fatalf("edited=%v back=%v keyup=%v strokes=%+v", edited, back, up, keys)
	}
}

func TestReturnInsertsNewline(t *testing.T) {
	var typed, submitted string
	app := App{Initial: Patch{
		Create(0, TextInput, Props{"w_full": true, "h_full": true, "wrap_text": true, "label": "Message", "on_input": true, "on_submit": true, "return_inserts_newline": true}),
		SetRoot(0),
	}, OnEvent: func(h *Host, e Event) error {
		if e.Type == Input {
			typed = e.Value
			return h.Apply(Patch{SetValue(0, e.Value, e.Seq, nil)})
		}
		if e.Type == Submit {
			submitted = e.Value
		}
		return nil
	}}
	err := Replay(app, Settle(), Click(0), Settle(), Type("first"), Enter(), Type("second"), Settle(),
		PressKey("Enter", Modifiers{Cmd: true}), Settle())
	if err != nil || typed != "first\nsecond" || submitted != typed {
		t.Fatalf("typed %q submitted %q error %v", typed, submitted, err)
	}
}

func TestModifiedPress(t *testing.T) {
	var presses []Modifiers
	app := App{Initial: Patch{
		Create(0, Box, Props{"w_full": true, "h_full": true, "on_press": true}),
		SetRoot(0),
	}, OnEvent: func(_ *Host, e Event) error {
		if e.Type == Error {
			return errors.New(e.Message)
		}
		if e.Type == Press {
			presses = append(presses, e.Pointer.Mods)
		}
		return nil
	}}
	mods := Modifiers{Cmd: true, Shift: true}
	err := Replay(app, HoldModifiers(mods), Pointer(PressPointer, 20, 30),
		Pointer(ReleasePointer, 20, 30), Settle(), HoldModifiers(Modifiers{}), Click(0), Settle())
	if err != nil || len(presses) != 2 || presses[0] != mods || presses[1] != (Modifiers{}) {
		t.Fatalf("presses %v, error %v", presses, err)
	}
}

func TestPointerEventsUseLocalCoordinates(t *testing.T) {
	var start, finish, secondary bool
	app := App{Initial: Patch{
		Create(0, Col, Props{"w_full": true, "h_full": true, "pl": 20, "pt": 12}),
		Create(1, Box, Props{"w": 160, "h": 80, "on_secondary_press": true, "on_drag": true}),
		AppendChild(0, 1), SetRoot(0),
	}, OnEvent: func(_ *Host, e Event) error {
		switch e.Type {
		case Error:
			return errors.New(e.Message)
		case SecondaryPress:
			secondary = e.Pointer.Local == [2]float32{10, 8}
		case Drag:
			if e.Pointer.Phase == Start {
				start = e.Pointer.Window == [2]float32{30, 20}
			}
			if e.Pointer.Phase == End {
				finish = e.Pointer.Delta == [2]float32{32, 8}
			}
		}
		return nil
	}}
	err := Replay(app, Pointer(PressSecondary, 30, 20), Pointer(ReleaseSecondary, 30, 20), Settle(),
		Pointer(PressPointer, 30, 20), Pointer(MovePointer, 62, 28), Frame(1.0/60), Pointer(ReleasePointer, 62, 28), Settle())
	if err != nil {
		t.Fatal(err)
	}
	if !start || !finish || !secondary {
		t.Fatalf("start=%v finish=%v secondary=%v", start, finish, secondary)
	}
}

func TestTouchHoldSuppressesPress(t *testing.T) {
	var held, pressed bool
	app := App{Initial: Patch{
		Create(1, Box, Props{"w_full": true, "h_full": true, "on_long_press": true, "on_press": true}),
		SetRoot(1),
	}, OnEvent: func(_ *Host, e Event) error {
		if e.Type == LongPress {
			held = e.Pointer.Touch && e.Pointer.Local == [2]float32{18, 20}
		}
		if e.Type == Press {
			pressed = true
		}
		return nil
	}}
	steps := []Step{Touch(3, Start, 18, 20, 0)}
	for range 36 {
		steps = append(steps, Frame(1.0/60))
	}
	if err := Replay(app, append(steps, Touch(3, End, 18, 20, 0.6), Settle())...); err != nil {
		t.Fatal(err)
	}
	if !held || pressed {
		t.Fatalf("held=%v pressed=%v", held, pressed)
	}
}

func TestDragAxisInScroll(t *testing.T) {
	var taps, drags int
	var dy float32
	app := App{Options: Options{Width: 240, Height: 180}, Initial: Patch{
		Create(1, Col, Props{"w_full": true, "h_full": true, "scroll": "vertical", "on_scroll": true}),
		Create(2, Col, Props{"w_full": true, "h": 140, "on_drag": true, "drag_axis": "horizontal"}),
		Create(3, Box, Props{"w_full": true, "h": 140, "on_press": true}),
		Create(4, Box, Props{"w_full": true, "h": 900}),
		AppendChild(2, 3), SetChildren(1, 2, 4), SetRoot(1),
	}, OnEvent: func(_ *Host, e Event) error {
		switch e.Type {
		case Error:
			return errors.New(e.Message)
		case Scroll:
			dy = max(dy, e.Position.Offset[1])
		case Press:
			if e.ID == 3 {
				taps++
			}
		case Drag:
			if e.ID == 2 && e.Pointer.Phase == End && e.Pointer.Delta[0] < -50 {
				drags++
			}
		}
		return nil
	}}
	err := Replay(app, Settle(),
		Touch(1, Start, 150, 100, 0), Touch(1, End, 150, 100, .05), Settle(),
		Touch(2, Start, 150, 100, 1), Touch(2, Move, 120, 99, 1.05), Touch(2, Move, 50, 94, 1.10), Touch(2, End, 50, 94, 1.15), Settle(),
		Touch(3, Start, 150, 100, 2), Touch(3, Move, 140, 73, 2.05), Touch(3, Move, 135, 18, 2.10), Touch(3, End, 135, 18, 2.15), Settle())
	if err != nil {
		t.Fatal(err)
	}
	if taps != 1 || drags != 1 || dy < 35 {
		t.Fatalf("taps=%d horizontal=%d scroll=%f", taps, drags, dy)
	}
}

func TestDismissModal(t *testing.T) {
	var dismissed, behind bool
	app := App{Initial: Patch{
		Create(1, Col, Props{"w_full": true, "h_full": true}),
		Create(2, Box, Props{"w_full": true, "h_full": true, "on_press": true}),
		Create(3, Box, Props{"absolute": []int{60, 60}, "w": 100, "h": 100, "modal": true}),
		SetChildren(1, 2, 3), SetRoot(1),
	}, OnEvent: func(_ *Host, e Event) error {
		if e.Type == Dismiss {
			dismissed = e.ID == 3
		}
		if e.Type == Press {
			behind = true
		}
		return nil
	}}
	if err := Replay(app, Pointer(PressPointer, 14, 12), Pointer(ReleasePointer, 14, 12), Settle()); err != nil {
		t.Fatal(err)
	}
	if !dismissed || behind {
		t.Fatalf("dismissed=%v behind=%v", dismissed, behind)
	}
}
