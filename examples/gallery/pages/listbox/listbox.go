package listbox

import (
	"fmt"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

var fonts = [...]string{
	"Arial", "Calibri", "Cambria", "Consolas", "Courier New",
	"Georgia", "Segoe UI", "Tahoma", "Times New Roman", "Verdana",
}

type selectMsg int

type State struct {
	sel int
}

func New() *State { return &State{sel: -1} }

func (s *State) Update(msg xent.Msg) {
	switch m := msg.(type) {
	case selectMsg:
		s.sel = int(m)
	}
}

func listboxRow(i int) xent.Child {
	return xent.Text(fonts[i])
}

func (s *State) View() xent.Child {
	status := "Pick a font."
	if s.sel >= 0 && s.sel < len(fonts) {
		status = fmt.Sprintf("Font: %s", fonts[s.sel])
	}
	return xent.Column().Gap(20).Items(xent.FlexAlignStretch).Children(
		common.Header("ListBox", "The bordered list surface with accent-filled selection."),
		common.Example(
			"Selection fills the row with the accent at WinUI's 0.6/0.8/0.9 opacities.",
			xent.Row().Gap(16).Wrap(xent.FlexWrapWrap).Children(
				xent.Listbox().W(260).H(320).Itemh(40).Sel(s.sel).OnSelect(func(i int) xent.Msg { return selectMsg(i) }).Items(len(fonts), listboxRow),
				xent.Text(status).Fontsize(13),
			),
		),
	)
}
