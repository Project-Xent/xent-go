package scroll_bar

import (
	"fmt"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

type vMsg float64
type hMsg float64

type scrollDoneMsg struct{}

type State struct {
	v    float64
	h    float64
	done int
}

func New() *State { return &State{v: 200.0, h: 0.0} }

func (s *State) Update(msg xent.Msg) xent.Cmd {
	switch m := msg.(type) {
	case vMsg:
		s.v = float64(m)
	case hMsg:
		s.h = float64(m)
	case scrollDoneMsg:
		s.done++
	}
	return nil
}

func wideContent(label string) xent.Element {
	return xent.Card{Width: 600, Height: 400, Padding: new(xent.All(12)), Children: xent.Elements{
		xent.Text{Text: label},
	}}
}

func (s *State) View() xent.Element {
	return xent.Column{Gap: 20, AlignItems: xent.AlignStretch, Children: xent.Elements{
		common.Header(
			"ScrollBar",
			"A ScrollBar reports where the user asked to scroll to; it moves nothing on its own. ViewportSize is in the same units as the range and decides how much of the track the thumb covers.",
		),
		common.Example(
			"A vertical ScrollBar over a range of 1000 with a viewport of 200.",
			common.Demo(
				xent.Elements{
					xent.ScrollBar{
						Height: 200, Max: 1000, Value: s.v, ViewportSize: 200,
						OnChange: func(x float64) xent.Msg { return vMsg(x) },
					},
				},
				fmt.Sprintf("%.0f", s.v),
			),
		),
		common.Example(
			"A horizontal ScrollBar. Page steps come from LargeChange, the line buttons from SmallChange.",
			common.Demo(
				xent.Elements{
					xent.ScrollBar{
						Width: 300, Orientation: xent.OrientationHorizontal, Max: 500, Value: s.h, ViewportSize: 100,
						SmallChange: 5, LargeChange: 100,
						OnChange: func(x float64) xent.Msg { return hMsg(x) },
					},
				},
				fmt.Sprintf("%.0f", s.h),
			),
		),
		common.Example(
			"A disabled ScrollBar.",
			common.Plain(xent.ScrollBar{Height: 200, Max: 1000, Value: 300, ViewportSize: 200, Disabled: true}),
		),
		common.Example(
			"ScrollViewer: visible horizontal bar, hidden vertical bar with VerticalAnchorRatio=1 (left) vs VerticalScrollMode=Disabled (right).",
			common.Demo(
				xent.Elements{
					xent.Row{Gap: 16, Children: xent.Elements{
						xent.ScrollViewer{
							Width: 260, Height: 160, A11y: &xent.A11y{ID: "scroll-sv-main", Name: "ScrollViewer Anchor"},
							HorizontalScrollBar: xent.ScrollBarVisibilityVisible,
							VerticalScrollBar:   xent.ScrollBarVisibilityHidden,
							VerticalAnchorRatio: 1,
							OnScrollEnd:         func(xent.ScrollPos) xent.Msg { return scrollDoneMsg{} },
							Content:             wideContent("H Visible / V Hidden / VAnchor=1.0"),
						},
						xent.ScrollViewer{
							Width: 260, Height: 160, A11y: &xent.A11y{ID: "scroll-sv-locked", Name: "ScrollViewer VLocked"},
							VerticalScrollMode: xent.ScrollModeDisabled,
							Content:            wideContent("VScrollMode=Disabled"),
						},
					}},
				},
				fmt.Sprintf("Scroll completed: %d", s.done),
			),
		),
	}}
}
