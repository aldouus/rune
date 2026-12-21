//go:build cgo && !js

package rune

import (
	"encoding/json"
	"errors"
	"strings"
)

// ColorScheme selects the appearance of system controls. Viewport.Dark
// continues to report the user's system preference.
type ColorScheme string

const (
	System ColorScheme = "system"
	Light  ColorScheme = "light"
	Dark   ColorScheme = "dark"
)

// Feedback selects a platform vibration pattern. Unsupported devices ignore it.
type Feedback string

const (
	Selection     Feedback = "selection"
	ImpactLight   Feedback = "light"
	ImpactMedium  Feedback = "medium"
	ImpactHeavy   Feedback = "heavy"
	NotifySuccess Feedback = "success"
	NotifyWarning Feedback = "warning"
	NotifyError   Feedback = "error"
)

// Keep native actions separate from the declarative tree protocol. Only
// native Go code can request these actions, even if a remote peer owns a tree.
func (h *Host) platform(command uint8, value string) error {
	if strings.IndexByte(value, 0) >= 0 {
		return errors.New("rune: a native argument contains a null character")
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.native == nil {
		return ErrClosed
	}
	return h.native(command, value)
}

// SetTitle updates the window's title without rebuilding the tree.
func (h *Host) SetTitle(title string) error { return h.platform(0, title) }

// SetColorScheme changes native chrome and system controls.
func (h *Host) SetColorScheme(scheme ColorScheme) error { return h.platform(1, string(scheme)) }

// Haptic requests feedback for a user action.
func (h *Host) Haptic(pattern Feedback) error { return h.platform(2, string(pattern)) }

// CopyText requests a clipboard write. A failed write emits an ActionError event.
func (h *Host) CopyText(text string) error { return h.platform(3, text) }

// RequestPaste asks the platform to paste into the focused field. The field
// receives a normal input event. Call this only for a user's paste action,
// after the target has focus.
func (h *Host) RequestPaste() error { return h.platform(6, "") }

// OpenURL requests an HTTP, HTTPS or mailto link. Only call this in response
// to a user action. An invalid or refused link emits an ActionError event.
func (h *Host) OpenURL(target string) error { return h.platform(4, target) }

// SetFontFamilies changes Rune's sans and mono slots across native windows.
// Pass comma-separated CSS family names. An empty list restores the default.
func (h *Host) SetFontFamilies(sans, mono string) error {
	if sans == "" {
		sans = "Inter"
	}
	if mono == "" {
		mono = "ui-monospace"
	}
	lists, err := json.Marshal([2]string{sans, mono})
	if err != nil {
		return err
	}
	return h.platform(5, string(lists))
}
