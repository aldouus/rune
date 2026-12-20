//go:build cgo && !js

package rune

import (
	"image"
	"image/color"
	"testing"
)

func TestReplayImageVectorAndLink(t *testing.T) {
	src := image.NewNRGBA(image.Rect(-2, -4, 8, 8))
	src.SetNRGBA(3, 3, color.NRGBA{R: 255, A: 128})
	pixels, err := NewPixels(src.SubImage(image.Rect(3, 3, 4, 4)))
	if err != nil || len(pixels.RGBA) != 4 || pixels.RGBA[0] != 255 || pixels.RGBA[3] != 128 {
		t.Fatalf("nonzero origin or alpha failed %+v, %v", pixels, err)
	}
	var png []byte
	var links []string
	app := App{Options: Options{Width: 240, Height: 100}, Initial: Patch{
		Create(1, Col, Props{"w_full": true, "h_full": true, "align_items": "start"}),
		Create(2, Image, Props{"w": 32, "h": 32, "pixels": pixels, "image_fit": "stretch"}),
		Create(3, Vector, Props{"w": 32, "h": 32, "view_box": [2]int{10, 10}, "paths": []Path{
			{D: "M1 1H9V9H1Z", Fill: "#00ff00", Stroke: "#0000ff", Width: 1, Cap: "round"},
		}}),
		Create(4, Text, Props{"font_size": 18, "line_height": 26, "color": "#222222", "spans": []Span{
			{Text: "é", Weight: 700, Link: "first", Color: "#0000ff"},
			{Text: " open details", Link: "second", Underline: "#0000ff", Italic: true},
		}}),
		SetChildren(1, 2, 3, 4), SetRoot(1),
	}, OnEvent: func(_ *Host, e Event) error {
		if e.Type == Link && e.ID == 4 {
			links = append(links, e.Target)
		}
		if e.Type == Error {
			t.Error(e.Message)
		}
		return nil
	}}
	if err = Replay(app, Settle(), Capture(1, &png), Pointer(PressPointer, 43, 76), Pointer(ReleasePointer, 43, 76), Settle()); err != nil {
		t.Fatal(err)
	}
	screen := decodePNG(t, png)
	r, g, b, a := screen.At(16, 16).RGBA()
	if r < 32000 || g > 100 || b > 100 || a < 32000 || a > 33500 {
		t.Fatalf("pixel %v", screen.At(16, 16))
	}
	r, g, b, a = screen.At(16, 48).RGBA()
	if r > 100 || g < 64000 || b > 100 || a != 65535 {
		t.Fatalf("vector %v", screen.At(16, 48))
	}
	if len(links) != 1 || links[0] != "second" {
		t.Fatalf("targets %v", links)
	}
}

func TestReplayRejectsInvalidContent(t *testing.T) {
	for _, props := range []Props{
		{"pixels": Pixels{Width: 1, Height: 1, RGBA: []byte{1, 2, 3}}},
		{"pixels": Pixels{Width: 16384, Height: 16384, RGBA: []byte{}}},
		{"spans": []Span{{Text: "test", Color: "purple?"}}},
		{"paths": []Path{{D: "M0 0L1 1"}}},
		{"view_box": []int{0, 30}},
	} {
		err := Replay(App{Initial: Patch{Create(9, Box, props), SetRoot(9)}}, Settle())
		if err == nil {
			t.Errorf("accepted %+v", props)
		}
	}
}
