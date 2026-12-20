//go:build cgo && !js && !darwin

package rune

// The engine supplies the native presenter on Android.
func installPresence(*Host) {}
