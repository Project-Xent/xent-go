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

func (s *State) Update(msg xent.Msg) {
	switch m := msg.(type) {
	case invokeMsg:
		s.invoked = int(m)
	}
}

func itemsCell(i int) xent.Child {
	return xent.Card().P(12).Items(xent.FlexAlignCenter).Children(
		xent.Text(fmt.Sprintf("Item %d", i)).Fontweight(xent.FontWeightSemiBold),
		xent.Text("Tap to invoke").Fontsize(11),
	)
}

func (s *State) View() xent.Child {
	inv := "Tap a cell to invoke."
	if s.invoked >= 0 {
		inv = fmt.Sprintf("Invoked: %d", s.invoked)
	}
	return xent.Column().Gap(20).Items(xent.FlexAlignStretch).Children(
		common.Header(
			"ItemsView",
			"ItemsRepeater + layout + ItemContainer chrome. Here: a wrapping flow of 24 cards.",
		),
		common.Example(
			"Flow layout with ItemInvoked (no selection chrome).",
			xent.Column().Gap(12).Items(xent.FlexAlignStretch).Children(
				xent.Itemsview().H(360).Itemh(96).Itemw(140).Gap(8).Mode(xent.ListSelModeNone).Invoked(true).OnInvoke(func(i int) xent.Msg { return invokeMsg(i) }).Items(24, itemsCell),
				xent.Text(inv).Fontsize(13),
			),
		),
	)
}
