package pager

import (
	"fmt"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

type selectMsg int
type numberMsg int
type comboMsg int

type State struct {
	page   int
	number int
	combo  int
}

func New() *State { return &State{} }

func (s *State) Update(msg xent.Msg) xent.Cmd {
	switch m := msg.(type) {
	case selectMsg:
		s.page = int(m)
	case numberMsg:
		s.number = int(m)
	case comboMsg:
		s.combo = int(m)
	}
	return nil
}

func (s *State) View() xent.Element {
	return xent.Column{Gap: 20, AlignItems: xent.AlignStretch, Children: xent.Elements{
		common.Header(
			"PagerControl",
			"A numeric/arrow pager (distinct from the dot PipsPager): First/Previous/Next/Last buttons around a number panel with ellipses, a NumberBox, or a ComboBox.",
		),
		common.Example(
			"Number panel (32 pages) with First/Last buttons.",
			xent.Card{Gap: new(12.0), AlignItems: xent.AlignStart, Children: xent.Elements{
				xent.PagerControl{
					Count: 32, SelectedIndex: s.page, DisplayMode: xent.PagerDisplayModeButtonPanel,
					FirstButton: xent.PagerButtonVisibilityVisible,
					LastButton:  xent.PagerButtonVisibilityVisible, OnSelect: func(i int) xent.Msg { return selectMsg(i) },
				},
				xent.Text{Text: fmt.Sprintf("Page %d of 32", s.page+1), FontSize: 13},
			}},
		),
		common.Example(
			"NumberBox display.",
			xent.PagerControl{
				Count: 32, SelectedIndex: s.number, DisplayMode: xent.PagerDisplayModeNumberBox,
				OnSelect: func(i int) xent.Msg { return numberMsg(i) },
			},
		),
		common.Example(
			"ComboBox display.",
			xent.PagerControl{
				Count: 32, SelectedIndex: s.combo, DisplayMode: xent.PagerDisplayModeComboBox,
				OnSelect: func(i int) xent.Msg { return comboMsg(i) },
			},
		),
	}}
}
