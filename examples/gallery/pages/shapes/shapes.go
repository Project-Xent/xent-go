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

func (s *State) Update(msg xent.Msg) {
	if m, ok := msg.(stretchMsg); ok {
		s.stretch = int(m)
	}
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

func tile(label string, shape xent.Child) xent.Child {
	return xent.Column().Gap(6).Items(xent.FlexAlignCenter).Children(
		common.Card(shape),
		xent.Text(label).Fontsize(12),
	)
}

var canvasData = func() []byte {
	dl := xent.NewDl()
	bg := xent.LinearGrad{X0: 12, Y0: 12, X1: 348, Y1: 148, S1: 1, C0: 0x0f172aff, C1: 0x1e3a8aff}
	wave := xent.LinearGrad{X0: 28, Y0: 32, X1: 326, Y1: 120, S1: 1, C0: 0x38bdf8ff, C1: 0xa855f7ff}
	dl.FillRRect(0, 0, 360, 160, 12, 12, 0x0f172aff)
	dl.FillRectGrad(12, 12, 336, 136, bg)
	p := dl.PathBegin()
	dl.PathMove(28, 120).PathCubic(76, 22, 136, 22, 184, 92).PathArc(48, 48, 0, false, true, 284, 92).PathLine(326, 44)
	dl.StrokePathGrad(p, xent.StrokeStyle{
		Width: 3.5, StartCap: xent.LineCapRound, EndCap: xent.LineCapRound,
	}, wave)
	q := dl.PathBegin()
	dl.PathMove(220, 126).PathQuad(276, 102, 332, 126)
	dl.StrokePath(q, xent.StrokeStyle{
		Width: 2.0, DashCap: xent.LineCapRound, Dashes: []float32{8, 5},
	}, 0xfbbf24ff)
	return dl.Finish()
}()

func (s *State) View() xent.Child {
	st, label := stretchInfo(s.stretch)
	fillGrad := xent.LinearGrad{X0: 0, Y0: 0, X1: 120, Y1: 84, S1: 1, C0: 0x0ea5e9ff, C1: 0x6366f1ff}
	strokeGrad := xent.LinearGrad{X0: 0, Y0: 0, X1: 120, Y1: 84, S1: 1, C0: 0xf97316ff, C1: 0xec4899ff}
	wave := []xent.Point{{X: 8, Y: 60}, {X: 32, Y: 16}, {X: 60, Y: 62}, {X: 88, Y: 18}, {X: 112, Y: 48}}
	star := []xent.Point{{X: 50, Y: 4}, {X: 80, Y: 82}, {X: 6, Y: 32}, {X: 94, Y: 32}, {X: 20, Y: 82}}
	btns := make([]xent.Child, 4)
	for i := 0; i < 4; i++ {
		_, name := stretchInfo(i)
		bs := xent.ButtonStyleStandard
		if i == s.stretch {
			bs = xent.ButtonStyleAccent
		}
		idx := i
		btns[i] = xent.Button(name).Style(bs).OnInvoke(stretchMsg(idx))
	}
	return xent.Column().Gap(20).Items(xent.FlexAlignStretch).Children(
		common.Header(
			"Shapes & Canvas",
			"WinUI vector shapes (Rectangle, Ellipse, Line, Polyline, Polygon, Path) sharing XentDl geometry & gradients, plus an open Canvas recording surface.",
		),
		common.Example(
			"Standard vector shapes with shared Stretch mode.",
			xent.Column().Gap(12).Items(xent.FlexAlignStretch).Children(
				xent.Row().Gap(8).Wrap(xent.FlexWrapWrap).Children(btns...),
				xent.Row().Gap(16).Wrap(xent.FlexWrapWrap).Children(
					tile("Rectangle", xent.Rectangle().W(120).H(84).Rx(14).Ry(14).Fillgrad(fillGrad).Stroke(0xffffffff).Strokewidth(2)),
					tile("Ellipse", xent.Ellipse().W(120).H(84).Fill(0x10b981cc).Strokegrad(strokeGrad).Strokewidth(3).Stretch(st)),
					tile("Line (dashed)", xent.Line().W(120).H(84).X1(8).Y1(64).X2(110).Y2(16).Stroke(0xf59e0bff).Strokewidth(3.5).Startcap(xent.LineCapRound).Endcap(xent.LineCapRound).Dashcap(xent.LineCapRound).Dasharray([]float32{6, 4}).Stretch(st)),
					tile("Polyline", xent.Polyline().W(120).H(84).Points(wave).Stroke(0x38bdf8ff).Strokewidth(3).Linejoin(xent.LineJoinRound).Stretch(st)),
					tile("Polygon (EvenOdd)", xent.Polygon().W(120).H(84).Points(star).Fill(0xa855f7b0).Stroke(0xe879f9ff).Strokewidth(2).Fillrule(xent.FillRuleEvenodd).Stretch(st)),
					tile("Path (SVG)", xent.Path("F1 M 12 48 C 28 8, 60 8, 60 40 C 60 72, 92 72, 108 32").W(120).H(84).Fillgrad(fillGrad).Stroke(0xf43f5eff).Strokewidth(2.5).Stretch(st)),
				),
				xent.Text(fmt.Sprintf("Active Stretch: %s", label)).Fontsize(13),
			),
		),
		common.Example(
			"Canvas surface recording custom XentDl commands.",
			xent.Canvas().W(360).H(160).Dl(canvasData),
		),
	)
}
