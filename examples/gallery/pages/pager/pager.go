package pager

import (
	"fmt"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

type selectMsg int

type State struct {
	page int
}

func New() *State { return &State{} }

func (s *State) Update(msg xent.Msg) {
	if m, ok := msg.(selectMsg); ok {
		s.page = int(m)
	}
}

func (s *State) View() xent.Child {
	onSelect := func(i int) xent.Msg { return selectMsg(i) }
	return xent.Column().Gap(20).Items(xent.FlexAlignStretch).Children(
		common.Header(
			"PagerControl",
			"A numeric/arrow pager (distinct from the dot PipsPager): First/Previous/Next/Last buttons around a number panel with ellipses, a NumberBox, or a ComboBox.",
		),
		common.Example(
			"Number panel (32 pages) with First/Last buttons.",
			xent.Card().Gap(12).Items(xent.FlexAlignStart).Children(
				xent.Pager().
					Nitem(32).
					Sel(s.page).
					Display(xent.PagerDisplayModeButtonPanel).
					First(xent.PagerButtonVisVisible).
					Last(xent.PagerButtonVisVisible).
					OnSelect(onSelect),
				xent.Text(fmt.Sprintf("Page %d of 32", s.page+1)).Fontsize(13),
			),
		),
		common.Example(
			"NumberBox display.",
			xent.Pager().Nitem(32).Sel(s.page).Display(xent.PagerDisplayModeNumberBox).OnSelect(onSelect),
		),
		common.Example(
			"ComboBox display.",
			xent.Pager().Nitem(32).Sel(s.page).Display(xent.PagerDisplayModeComboBox).OnSelect(onSelect),
		),
	)
}
