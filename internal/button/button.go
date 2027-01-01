// Package button ties a configured button to the responses it displays.
package button

import (
	"fmt"

	"ImOverlord/call-bell/internal/config"
	"ImOverlord/call-bell/internal/responses"
)

// Button is a configured button together with its responses.
type Button struct {
	config.Buttons

	picker *responses.Responses
}

// New loads the button's own responses file, or uses fallback if it has none.
func New(conf config.Buttons, fallback *responses.Responses) (*Button, error) {
	if conf.Responses == "" {
		return &Button{Buttons: conf, picker: fallback}, nil
	}

	loaded, err := responses.Load(conf.Responses)
	if err != nil {
		return nil, fmt.Errorf("button %q: %w", conf.Type, err)
	}

	return &Button{Buttons: conf, picker: loaded}, nil
}

// NewMap returns the buttons keyed by their type. The first button of a given type wins.
func NewMap(confs []config.Buttons, fallback *responses.Responses) (map[string]*Button, error) {
	buttons := make(map[string]*Button, len(confs))
	for _, conf := range confs {
		if _, found := buttons[conf.Type]; found {
			continue
		}
		btn, err := New(conf, fallback)
		if err != nil {
			return nil, err
		}
		buttons[conf.Type] = btn
	}
	return buttons, nil
}

// Response returns a random line for this button.
func (b *Button) Response() (string, error) {
	return b.picker.GetRandom()
}
