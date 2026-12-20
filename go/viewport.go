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
