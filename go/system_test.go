//go:build cgo && !js

package rune

import (
	"runtime"
	"testing"
)

func TestCurrentSystem(t *testing.T) {
	sys := CurrentSystem()
	if sys.OS != runtime.GOOS {
		t.Fatal("unexpected operating system")
	}
	if (runtime.GOOS == "darwin" || runtime.GOOS == "ios") && (sys.Release == "" || sys.Model == "") {
		t.Fatal("missing Apple product metadata")
	}
}
