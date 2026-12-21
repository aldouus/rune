//go:build cgo && !js

package rune

import "runtime"

// SystemInfo contains display metadata for a native app's About screen.
// OS follows runtime.GOOS. Release and Model are empty when unavailable.
// Model is the product model, never the user's device name or serial number.
type SystemInfo struct {
	OS, Release, Model string
}

// CurrentSystem reports the host system, even in headless replay.
func CurrentSystem() SystemInfo {
	release, model := hostSystem()
	return SystemInfo{OS: runtime.GOOS, Release: release, Model: model}
}
