//go:build cgo && darwin

package rune

import (
	"runtime"
	"syscall"
)

func hostSystem() (release, model string) {
	release, _ = syscall.Sysctl("kern.osproductversion")
	selector := "hw.model"
	if runtime.GOOS == "ios" {
		selector = "hw.machine"
	}
	model, _ = syscall.Sysctl(selector)
	return release, model
}
