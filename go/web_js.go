//go:build js && wasm

package rune

import (
	"encoding/json"
	"errors"
	"syscall/js"
)

// Run mounts an independent JsEmbedHost and yields to the browser between events.
func Run(a App) error {
	mount := js.Global().Get("runeMount")
	if mount.Type() != js.TypeFunction {
		return errors.New("rune: load the web bridge first")
	}
	o := a.Options
	if o.CanvasID == "" {
		o.CanvasID = "rune"
	}
	if o.Width <= 0 {
		o.Width = 640
	}
	if o.Height <= 0 {
		o.Height = 480
	}
	options, err := json.Marshal(o)
	if err != nil {
		return err
	}
	h := newHost()
	receive := js.FuncOf(func(this js.Value, args []js.Value) any {
		h.enqueue([]byte(args[0].String()))
		return nil
	})
	defer receive.Release()
	island := mount.Invoke(o.CanvasID, string(options), receive)
	if island.Type() == js.TypeString {
		return errors.New(island.String())
	}
	defer island.Call("dispose")
	h.dispatch = func(data []byte) error {
		if failure := island.Call("dispatch", string(data)); failure.Type() == js.TypeString {
			return errors.New(failure.String())
		}
		return nil
	}
	if err := h.Apply(a.Initial); err != nil {
		return err
	}
	return a.listen(h)
}
