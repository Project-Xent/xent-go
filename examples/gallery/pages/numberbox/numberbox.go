package numberbox

import (
	"fmt"
	"math"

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

func (s *State) Update(msg xent.Msg) xent.Cmd {
	switch m := msg.(type) {
	case quantityMsg:
		s.quantity = float64(m)
	}
	return nil
}

func (s *State) View() xent.Element {
	return xent.Column{Gap: 20, AlignItems: xent.AlignStretch, Children: xent.Elements{
		common.Header(
			"NumberBox",
			"Use a NumberBox for numeric input with spin buttons, wheel, and keyboard support.",
		),
		common.Example(
			"A NumberBox that evaluates expressions.",
			common.Plain(xent.NumberBox{
				Header: "Enter an expression:", Value: math.NaN(), Placeholder: "1 + 2^2", AcceptsExpression: true,
			}),
		),
		common.Example(
			"A NumberBox with spin buttons (0–100).",
			common.Demo(
				xent.Elements{
					xent.NumberBox{
						Header: "Enter an integer:", Min: 0, Max: 100, Step: 1, Value: s.quantity,
						SpinPlacement: xent.SpinButtonPlacementInline,
						OnChange:      func(v float64) xent.Msg { return quantityMsg(v) },
					},
				},
				fmt.Sprintf("Quantity: %.0f", s.quantity),
			),
		),
		common.Example(
			"A NumberBox with compact spin buttons.",
			common.Plain(xent.NumberBox{
				Header: "Enter an integer:", Description: "The spin buttons appear while the box has focus.",
				Value: math.NaN(), Step: 1, LargeStep: 10, SpinPlacement: xent.SpinButtonPlacementCompact,
			}),
		),
	}}
}
