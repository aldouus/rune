//go:build cgo && darwin && !ios

package rune

import "syscall"

func hostSystem() (release, model string) {
	release, _ = syscall.Sysctl("kern.osproductversion")
	model, _ = syscall.Sysctl("hw.model")
	return release, model
}
