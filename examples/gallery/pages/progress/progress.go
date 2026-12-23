package progress

import (
	"fmt"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

type valueMsg float64
type indeterminateMsg bool

type State struct {
	value         float64
	indeterminate bool
}

func New() *State {
	return &State{value: 60}
}

func (s *State) Update(msg xent.Msg) xent.Cmd {
	switch m := msg.(type) {
	case valueMsg:
		s.value = float64(m)
	case indeterminateMsg:
		s.indeterminate = bool(m)
	}
	return nil
}

func bar(value float64, indeterminate bool, state xent.ProgressState) xent.Element {
	return xent.ProgressBar{Width: 400, Value: value, Indeterminate: indeterminate, State: state}
}

func (s *State) View() xent.Element {
	return xent.Column{Gap: 20, AlignItems: xent.AlignStretch, Children: xent.Elements{
		common.Header(
			"Progress",
			"ProgressBar and ProgressRing show determinate progress or indeterminate activity.",
		),
		common.Example(
			"Bar and ring bound to the same slider.",
			xent.Card{Gap: new(16.0), AlignItems: xent.AlignStretch, Children: xent.Elements{
				xent.Row{
					Gap: 16, AlignItems: xent.AlignCenter, Justify: xent.JustifySpaceBetween, Fill: true,
					Wrap: true,
					Children: xent.Elements{
						xent.Slider{Width: 300, Value: s.value, OnChange: func(v float64) xent.Msg { return valueMsg(v) }},
						xent.Text{Text: fmt.Sprintf("%.0f%%", s.value)},
						xent.CheckBox{
							Text: "Indeterminate", Checked: s.indeterminate,
							OnChange: func(v bool) xent.Msg { return indeterminateMsg(v) },
						},
					},
				},
				xent.ProgressBar{Value: s.value, Indeterminate: s.indeterminate},
				xent.ProgressRing{Value: s.value, Indeterminate: s.indeterminate},
			}},
		),
		common.Example(
			"ProgressBar can be paused or show an error, determinate or not.",
			xent.Card{Gap: new(16.0), AlignItems: xent.AlignStretch, Children: xent.Elements{
				bar(s.value, false, 0),
				bar(s.value, false, xent.ProgressStatePaused),
				bar(s.value, false, xent.ProgressStateError),
				bar(0, true, xent.ProgressStatePaused),
				bar(0, true, xent.ProgressStateError),
			}},
		),
	}}
}
