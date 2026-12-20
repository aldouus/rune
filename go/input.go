package rune

// Cmd is the platform's primary shortcut modifier, Command on macOS and
// Control elsewhere. Ctrl and Logo also report the physical keys.
type Modifiers struct {
	Cmd, Ctrl, Alt, Shift, Logo bool
}

type KeyStroke struct {
	Name     string
	Mods     Modifiers
	Repeated bool
	Shortcut string
}

type GesturePhase string

const (
	Start  GesturePhase = "start"
	Move   GesturePhase = "move"
	End    GesturePhase = "end"
	Cancel GesturePhase = "cancel"
)

// Local and Window use points. Delta is the distance from the initial press.
type PointerData struct {
	Local, Window, Delta, Velocity [2]float32
	Touch                          bool
	Mods                           Modifiers
	Phase                          GesturePhase
}

// A system back gesture can end without a preview on older platforms.
type BackData struct {
	Phase       GesturePhase
	Progress, Y float32
	Right       bool
}
