package shapes

import (
	"fmt"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

type stretchMsg int

type State struct {
	stretch int
}

func New() *State { return &State{stretch: 2} }

func (s *State) Update(msg xent.Msg) xent.Cmd {
	if m, ok := msg.(stretchMsg); ok {
		s.stretch = int(m)
	}
	return nil
}

func stretchInfo(idx int) (xent.Stretch, string) {
	switch idx {
	case 0:
		return xent.StretchNone, "None"
	case 1:
		return xent.StretchFill, "Fill"
	case 3:
		return xent.StretchUniformToFill, "UniformToFill"
	default:
		return xent.StretchUniform, "Uniform"
	}
}

func tile(label string, shape xent.Element) xent.Element {
	return xent.Column{Gap: 6, AlignItems: xent.AlignCenter, Children: xent.Elements{
		common.Card(shape),
		xent.Text{Text: label, FontSize: 12},
	}}
}

var picture = new(xent.Drawing).
	FillRoundRect(0, 0, 360, 160, 12, 12, xent.Color(0x0f172aff)).
	FillRect(12, 12, 336, 136, xent.LinearGradient{
		X0: 12, Y0: 12, X1: 348, Y1: 148, From: 0x0f172aff, To: 0x1e3a8aff,
	}).
	StrokePath(
		new(xent.Geometry).MoveTo(28, 120).CubicTo(76, 22, 136, 22, 184, 92).ArcTo(48, 48, 0, false, true, 284, 92).LineTo(326, 44),
		xent.Stroke{
			Brush: xent.LinearGradient{X0: 28, Y0: 32, X1: 326, Y1: 120, From: 0x38bdf8ff, To: 0xa855f7ff},
			Width: 3.5, StartCap: xent.LineCapRound, EndCap: xent.LineCapRound,
		},
	).
	StrokePath(
		new(xent.Geometry).MoveTo(220, 126).QuadTo(276, 102, 332, 126),
		xent.Stroke{
			Brush: xent.Color(0xfbbf24ff), Width: 2, DashCap: xent.LineCapRound, Dashes: []float64{8, 5},
		},
	)

func (s *State) View() xent.Element {
	st, label := stretchInfo(s.stretch)
	fillGrad := xent.LinearGradient{X1: 120, Y1: 84, From: 0x0ea5e9ff, To: 0x6366f1ff}
	strokeGrad := xent.LinearGradient{X1: 120, Y1: 84, From: 0xf97316ff, To: 0xec4899ff}
	wave := []xent.Point{{X: 8, Y: 60}, {X: 32, Y: 16}, {X: 60, Y: 62}, {X: 88, Y: 18}, {X: 112, Y: 48}}
	star := []xent.Point{{X: 50, Y: 4}, {X: 80, Y: 82}, {X: 6, Y: 32}, {X: 94, Y: 32}, {X: 20, Y: 82}}
	btns := make(xent.Elements, 4)
	for i := range btns {
		_, name := stretchInfo(i)
		bs := xent.ButtonStyleStandard
		if i == s.stretch {
			bs = xent.ButtonStyleAccent
		}
		btns[i] = xent.Button{Text: name, Style: bs, OnClick: stretchMsg(i)}
	}
	return xent.Column{Gap: 20, AlignItems: xent.AlignStretch, Children: xent.Elements{
		common.Header(
			"Shapes & Canvas",
			"WinUI vector shapes (Rectangle, Ellipse, Line, Polyline, Polygon, Path) sharing geometry & gradients, plus an open Canvas recording surface.",
		),
		common.Example(
			"Standard vector shapes with shared Stretch mode.",
			xent.Column{Gap: 12, AlignItems: xent.AlignStretch, Children: xent.Elements{
				xent.Row{
					Gap: 8, Wrap: true,
					Children: btns,
				},
				xent.Row{Gap: 16, Wrap: true, Children: xent.Elements{
					tile("Rectangle", xent.Rectangle{
						Width: 120, Height: 84, RadiusX: 14, RadiusY: 14, Fill: fillGrad, Stroke: xent.Color(0xffffffff),
						StrokeWidth: 2,
					}),
					tile("Ellipse", xent.Ellipse{Width: 120, Height: 84, Fill: xent.Color(0x10b981cc), Stroke: strokeGrad, StrokeWidth: 3, Stretch: st}),
					tile("Line (dashed)", xent.Line{
						Width: 120, Height: 84, X1: 8, Y1: 64, X2: 110, Y2: 16, Stroke: xent.Color(0xf59e0bff),
						StrokeWidth: 3.5, StrokeStartCap: xent.LineCapRound, StrokeEndCap: xent.LineCapRound,
						StrokeDashCap: xent.LineCapRound, StrokeDashArray: []float64{6, 4}, Stretch: st,
					}),
					tile("Polyline", xent.Polyline{
						Width: 120, Height: 84, Points: wave, Stroke: xent.Color(0x38bdf8ff), StrokeWidth: 3,
						StrokeLineJoin: xent.LineJoinRound, Stretch: st,
					}),
					tile("Polygon (EvenOdd)", xent.Polygon{
						Width: 120, Height: 84, Points: star, Fill: xent.Color(0xa855f7b0), Stroke: xent.Color(0xe879f9ff), StrokeWidth: 2,
						FillRule: xent.FillRuleEvenOdd, Stretch: st,
					}),
					tile("Path (SVG)", xent.Path{
						Data: "F1 M 12 48 C 28 8, 60 8, 60 40 C 60 72, 92 72, 108 32", Width: 120, Height: 84,
						Fill: fillGrad, Stroke: xent.Color(0xf43f5eff), StrokeWidth: 2.5, Stretch: st,
					}),
				}},
				xent.Text{Text: fmt.Sprintf("Active Stretch: %s", label), FontSize: 13},
			}},
		),
		common.Example(
			"Canvas surface recording custom drawing commands.",
			xent.Canvas{Width: 360, Height: 160, Drawing: picture},
		),
	}}
}
