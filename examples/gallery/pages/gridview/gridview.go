package gridview

import (
	"fmt"
	"strconv"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

var gridGroups = []int{7, 12, 3, 18, 5, 9, 14, 2, 11, 6}

type selectMsg int

type State struct {
	sel int
}

func New() *State { return &State{sel: -1} }

func (s *State) Update(msg xent.Msg) {
	switch m := msg.(type) {
	case selectMsg:
		s.sel = int(m)
	}
}

func gridCell(i int) xent.Child {
	return xent.Column().Items(xent.FlexAlignCenter).Justify(xent.FlexJustifyCenter).Children(
		xent.Text(strconv.Itoa(i)).Fontsize(20).Fontweight(xent.FontWeightSemiBold),
		xent.Text(fmt.Sprintf("Item %d", i)).Fontsize(11),
	)
}

func gridHeader(group int) xent.Child {
	return xent.Text(fmt.Sprintf("Group %d", group+1))
}

func (s *State) View() xent.Child {
	status := "Nothing selected yet."
	if s.sel >= 0 {
		status = fmt.Sprintf("Selected cell: %d", s.sel)
	}
	return xent.Column().Gap(20).Items(xent.FlexAlignStretch).Children(
		common.Header(
			"GridView",
			"The same virtualized items host wrapping cells across auto-fit columns. Arrow keys navigate in 2D; the selection ring is the WinUI accent border.",
		),
		common.Example(
			"10,000 uniform cells; columns follow the width.",
			xent.Column().Gap(12).Items(xent.FlexAlignStretch).Children(
				xent.Gridview().H(420).Itemh(104).Itemw(152).Sel(s.sel).OnSelect(func(i int) xent.Msg { return selectMsg(i) }).Items(10_000, gridCell),
				xent.Text(status).Fontsize(13),
			),
		),
		common.Example(
			"Grouped: each group starts a new row under its header; headers stick while the group is in view.",
			xent.Gridview().H(420).Itemh(104).Itemw(152).Sel(-1).Groups(gridGroups, gridHeader).Items(0, gridCell),
		),
	)
}
