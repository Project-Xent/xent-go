package slider

import (
	"fmt"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

type basicMsg float32
type stepMsg float32
type tickMsg float32
type vertMsg float32
type rangeMsg struct {
	lo float32
	hi float32
}

type State struct {
	basic float32
	step  float32
	tick  float32
	vert  float32
	lo    float32
	hi    float32
}

func New() *State {
	return &State{basic: 50, step: 800, tick: 40, vert: 40, lo: 30, hi: 70}
}

func (s *State) Update(msg xent.Msg) {
	switch m := msg.(type) {
	case basicMsg:
		s.basic = float32(m)
	case stepMsg:
		s.step = float32(m)
	case tickMsg:
		s.tick = float32(m)
	case vertMsg:
		s.vert = float32(m)
	case rangeMsg:
		s.lo = m.lo
		s.hi = m.hi
	}
}

func (s *State) View() xent.Child {
	return xent.Column().Gap(20).Items(xent.FlexAlignStretch).Children(
		common.Header(
			"Slider",
			"Use a Slider when users should be able to set a value along a continuous or stepped range.",
		),
		common.Example(
			"A simple Slider.",
			common.Demo(
				[]xent.Child{
					xent.Slider().W(300).Value(s.basic).OnChange(func(v float32) xent.Msg { return basicMsg(v) }),
				},
				fmt.Sprintf("%.0f", s.basic),
			),
		),
		common.Example(
			"A Slider with range and steps specified.",
			common.Demo(
				[]xent.Child{
					xent.Slider().W(300).Min(500).Max(1000).Value(s.step).Step(10).Smallchange(10).Largechange(100).OnChange(func(v float32) xent.Msg { return stepMsg(v) }),
				},
				fmt.Sprintf("%.0f", s.step),
			),
		),
		common.Example(
			"A Slider with tick marks.",
			common.Demo(
				[]xent.Child{
					xent.Slider().W(300).Value(s.tick).Tick(20).Tickplace(xent.TickPlacementOutside).Snapsto(xent.SliderSnapTicks).OnChange(func(v float32) xent.Msg { return tickMsg(v) }),
				},
				fmt.Sprintf("%.0f", s.tick),
			),
		),
		common.Example(
			"A vertical Slider: arrow keys move it, the minimum sits at the bottom.",
			common.Demo(
				[]xent.Child{
					xent.Slider().H(180).Value(s.vert).Dir(xent.StackDirectionColumn).Tick(20).Tickplace(xent.TickPlacementOutside).OnChange(func(v float32) xent.Msg { return vertMsg(v) }),
				},
				fmt.Sprintf("%.0f", s.vert),
			),
		),
		common.Example(
			"A range Slider: two thumbs that cannot cross, each reachable with Tab.",
			common.Demo(
				[]xent.Child{
					xent.Slider().W(300).Range(true).Rangestart(s.lo).Rangeend(s.hi).Tick(10).Tickplace(xent.TickPlacementOutside).OnRange(func(lo, hi float32) xent.Msg { return rangeMsg{lo, hi} }),
				},
				fmt.Sprintf("%.0f - %.0f", s.lo, s.hi),
			),
		),
	)
}
