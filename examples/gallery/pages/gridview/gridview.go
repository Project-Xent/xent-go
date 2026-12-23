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

func (s *State) Update(msg xent.Msg) xent.Cmd {
	switch m := msg.(type) {
	case selectMsg:
		s.sel = int(m)
	}
	return nil
}

func gridCell(i int) xent.Element {
	return xent.Column{AlignItems: xent.AlignCenter, Justify: xent.JustifyCenter, Children: xent.Elements{
		xent.Text{Text: strconv.Itoa(i), FontSize: 20, FontWeight: xent.FontWeightSemiBold},
		xent.Text{Text: fmt.Sprintf("Item %d", i), FontSize: 11},
	}}
}

func gridHeader(group int) xent.Element {
	return xent.Text{Text: fmt.Sprintf("Group %d", group+1)}
}

func (s *State) View() xent.Element {
	status := "Nothing selected yet."
	if s.sel >= 0 {
		status = fmt.Sprintf("Selected cell: %d", s.sel)
	}
	return xent.Column{Gap: 20, AlignItems: xent.AlignStretch, Children: xent.Elements{
		common.Header(
			"GridView",
			"The same virtualized items host wrapping cells across auto-fit columns. Arrow keys navigate in 2D; the selection ring is the WinUI accent border.",
		),
		common.Example(
			"10,000 uniform cells; columns follow the width.",
			xent.Column{Gap: 12, AlignItems: xent.AlignStretch, Children: xent.Elements{
				xent.GridView{
					Height: 420, ItemHeight: 104, ItemWidth: 152, SelectedIndex: s.sel,
					OnSelect: func(i int) xent.Msg { return selectMsg(i) },
					Count:    10_000, Item: gridCell,
				},
				xent.Text{Text: status, FontSize: 13},
			}},
		),
		common.Example(
			"Grouped: each group starts a new row under its header; headers stick while the group is in view.",
			xent.GridView{
				Height: 420, ItemHeight: 104, ItemWidth: 152, SelectedIndex: -1, Groups: gridGroups,
				GroupHeader: gridHeader, Count: 0, Item: gridCell,
			},
		),
	}}
}
