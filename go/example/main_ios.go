package main

import "C"

import (
	"log"
	"unsafe"

	ui "github.com/anomalyco/rune/go"
)

//export GoRuneView
func GoRuneView() unsafe.Pointer {
	view, err := ui.NewView(counter())
	if err != nil {
		log.Print(err)
	}
	return view
}

func main() {}
