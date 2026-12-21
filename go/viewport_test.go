//go:build cgo && !js

package rune

import (
	"errors"
	"testing"
)

func TestReplayViewportReportsOnlyChanges(t *testing.T) {
	var seen []Viewport
	app := App{Initial: Patch{Create(1, Col, Props{"w_full": true, "h_full": true, "on_viewport": true}), SetRoot(1)},
		OnEvent: func(h *Host, e Event) error {
			if e.Type == ViewportChanged {
				seen = append(seen, e.Viewport)
				return h.Apply(Patch{PatchProps(1, Props{"pt": e.Viewport.SafeArea[0]})})
			}
			return nil
		}}
	phone := Viewport{Width: 390, Height: 856, Scale: 2, Dark: true, SafeArea: [4]float32{42, 1, 23, 2}}
	typing := phone
	typing.Keyboard = 301
	if err := Replay(app, Settle(), SetViewport(phone), Settle(), SetViewport(phone), Frame(0),
		SetViewport(typing), Settle(), Frame(0)); err != nil {
		t.Fatal(err)
	}
	if len(seen) != 3 || seen[1] != phone || seen[2] != typing {
		t.Fatalf("changes %+v", seen)
	}
}

func TestScrollbackAnchor(t *testing.T) {
	var host *Host
	var clicked bool
	var initial, moved, anchored, top, bottom Bounds
	app := App{Options: Options{Width: 300, Height: 200}, Initial: Patch{
		Create(1, Col, Props{"w_full": true, "h_full": true, "scroll": "vertical_stick_bottom"}),
		Create(2, Box, Props{"w_full": true, "h": 380, "shrink": 0}),
		Create(3, Box, Props{"w_full": true, "h": 70, "shrink": 0}),
		Create(4, Box, Props{"w_full": true, "h": 90, "shrink": 0}),
		Create(5, Box, Props{"w_full": true, "h": 32, "shrink": 0, "on_press": true}),
		SetChildren(1, 5, 2, 3, 4), SetRoot(1),
	}, OnReady: func(h *Host) error { host = h; return nil }, OnEvent: func(_ *Host, e Event) error {
		if e.Type == Press && e.ID == 5 {
			clicked = true
		}
		return nil
	}}
	err := Replay(app, Settle(), Inspect(3, &initial),
		Wheel(50, 50, 0, 60), Settle(), Inspect(3, &moved),
		Check(func() error { return host.Apply(Patch{KeepOnScreen(3), PatchProps(2, Props{"h": 460})}) }),
		Settle(), Inspect(3, &anchored),
		Check(func() error { return host.Apply(Patch{ReleaseStickBottom(1), ScrollTo(1, 0, 0, true)}) }),
		Settle(), Inspect(5, &top), Click(5), Settle(),
		Check(func() error { return host.Apply(Patch{ScrollToBottom(1, true)}) }),
		Settle(), Inspect(3, &bottom))
	if err != nil || !clicked || initial.Rect[1] >= moved.Rect[1] || moved.Rect[1] != anchored.Rect[1] || top.Rect[1] != 0 || bottom.Rect != initial.Rect {
		t.Fatalf("initial %v scrolled %v anchored %v top %v bottom %v err %v", initial, moved, anchored, top, bottom, err)
	}
}

func TestVirtualRowsMountByID(t *testing.T) {
	const first, last ID = 10, 5009
	app := App{Options: Options{Width: 320, Height: 300}, Initial: Patch{
		Create(1, Col, Props{"w_full": true, "h_full": true, "scroll": "vertical", "on_scroll": true, "on_viewport": true}),
		Create(2, Col, Props{"w_full": true, "virtual_row_height": 27}),
		AppendChild(1, 2), SetRoot(1),
	}}
	rows := make([]ID, 0, last-first+1)
	for i := first; i <= last; i++ {
		rows = append(rows, i)
		app.Initial = append(app.Initial, Create(i, Box, Props{"h": 24 + int(i%7), "w_full": true}))
	}
	app.Initial = append(app.Initial, SetChildren(2, rows...))
	var far ScrollPosition
	app.OnEvent = func(h *Host, e Event) error {
		switch e.Type {
		case ViewportChanged:
			if e.Viewport.Width == 350 {
				return h.Apply(Patch{ScrollTo(1, 0, 200000, true)})
			}
		case Scroll:
			if e.Position.Offset[1] > far.Offset[1] {
				far = e.Position
			}
		case Error:
			return errors.New(e.Message)
		}
		return nil
	}
	var a, b, c, d Bounds
	err := Replay(app, Settle(), Inspect(first, &a), Inspect(last, &b),
		SetViewport(Viewport{Width: 350, Height: 300, Scale: 1}), Settle(),
		Frame(1.0/60), Frame(1.0/60), Settle(), Inspect(first, &c), Inspect(last, &d))
	if err != nil {
		t.Fatal(err)
	}
	if !a.Mounted || b.Mounted || c.Mounted || !d.Mounted || far.Offset[1] < 100000 || far.Viewport[1] != 300 {
		t.Fatalf("before=%+v %+v after=%+v %+v position=%+v", a, b, c, d, far)
	}
}
