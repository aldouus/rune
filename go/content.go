package rune

import (
	"errors"
	"image"
	"image/draw"
)

// Pixels holds tightly packed, straight-alpha sRGB bytes in row order.
type Pixels struct {
	Width  int    `json:"width"`
	Height int    `json:"height"`
	RGBA   []byte `json:"rgba"`
}

// NewPixels copies an image, including sub-images with padding or a nonzero
// origin. Call this outside the event loop when processing large images.
func NewPixels(src image.Image) (Pixels, error) {
	if src == nil {
		return Pixels{}, errors.New("rune: missing image")
	}
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 || w > 16384 || h > 16384 || w*h > 4*1024*1024 {
		return Pixels{}, errors.New("rune: invalid image dimensions or more than 16 MiB of pixels")
	}
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	draw.Draw(dst, dst.Bounds(), src, b.Min, draw.Src)
	return Pixels{Width: w, Height: h, RGBA: dst.Pix}, nil
}

// Span is a run of text. The parent Text node supplies default typography.
// A nonempty Link emits an event with Target equal to Link.
type Span struct {
	Text       string  `json:"text"`
	Color      string  `json:"color,omitempty"`
	Background string  `json:"background,omitempty"`
	Weight     float32 `json:"weight,omitempty"`
	Size       float32 `json:"size,omitempty"`
	Italic     bool    `json:"italic,omitempty"`
	Mono       bool    `json:"mono,omitempty"`
	Underline  string  `json:"underline,omitempty"`
	Link       string  `json:"link,omitempty"`
}

// Path holds SVG path data in the Vector element's view box. Fill and
// Stroke accept hex colors. Cap can be "round", "butt", or "square".
type Path struct {
	D       string  `json:"d"`
	Fill    string  `json:"fill,omitempty"`
	Stroke  string  `json:"stroke,omitempty"`
	Width   float32 `json:"width,omitempty"`
	Cap     string  `json:"cap,omitempty"`
	EvenOdd bool    `json:"even_odd,omitempty"`
}
