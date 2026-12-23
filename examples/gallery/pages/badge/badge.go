package badge

import (
	"fmt"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

type deltaMsg int

type State struct {
	value int
}

func New() *State { return &State{value: 5} }

func (s *State) Update(msg xent.Msg) xent.Cmd {
	switch m := msg.(type) {
	case deltaMsg:
		s.value = max(s.value+int(m), 0)
	}
	return nil
}

func (s *State) View() xent.Element {
	return xent.Column{Gap: 20, AlignItems: xent.AlignStretch, Children: xent.Elements{
		common.Header(
			"InfoBadge",
			"InfoBadges are non-intrusive notification indicators: dot, number, or icon.",
		),
		common.Example(
			"Dot, numeric, and icon badges sharing one counter.",
			common.Demo(
				xent.Elements{
					xent.Row{Gap: 24, AlignItems: xent.AlignCenter, Wrap: true, Children: xent.Elements{
						xent.InfoBadge{},
						xent.InfoBadge{Mode: xent.BadgeModeNumber, Value: s.value},
						xent.InfoBadge{Mode: xent.BadgeModeIcon, Icon: "Mail"},
						xent.Button{Icon: "Add", OnClick: deltaMsg(1), A11y: &xent.A11y{Name: "Add"}},
						xent.Button{Icon: "Minus", OnClick: deltaMsg(-1), A11y: &xent.A11y{Name: "Minus"}},
					}},
				},
				fmt.Sprintf("Badge value: %d", s.value),
			),
		),
	}}
}
