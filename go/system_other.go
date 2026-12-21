//go:build cgo && !js && !darwin && !android

package rune

func hostSystem() (string, string) { return "", "" }
