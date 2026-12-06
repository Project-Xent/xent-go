package scroll_bar

import (
	"fmt"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

type vMsg float64
type hMsg float64

type State struct {
	v float64
	h float64
}

func New() *State { return &State{v: 200.0, h: 0.0} }

func (s *State) Update(msg xent.Msg) {
	switch m := msg.(type) {
	case vMsg:
		s.v = float64(m)
	case hMsg:
		s.h = float64(m)
	}
}

func (s *State) View() xent.Child {
	return xent.Column().Gap(20).Items(xent.FlexAlignStretch).Children(
		common.Header(
			"ScrollBar",
			"A ScrollBar reports where the user asked to scroll to; it moves nothing on its own. ViewportSize is in the same units as the range and decides how much of the track the thumb covers.",
		),
		common.Example(
			"A vertical ScrollBar over a range of 1000 with a viewport of 200.",
			common.Demo(
				[]xent.Child{
					xent.Scrollbar().H(200).Max(1000).Value(s.v).Viewport(200).OnChange(func(x float64) xent.Msg { return vMsg(x) }),
				},
				fmt.Sprintf("%.0f", s.v),
			),
		),
		common.Example(
			"A horizontal ScrollBar. Page steps come from LargeChange, the line buttons from SmallChange.",
			common.Demo(
				[]xent.Child{
					xent.Scrollbar().
						W(300).
						Dir(xent.StackDirectionRow).
						Max(500).
						Value(s.h).
						Viewport(100).
						Smallchange(5).
						Largechange(100).
						OnChange(func(x float64) xent.Msg { return hMsg(x) }),
				},
				fmt.Sprintf("%.0f", s.h),
			),
		),
		common.Example(
			"A disabled ScrollBar.",
			common.Plain(xent.Scrollbar().H(200).Max(1000).Value(300).Viewport(200).Enabled(false)),
		),
	)
}
