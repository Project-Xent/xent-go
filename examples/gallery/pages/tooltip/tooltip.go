package tooltip

import (
	"fmt"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

type tipMsg struct{}

type State struct {
	events int
}

func New() *State {
	return &State{}
}

func (s *State) Update(msg xent.Msg) xent.Cmd {
	if _, ok := msg.(tipMsg); ok {
		s.events++
	}
	return nil
}

func (s *State) View() xent.Element {
	return xent.Column{Gap: 20, AlignItems: xent.AlignStretch, Children: xent.Elements{
		common.Header("ToolTip", "Give any element a ToolTip; it shows after a short hover."),
		common.Example(
			"A Button with a ToolTip.",
			common.Card(
				xent.Row{Gap: 8, AlignItems: xent.AlignCenter, Wrap: true, Children: xent.Elements{
					xent.Button{Text: "Hover me", ToolTip: "A simple ToolTip on a Button"},
					xent.Button{Icon: "Save", ToolTip: "Icon-only buttons especially need one", A11y: &xent.A11y{Name: "Save"}},
				}},
			),
		),
		common.Example(
			"ToolTip with custom Placement, Offset, TargetID, and Opened/Closed events.",
			common.Demo(
				xent.Elements{
					xent.Row{Gap: 12, AlignItems: xent.AlignCenter, Children: xent.Elements{
						xent.ToolTip{
							Target:    xent.Button{Text: "Hover (points to target)"},
							Text:      "Below the pointer, or below [Anchor] on keyboard focus",
							Placement: xent.FlyoutPlacementBottom, OffsetX: 12, OffsetY: 6, TargetID: "tip-anchor",
							OnOpened: tipMsg{}, OnClosed: tipMsg{},
						},
						xent.Text{
							Text: "[Anchor]", FontWeight: xent.FontWeightSemiBold, A11y: &xent.A11y{ID: "tip-anchor"},
						},
					}},
				},
				fmt.Sprintf("Opened/Closed events: %d", s.events),
			),
		),
	}}
}
