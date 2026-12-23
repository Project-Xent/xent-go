package materials

import (
	"context"
	"fmt"
	"log"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

var names = [4]string{"None", "Mica", "Mica Alt", "Acrylic"}
var dwm = [4]string{"DWMSBT_NONE", "DWMSBT_MAINWINDOW", "DWMSBT_TABBEDWINDOW", "DWMSBT_TRANSIENTWINDOW"}
var what = [4]string{
	"No material: the window paints solid_background and is fully opaque.",
	"Mica: the desktop wallpaper is blurred behind the window.",
	"Mica Alt (Tabbed): Mica with a stronger tint, for tabbed shells.",
	"Acrylic: a live blur of whatever sits behind the window.",
}

type pickMsg int

type State struct {
	Current int
}

func New() *State {
	return &State{Current: common.BackdropDefault}
}

func (s *State) Update(msg xent.Msg) xent.Cmd {
	p, ok := msg.(pickMsg)
	if !ok {
		return nil
	}
	s.Current = int(p)
	return xent.Batch(
		xent.SetBackdrop(common.BackdropFromIndex(s.Current)),
		xent.Do(func(context.Context) xent.Msg {
			if err := common.BackdropSave(int(p)); err != nil {
				log.Print(err)
			}
			return nil
		}),
	)
}

func choice(s *State, i int) xent.Element {
	style := xent.ButtonStyleStandard
	if s.Current == i {
		style = xent.ButtonStyleAccent
	}
	return xent.Button{Text: names[i], Style: style, OnClick: pickMsg(i)}
}

func patch(card bool, caption, note string) xent.Element {
	t := xent.Text{Text: caption, FontSize: 14, FontWeight: xent.FontWeightSemiBold}
	n := xent.Text{Text: note, FontSize: 12}
	if card {
		return xent.Card{Grow: 1, Gap: new(6.0), Padding: new(xent.XY(16, 14)), Children: xent.Elements{
			t,
			n,
		}}
	}
	return xent.Column{Grow: 1, Gap: 6, Padding: xent.XY(16, 14), Children: xent.Elements{
		t,
		n,
	}}
}

func (s *State) View() xent.Element {
	cur := max(0, min(s.Current, 3))
	return xent.Column{Gap: 20, AlignItems: xent.AlignStretch, Children: xent.Elements{
		common.Header(
			"Materials",
			"System backdrops (Mica, Mica Alt, Acrylic) applied to the real window. These are DWM materials: FluXent asks for one, then keeps the client area transparent wherever nothing is painted.",
		),
		common.Example(
			"Backdrop",
			xent.Row{Gap: 8, AlignItems: xent.AlignCenter, Wrap: true, Children: xent.Elements{
				choice(s, 0),
				choice(s, 1),
				choice(s, 2),
				choice(s, 3),
			}},
		),
		xent.Column{Gap: 4, Children: xent.Elements{
			xent.Text{
				Text: fmt.Sprintf("Active: %s  (%s)", names[cur], dwm[cur]), FontSize: 13,
				FontWeight: xent.FontWeightSemiBold,
			},
			xent.Text{Text: what[cur], FontSize: 12},
		}},
		common.Example(
			"See-through vs painted",
			xent.Row{Gap: 12, AlignItems: xent.AlignStretch, Fill: true, Children: xent.Elements{
				patch(false, "Bare page", "Nothing paints here - the backdrop is the background."),
				patch(true, "Card", "Cards paint card_bg_default, which hides the material."),
			}},
		),
		xent.Text{
			Text:     "The backdrop belongs to the window, not to elements inside it: anything that paints an opaque background covers it. Requires Windows 11 22H2 (build 22621) or newer; below that FluXent clamps the backdrop to None. Your choice is written to fluxent-gallery.ini under LOCALAPPDATA and restored on the next run.",
			FontSize: 12,
		},
	}}
}
