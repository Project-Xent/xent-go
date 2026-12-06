package flipview

import (
	"fmt"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

var titles = [...]string{"Sunrise", "Forest", "Ocean", "Dunes", "Aurora"}

type selectMsg int

type State struct {
	page int
}

func New() *State { return &State{} }

func (s *State) Update(msg xent.Msg) {
	switch m := msg.(type) {
	case selectMsg:
		s.page = int(m)
	}
}

func flipPage(i int) xent.Child {
	return xent.Card().Items(xent.FlexAlignCenter).Justify(xent.FlexJustifyCenter).Children(
		xent.Text(titles[i]).Fontsize(32).Fontweight(xent.FontWeightSemiBold),
		xent.Text(fmt.Sprintf("Page %d of 5", i+1)).Fontsize(13),
	)
}

func (s *State) View() xent.Child {
	pages := make([]xent.Child, len(titles))
	for i := range titles {
		pages[i] = flipPage(i)
	}
	return xent.Column().Gap(20).Items(xent.FlexAlignStretch).Children(
		common.Header(
			"FlipView",
			"One page at a time: hover for the nav arrows, use the wheel or arrow keys, or drive it from the PipsPager below — both post the same message.",
		),
		common.Example(
			"FlipView + PipsPager sharing one selected index.",
			xent.Column().Gap(12).Items(xent.FlexAlignCenter).Children(
				xent.Flip().W(560).H(300).Sel(s.page).OnSelect(func(i int) xent.Msg { return selectMsg(i) }).Extend(pages),
				xent.Pips().Nitem(5).Sel(s.page).Nav(xent.PipsNavVisOnHover).OnSelect(func(i int) xent.Msg { return selectMsg(i) }),
			),
		),
	)
}
