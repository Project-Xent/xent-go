package toggle

import (
	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

type lightMsg bool

type State struct {
	on bool
}

func New() *State { return &State{} }

func (s *State) Update(msg xent.Msg) {
	switch m := msg.(type) {
	case lightMsg:
		s.on = bool(m)
	}
}

func (s *State) View() xent.Child {
	label := "Off"
	out := "The lights are off."
	if s.on {
		label = "On"
		out = "The lights are on."
	}
	return xent.Column().Gap(20).Items(xent.FlexAlignStretch).Children(
		common.Header(
			"ToggleSwitch",
			"Use a ToggleSwitch for binary on/off settings that take effect immediately.",
		),
		common.Example(
			"A simple ToggleSwitch.",
			common.Demo(
				[]xent.Child{
					xent.Row().Gap(12).Items(xent.FlexAlignCenter).Children(
						xent.Toggleswitch().Checked(s.on).OnChange(func(v bool) xent.Msg { return lightMsg(v) }),
						xent.Text(label),
					),
				},
				out,
			),
		),
	)
}
