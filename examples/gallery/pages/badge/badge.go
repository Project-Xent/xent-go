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

func (s *State) Update(msg xent.Msg) {
	switch m := msg.(type) {
	case deltaMsg:
		s.value = max(s.value+int(m), 0)
	}
}

func (s *State) View() xent.Child {
	return xent.Column().Gap(20).Items(xent.FlexAlignStretch).Children(
		common.Header(
			"InfoBadge",
			"InfoBadges are non-intrusive notification indicators: dot, number, or icon.",
		),
		common.Example(
			"Dot, numeric, and icon badges sharing one counter.",
			common.Demo(
				[]xent.Child{
					xent.Row().Gap(24).Items(xent.FlexAlignCenter).Wrap(xent.FlexWrapWrap).Children(
						xent.Badge(),
						xent.Badge().Badgemode(xent.BadgeModeNumber).Value(s.value),
						xent.Badge().Badgemode(xent.BadgeModeIcon).Icon("Mail"),
						xent.Iconbutton().Icon("Add").OnInvoke(deltaMsg(1)).A11y(xent.NewA11y().Name("Add")),
						xent.Iconbutton().Icon("Minus").OnInvoke(deltaMsg(-1)).A11y(xent.NewA11y().Name("Minus")),
					),
				},
				fmt.Sprintf("Badge value: %d", s.value),
			),
		),
	)
}
