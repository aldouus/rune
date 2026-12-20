//go:build !android && !ios

package main

import (
	"log"
	"os"
	"runtime"

	ui "github.com/anomalyco/rune/go"
)

func init() {
	if runtime.GOOS != "js" {
		runtime.LockOSThread()
	}
}

func main() {
	if err := ui.Run(counter()); err != nil {
		log.Fatal(err)
	}
	// TinyGo needs an explicit exit when main returns from a JS callback.
	if runtime.GOOS == "js" {
		os.Exit(0)
	}
}
