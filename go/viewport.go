package rune

// Viewport describes the window in logical points. Scale is physical pixels
// per point. SafeArea contains the top, right, bottom and left insets.
type Viewport struct {
	Width    float32    `json:"width"`
	Height   float32    `json:"height"`
	Scale    float32    `json:"scale"`
	Dark     bool       `json:"dark"`
	SafeArea [4]float32 `json:"safe_area"`
	Keyboard float32    `json:"keyboard"`
}

// Offset is the scroll position. Max is the scroll limit. Viewport and Drawn
// are the target and current viewport sizes during a layout animation.
// Each pair uses horizontal then vertical points.
type ScrollPosition struct {
	Offset   [2]float32
	Max      [2]float32
	Viewport [2]float32
	Drawn    [2]float32
}
