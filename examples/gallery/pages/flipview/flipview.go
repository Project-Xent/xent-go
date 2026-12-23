package flipview

import (
	"fmt"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

var titles = [...]string{"Sunrise", "Forest", "Ocean", "Dunes", "Aurora"}

type selectMsg int

type wrapMsg int
type endlessMsg int

type State struct {
	page    int
	wrap    int
	endless int
}

func New() *State { return &State{} }

func (s *State) Update(msg xent.Msg) xent.Cmd {
	switch m := msg.(type) {
	case selectMsg:
		s.page = int(m)
	case wrapMsg:
		s.wrap = int(m)
	case endlessMsg:
		s.endless = int(m)
	}
	return nil
}

func flipPage(i int) xent.Element {
	return xent.Card{AlignItems: xent.AlignCenter, Justify: xent.JustifyCenter, Children: xent.Elements{
		xent.Text{Text: titles[i], FontSize: 32, FontWeight: xent.FontWeightSemiBold},
		xent.Text{Text: fmt.Sprintf("Page %d of 5", i+1), FontSize: 13},
	}}
}

func (s *State) View() xent.Element {
	pages := make(xent.Elements, len(titles))
	for i := range titles {
		pages[i] = flipPage(i)
	}
	return xent.Column{Gap: 20, AlignItems: xent.AlignStretch, Children: xent.Elements{
		common.Header(
			"FlipView",
			"One page at a time: hover for the nav arrows, use the wheel or arrow keys, or drive it from the PipsPager below — both post the same message.",
		),
		common.Example(
			"FlipView + PipsPager sharing one selected index.",
			xent.Column{Gap: 12, AlignItems: xent.AlignCenter, Children: xent.Elements{
				xent.FlipView{
					Width: 560, Height: 300, SelectedIndex: s.page,
					OnSelect: func(i int) xent.Msg { return selectMsg(i) },
					Children: pages,
				},
				xent.PipsPager{
					Count: 5, SelectedIndex: s.page, Buttons: xent.PipsButtonVisibilityOnHover,
					OnSelect: func(i int) xent.Msg { return selectMsg(i) },
				},
			}},
		),
		common.Example(
			"PipsPager with Wrap, PreviousButton=Visible, NextButton=OnHover.",
			common.Demo(
				xent.Elements{
					xent.PipsPager{
						Count: 5, SelectedIndex: s.wrap, Wrap: true,
						PreviousButton: xent.PipsButtonVisibilityVisible, NextButton: xent.PipsButtonVisibilityOnHover,
						OnSelect: func(i int) xent.Msg { return wrapMsg(i) },
					},
				},
				fmt.Sprintf("Page %d of 5", s.wrap+1),
			),
		),
		common.Example(
			"PipsPager without a known page count: a negative count keeps adding pages.",
			common.Demo(
				xent.Elements{
					xent.PipsPager{
						Count: -1, SelectedIndex: s.endless,
						PreviousButton: xent.PipsButtonVisibilityVisible, NextButton: xent.PipsButtonVisibilityVisible,
						OnSelect: func(i int) xent.Msg { return endlessMsg(i) },
					},
				},
				fmt.Sprintf("Page %d", s.endless+1),
			),
		),
	}}
}
