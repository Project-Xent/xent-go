package items_view

import (
	"fmt"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

type invokeMsg int

type State struct {
	invoked int
}

func New() *State { return &State{invoked: -1} }

func (s *State) Update(msg xent.Msg) xent.Cmd {
	switch m := msg.(type) {
	case invokeMsg:
		s.invoked = int(m)
	}
	return nil
}

func itemsCell(i int) xent.Element {
	return xent.Card{AlignItems: xent.AlignCenter, Padding: new(xent.All(12)), Children: xent.Elements{
		xent.Text{Text: fmt.Sprintf("Item %d", i), FontWeight: xent.FontWeightSemiBold},
		xent.Text{Text: "Tap to invoke", FontSize: 11},
	}}
}

func (s *State) View() xent.Element {
	inv := "Tap a cell to invoke."
	if s.invoked >= 0 {
		inv = fmt.Sprintf("Invoked: %d", s.invoked)
	}
	return xent.Column{Gap: 20, AlignItems: xent.AlignStretch, Children: xent.Elements{
		common.Header(
			"ItemsView",
			"ItemsRepeater + layout + ItemContainer chrome. Here: a wrapping flow of 24 cards.",
		),
		common.Example(
			"Flow layout with ItemInvoked (no selection chrome).",
			xent.Column{Gap: 12, AlignItems: xent.AlignStretch, Children: xent.Elements{
				xent.ItemsView{
					Height: 360, ItemHeight: 96, ItemWidth: 140, Gap: 8, SelectionMode: xent.SelectionModeNone,
					OnInvoke: func(i int) xent.Msg { return invokeMsg(i) },
					Count:    24,
					Item:     itemsCell,
				},
				xent.Text{Text: inv, FontSize: 13},
			}},
		),
	}}
}
