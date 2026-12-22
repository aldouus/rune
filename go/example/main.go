//go:build !android && !ios

package main

import (
	"log"
	"os"
	"runtime"

	"github.com/anomalyco/rune/go"
)

func init() {
	if runtime.GOOS != "js" {
		runtime.LockOSThread()
	}
}

func main() {
	app, err := counter()
	if err != nil {
		log.Fatal(err)
	}
	if err := rune.Run(app); err != nil {
		log.Fatal(err)
	}
	// TinyGo needs an explicit exit when main returns from a JS callback.
	if runtime.GOOS == "js" {
		os.Exit(0)
	}
}
