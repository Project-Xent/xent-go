package progress

import (
	"fmt"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

type valueMsg float32
type indeterminateMsg bool

type State struct {
	value         float32
	indeterminate bool
}

func New() *State {
	return &State{value: 60}
}

func (s *State) Update(msg xent.Msg) {
	switch m := msg.(type) {
	case valueMsg:
		s.value = float32(m)
	case indeterminateMsg:
		s.indeterminate = bool(m)
	}
}

func bar(value float32, indeterminate bool, state ...xent.ProgressState) xent.Child {
	p := xent.Progress().W(400).Value(value).Indeterminate(indeterminate)
	if len(state) > 0 {
		return p.State(state[0])
	}
	return p
}

func (s *State) View() xent.Child {
	return xent.Column().Gap(20).Items(xent.FlexAlignStretch).Children(
		common.Header(
			"Progress",
			"ProgressBar and ProgressRing show determinate progress or indeterminate activity.",
		),
		common.Example(
			"Bar and ring bound to the same slider.",
			xent.Card().Gap(16).Items(xent.FlexAlignStretch).Children(
				xent.Row().Gap(16).Items(xent.FlexAlignCenter).Justify(xent.FlexJustifySpaceBetween).Fill(true).Wrap(xent.FlexWrapWrap).Children(
					xent.Slider().W(300).Value(s.value).OnChange(func(v float32) xent.Msg { return valueMsg(v) }),
					xent.Text(fmt.Sprintf("%.0f%%", s.value)),
					xent.Checkbox("Indeterminate").Checked(s.indeterminate).OnChange(func(v bool) xent.Msg { return indeterminateMsg(v) }),
				),
				xent.Progress().Value(s.value).Indeterminate(s.indeterminate),
				xent.Progressring().Value(s.value).Indeterminate(s.indeterminate),
			),
		),
		common.Example(
			"ProgressBar can be paused or show an error, determinate or not.",
			xent.Card().Gap(16).Items(xent.FlexAlignStretch).Children(
				bar(s.value, false),
				bar(s.value, false, xent.ProgressStatePaused),
				bar(s.value, false, xent.ProgressStateError),
				bar(0, true, xent.ProgressStatePaused),
				bar(0, true, xent.ProgressStateError),
			),
		),
	)
}
