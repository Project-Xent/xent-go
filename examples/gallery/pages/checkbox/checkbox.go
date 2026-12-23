package checkbox

import (
	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

type twoMsg bool
type threeMsg xent.CheckState
type enabledMsg bool

type State struct {
	two     bool
	three   xent.CheckState
	enabled bool
}

func New() *State { return &State{three: xent.CheckStateIndeterminate} }

func (s *State) Update(msg xent.Msg) xent.Cmd {
	switch m := msg.(type) {
	case twoMsg:
		s.two = bool(m)
	case threeMsg:
		s.three = xent.CheckState(m)
	case enabledMsg:
		s.enabled = bool(m)
	}
	return nil
}

func (s *State) View() xent.Element {
	twoOut := "Unchecked"
	if s.two {
		twoOut = "Checked"
	}
	threeOut := "Unchecked"
	switch s.three {
	case xent.CheckStateChecked:
		threeOut = "Checked"
	case xent.CheckStateIndeterminate:
		threeOut = "Indeterminate"
	}
	return xent.Column{Gap: 20, AlignItems: xent.AlignStretch, Children: xent.Elements{
		common.Header("CheckBox", "CheckBox controls let the user select a combination of binary options."),
		common.Example(
			"A 2-state CheckBox.",
			common.Demo(
				xent.Elements{
					xent.CheckBox{
						Text: "Two-state CheckBox", Checked: s.two,
						OnChange: func(v bool) xent.Msg { return twoMsg(v) },
					},
				},
				twoOut,
			),
		),
		common.Example(
			"A 3-state CheckBox: a click cycles unchecked, checked, indeterminate.",
			common.Demo(
				xent.Elements{
					xent.CheckBox{
						Text: "Three-state CheckBox", Checked: s.three == xent.CheckStateChecked,
						Indeterminate: s.three == xent.CheckStateIndeterminate, ThreeState: true,
						OnChangeState: func(v xent.CheckState) xent.Msg { return threeMsg(v) },
					},
				},
				threeOut,
			),
		),
		common.Example(
			"CheckBoxes can be disabled.",
			common.Card(
				xent.CheckBox{
					Text: "Enabled option", Checked: s.enabled,
					OnChange: func(v bool) xent.Msg { return enabledMsg(v) },
				},
				xent.CheckBox{Text: "Disabled option", Disabled: true},
				xent.CheckBox{Text: "Disabled and checked", Checked: true, Disabled: true},
			),
		),
	}}
}
