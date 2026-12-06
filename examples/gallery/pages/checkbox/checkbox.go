package checkbox

import (
	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

const (
	stateChecked       = 1
	stateIndeterminate = 2
)

type twoMsg bool
type threeMsg int
type enabledMsg bool

type State struct {
	two     bool
	three   int
	enabled bool
}

func New() *State { return &State{three: stateIndeterminate} }

func (s *State) Update(msg xent.Msg) {
	switch m := msg.(type) {
	case twoMsg:
		s.two = bool(m)
	case threeMsg:
		s.three = int(m)
	case enabledMsg:
		s.enabled = bool(m)
	}
}

func (s *State) View() xent.Child {
	twoOut := "Unchecked"
	if s.two {
		twoOut = "Checked"
	}
	threeOut := "Unchecked"
	switch s.three {
	case stateChecked:
		threeOut = "Checked"
	case stateIndeterminate:
		threeOut = "Indeterminate"
	}
	return xent.Column().Gap(20).Items(xent.FlexAlignStretch).Children(
		common.Header("CheckBox", "CheckBox controls let the user select a combination of binary options."),
		common.Example(
			"A 2-state CheckBox.",
			common.Demo(
				[]xent.Child{
					xent.Checkbox("Two-state CheckBox").Checked(s.two).OnChange(func(v bool) xent.Msg { return twoMsg(v) }),
				},
				twoOut,
			),
		),
		common.Example(
			"A 3-state CheckBox: a click cycles unchecked, checked, indeterminate.",
			common.Demo(
				[]xent.Child{
					xent.Checkbox("Three-state CheckBox").
						Checked(s.three == stateChecked).
						Indeterminate(s.three == stateIndeterminate).
						Threestate(true).
						OnState(func(v int) xent.Msg { return threeMsg(v) }),
				},
				threeOut,
			),
		),
		common.Example(
			"CheckBoxes can be disabled.",
			common.Card(
				xent.Checkbox("Enabled option").Checked(s.enabled).OnChange(func(v bool) xent.Msg { return enabledMsg(v) }),
				xent.Checkbox("Disabled option").Enabled(false),
				xent.Checkbox("Disabled and checked").Checked(true).Enabled(false),
			),
		),
	)
}
