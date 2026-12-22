package main

import "C"

import (
	"log"
	"unsafe"

	"github.com/anomalyco/rune/go"
)

//export GoRuneView
func GoRuneView() unsafe.Pointer {
	app, err := counter()
	if err != nil {
		log.Print(err)
		return nil
	}
	view, err := rune.NewView(app)
	if err != nil {
		log.Print(err)
	}
	return view
}

func main() {}
