package ui

import (
	"errors"

	"github.com/anomalyco/rune/go"
)

// NewApp renders view immediately, then after each handled event. Use one
// instance per window. Change model state inside event handlers. For apps
// with worker updates, use Renderer.Render under the same lock as the model.
func NewApp(options rune.Options, view func() Element) (rune.App, error) {
	var r Renderer
	return r.App(options, view)
}

// App is NewApp with an explicit renderer, for example to reserve replay IDs.
func (r *Renderer) App(options rune.Options, view func() Element) (rune.App, error) {
	if view == nil || r.Count() != 0 {
		return rune.App{}, errors.New("rune: an app needs a view and a fresh renderer")
	}
	initial, err := r.Render(view())
	if err != nil {
		return rune.App{}, err
	}
	return rune.App{
		Options: options,
		Initial: initial,
		OnEvent: func(host *rune.Host, event rune.Event) error {
			if event.Type == rune.Error {
				return errors.New(event.Message)
			}
			if !r.Handle(event) {
				return nil
			}
			blur := event.Type == rune.Submit && r.current.nodes[event.ID].props["single_line"] == true
			patch, err := r.Render(view())
			if err != nil {
				return err
			}
			if blur {
				patch = append(patch, rune.Blur())
			}
			if len(patch) == 0 {
				return nil
			}
			return host.Apply(patch)
		},
	}, nil
}
