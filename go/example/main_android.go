package main

import "C"

import (
	"unsafe"

	ui "github.com/anomalyco/rune/go"
)

//export JNI_OnLoad
func JNI_OnLoad(vm, reserved unsafe.Pointer) C.int {
	return C.int(ui.AndroidLoad(vm, counter))
}

func main() {}
