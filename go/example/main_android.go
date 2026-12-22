package main

import "C"

import (
	"unsafe"

	"github.com/anomalyco/rune/go"
)

//export JNI_OnLoad
func JNI_OnLoad(vm, reserved unsafe.Pointer) C.int {
	return C.int(rune.AndroidLoad(vm, func() rune.App {
		app, err := counter()
		if err != nil {
			return rune.App{OnReady: func(*rune.Host) error { return err }}
		}
		return app
	}))
}

func main() {}
