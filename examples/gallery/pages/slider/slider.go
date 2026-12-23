package slider

import (
	"fmt"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

type basicMsg float64
type stepMsg float64
type tickMsg float64
type vertMsg float64
type rangeMsg struct {
	lo float64
	hi float64
}

type reversedMsg float64
type dragMsg bool

type State struct {
	basic    float64
	step     float64
	tick     float64
	vert     float64
	lo       float64
	hi       float64
	reversed float64
	drags    int
	dragging bool
}

func New() *State {
	return &State{basic: 50, step: 800, tick: 40, vert: 40, lo: 30, hi: 70, reversed: 30}
}

func (s *State) Update(msg xent.Msg) xent.Cmd {
	switch m := msg.(type) {
	case basicMsg:
		s.basic = float64(m)
	case stepMsg:
		s.step = float64(m)
	case tickMsg:
		s.tick = float64(m)
	case vertMsg:
		s.vert = float64(m)
	case rangeMsg:
		s.lo = m.lo
		s.hi = m.hi
	case reversedMsg:
		s.reversed = float64(m)
	case dragMsg:
		s.dragging = bool(m)
		if !s.dragging {
			s.drags++
		}
	}
	return nil
}

func (s *State) View() xent.Element {
	rangeOut := fmt.Sprintf("%.0f - %.0f | drags: %d", s.lo, s.hi, s.drags)
	if s.dragging {
		rangeOut += " (dragging)"
	}
	return xent.Column{Gap: 20, AlignItems: xent.AlignStretch, Children: xent.Elements{
		common.Header(
			"Slider",
			"Use a Slider when users should be able to set a value along a continuous or stepped range.",
		),
		common.Example(
			"A simple Slider.",
			common.Demo(
				xent.Elements{
					xent.Slider{Width: 300, Value: s.basic, OnChange: func(v float64) xent.Msg { return basicMsg(v) }},
				},
				fmt.Sprintf("%.0f", s.basic),
			),
		),
		common.Example(
			"A Slider with range and steps specified.",
			common.Demo(
				xent.Elements{
					xent.Slider{
						Width: 300, Min: 500, Max: 1000, Value: s.step, Step: 10, SmallChange: 10,
						LargeChange: 100,
						OnChange:    func(v float64) xent.Msg { return stepMsg(v) },
					},
				},
				fmt.Sprintf("%.0f", s.step),
			),
		),
		common.Example(
			"A Slider with tick marks.",
			common.Demo(
				xent.Elements{
					xent.Slider{
						Width: 300, Value: s.tick, TickFrequency: 20, TickPlacement: xent.TickPlacementOutside,
						SnapsTo:  xent.SliderSnapTicks,
						OnChange: func(v float64) xent.Msg { return tickMsg(v) },
					},
				},
				fmt.Sprintf("%.0f", s.tick),
			),
		),
		common.Example(
			"A vertical Slider: arrow keys move it, the minimum sits at the bottom.",
			common.Demo(
				xent.Elements{
					xent.Slider{
						Height: 180, Value: s.vert, Orientation: xent.OrientationVertical, TickFrequency: 20,
						TickPlacement: xent.TickPlacementOutside,
						OnChange:      func(v float64) xent.Msg { return vertMsg(v) },
					},
				},
				fmt.Sprintf("%.0f", s.vert),
			),
		),
		common.Example(
			"A range Slider: two thumbs that cannot cross, each reachable with Tab.",
			common.Demo(
				xent.Elements{
					xent.Slider{
						Width: 300, Range: true, RangeStart: s.lo, RangeEnd: s.hi, TickFrequency: 10,
						TickPlacement:    xent.TickPlacementOutside,
						OnChangeRange:    func(lo, hi float64) xent.Msg { return rangeMsg{lo, hi} },
						OnThumbDragStart: func(int) xent.Msg { return dragMsg(true) },
						OnThumbDragEnd:   func(int) xent.Msg { return dragMsg(false) },
					},
				},
				rangeOut,
			),
		),
		common.Example(
			"A reversed Slider with a Header and no thumb tooltip.",
			common.Demo(
				xent.Elements{
					xent.Slider{
						Width: 300, Value: s.reversed, Reversed: true, NoThumbToolTip: true, Header: "Volume",
						OnChange: func(v float64) xent.Msg { return reversedMsg(v) },
					},
				},
				fmt.Sprintf("%.0f", s.reversed),
			),
		),
	}}
}
