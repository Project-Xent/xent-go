package numberbox

import (
	"fmt"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

type quantityMsg float64

type State struct {
	quantity float64
}

func New() *State {
	return &State{quantity: 1}
}

func (s *State) Update(msg xent.Msg) {
	switch m := msg.(type) {
	case quantityMsg:
		s.quantity = float64(m)
	}
}

func (s *State) View() xent.Child {
	return xent.Column().Gap(20).Items(xent.FlexAlignStretch).Children(
		common.Header(
			"NumberBox",
			"Use a NumberBox for numeric input with spin buttons, wheel, and keyboard support.",
		),
		common.Example(
			"A NumberBox with spin buttons (0–100).",
			common.Demo(
				[]xent.Child{
					xent.Number().Min(0).Max(100).Step(1).Value(s.quantity).OnChange(func(v float64) xent.Msg { return quantityMsg(v) }),
				},
				fmt.Sprintf("Quantity: %.0f", s.quantity),
			),
		),
	)
}
