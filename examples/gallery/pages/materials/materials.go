package materials

import (
	"fmt"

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

func (s *State) Update(msg xent.Msg) {
	if p, ok := msg.(pickMsg); ok {
		i := int(p)
		if i >= 0 && i < len(names) {
			s.Current = i
			common.BackdropApply(i)
		}
	}
}

func choice(s *State, i int) xent.Child {
	style := xent.ButtonStyleStandard
	if s.Current == i {
		style = xent.ButtonStyleAccent
	}
	return xent.Button(names[i]).Style(style).OnInvoke(pickMsg(i))
}

func patch(card bool, caption, note string) xent.Child {
	t := xent.Text(caption).Fontsize(14).Fontweight(xent.FontWeightSemiBold)
	n := xent.Text(note).Fontsize(12)
	if card {
		return xent.Card().Grow(1).Gap(6).Padding(16, 14, 16, 14).Children(t, n)
	}
	return xent.Column().Grow(1).Gap(6).Padding(16, 14, 16, 14).Children(t, n)
}

func (s *State) View() xent.Child {
	cur := max(0, min(s.Current, 3))
	return xent.Column().Gap(20).Items(xent.FlexAlignStretch).Children(
		common.Header(
			"Materials",
			"System backdrops (Mica, Mica Alt, Acrylic) applied to the real window. These are DWM materials: Fluxent asks for one, then keeps the client area transparent wherever nothing is painted.",
		),
		common.Example(
			"Backdrop",
			xent.Row().Gap(8).Items(xent.FlexAlignCenter).Wrap(xent.FlexWrapWrap).Children(
				choice(s, 0),
				choice(s, 1),
				choice(s, 2),
				choice(s, 3),
			),
		),
		xent.Column().Gap(4).Children(
			xent.Text(fmt.Sprintf("Active: %s  (%s)", names[cur], dwm[cur])).Fontsize(13).Fontweight(xent.FontWeightSemiBold),
			xent.Text(what[cur]).Fontsize(12),
		),
		common.Example(
			"See-through vs painted",
			xent.Row().Gap(12).Items(xent.FlexAlignStretch).Fill(true).Children(
				patch(false, "Bare page", "Nothing paints here - the backdrop is the background."),
				patch(true, "Card", "Cards paint card_bg_default, which hides the material."),
			),
		),
		xent.Text("The backdrop belongs to the window, not to elements inside it: anything that paints an opaque background covers it. Requires Windows 11 22H2 (build 22621) or newer; below that Fluxent clamps the backdrop to None. Your choice is written to fluxent-gallery.ini under LOCALAPPDATA and restored on the next run.").Fontsize(12),
	)
}
