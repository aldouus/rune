package rune

// Animate requests motion for all updates in the same patch.
func Animate() Op { return Op{"op": "animate"} }

// Instant applies the patch without motion.
func Instant() Op { return Op{"op": "instant"} }

// Spring controls motion in Rune. Duration is in seconds. Bounce is between
// -1 and 1 exclusive. Zero gives critical damping.
type Spring struct {
	Duration float32 `json:"duration"`
	Bounce   float32 `json:"bounce,omitempty"`
}

// Transition describes the absent state for insertion and removal. Effects
// compose. Edge can be "leading", "trailing", "top", or "bottom".
type Transition struct {
	Fade  bool    `json:"fade,omitempty"`
	Edge  string  `json:"edge,omitempty"`
	X     float32 `json:"x,omitempty"`
	Y     float32 `json:"y,omitempty"`
	Scale float32 `json:"scale,omitempty"`
}

// Shadow draws below a node at vertical offset Y, in points.
type Shadow struct {
	Y     float32 `json:"y"`
	Blur  float32 `json:"blur"`
	Color string  `json:"color"`
}
