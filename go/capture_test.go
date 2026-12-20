//go:build cgo && !js

package rune

import (
	"bytes"
	"image"
	"image/png"
	"testing"
)

func decodePNG(t *testing.T, data []byte) image.Image {
	t.Helper()
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	return img
}

func TestReplaySubtreeAtPhysicalScale(t *testing.T) {
	var page, chip []byte
	var first, missing Bounds
	var clicked bool
	app := App{Initial: Patch{
		Create(0, Col, Props{"w_full": true, "h_full": true, "fill": "#003366"}),
		Create(1, Box, Props{"w": 60, "h": 24, "fill": "#ff0000", "on_press": true}),
		AppendChild(0, 1), SetRoot(0),
	}, OnEvent: func(h *Host, e Event) error {
		if e.Type == Press && e.ID == 1 {
			clicked = true
			return h.Apply(Patch{PatchProps(1, Props{"fill": "#00ff00"})})
		}
		return nil
	}}
	err := Replay(app, SetViewport(Viewport{Width: 240, Height: 160, Scale: 2, Dark: true}),
		Settle(), Inspect(1, &first), Inspect(99, &missing), Capture(0, &page),
		Pointer(PressPointer, 10, 10), Pointer(ReleasePointer, 10, 10), Settle(), Capture(1, &chip))
	if err != nil {
		t.Fatal(err)
	}
	if !first.Mounted || first.Rect != [4]float32{0, 0, 60, 24} || missing.Mounted || !clicked {
		t.Fatalf("bounds=%+v missing=%+v press=%v", first, missing, clicked)
	}
	full, part := decodePNG(t, page), decodePNG(t, chip)
	if full.Bounds().Size() != image.Pt(480, 320) || part.Bounds().Size() != image.Pt(120, 48) {
		t.Fatalf("physical bounds %v %v", full.Bounds(), part.Bounds())
	}
	r, g, _, a := full.At(10, 10).RGBA()
	if r < 65000 || g > 20 || a != 65535 {
		t.Fatalf("before %v", full.At(10, 10))
	}
	r, g, _, a = part.At(10, 10).RGBA()
	if r > 20 || g < 65000 || a != 65535 {
		t.Fatalf("after %v", part.At(10, 10))
	}
}

func TestGradientStops(t *testing.T) {
	var data []byte
	app := App{Options: Options{Width: 40, Height: 60}, Initial: Patch{Create(0, Box, Props{
		"w": 40, "h": 60, "gradient": [2]string{"#ff0000", "#0000ff"},
	}), SetRoot(0)}}
	if err := Replay(app, Settle(), Capture(0, &data)); err != nil {
		t.Fatal(err)
	}
	im := decodePNG(t, data)
	rt, _, bt, _ := im.At(10, 2).RGBA()
	rb, _, bb, _ := im.At(10, 57).RGBA()
	if rt <= bt || rb >= bb {
		t.Errorf("top %v bottom %v", im.At(10, 2), im.At(10, 57))
	}
}

func TestReplayReportsInvalidCapture(t *testing.T) {
	var dst []byte
	for _, step := range []Step{Capture(77, &dst), Capture(1, nil), Inspect(1, nil), SetViewport(Viewport{}), Pointer(100, 0, 0)} {
		if err := Replay(App{}, step); err == nil {
			t.Fatal("accepted invalid replay step")
		}
	}
}
