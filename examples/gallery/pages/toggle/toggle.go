package toggle

import (
	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

type lightMsg bool
type workMsg bool

type State struct {
	on      bool
	working bool
}

func New() *State { return &State{} }

func (s *State) Update(msg xent.Msg) xent.Cmd {
	switch m := msg.(type) {
	case lightMsg:
		s.on = bool(m)
	case workMsg:
		s.working = bool(m)
	}
	return nil
}

func (s *State) View() xent.Element {
	out := "The lights are off."
	work := "Do work"
	if s.on {
		out = "The lights are on."
	}
	if s.working {
		work = "Working"
	}
	return xent.Column{Gap: 20, AlignItems: xent.AlignStretch, Children: xent.Elements{
		common.Header(
			"ToggleSwitch",
			"Use a ToggleSwitch for binary on/off settings that take effect immediately.",
		),
		common.Example(
			"A simple ToggleSwitch.",
			common.Demo(
				xent.Elements{
					xent.ToggleSwitch{Checked: s.on, OnChange: func(v bool) xent.Msg { return lightMsg(v) }},
				},
				out,
			),
		),
		common.Example(
			"A ToggleSwitch with custom Header, OnContent, and OffContent.",
			common.Demo(
				xent.Elements{
					xent.ToggleSwitch{
						Checked: s.working, Header: "Toggle work", OnContent: "Working", OffContent: "Do work",
						OnChange: func(v bool) xent.Msg { return workMsg(v) },
					},
				},
				work,
			),
		),
	}}
}
