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

func (s *State) Update(msg xent.Msg) xent.Cmd {
	switch m := msg.(type) {
	case selectMsg:
		s.sel = int(m)
	}
	return nil
}

func listboxRow(i int) xent.Element {
	return xent.Text{Text: fonts[i]}
}

func (s *State) View() xent.Element {
	status := "Pick a font."
	if s.sel >= 0 && s.sel < len(fonts) {
		status = fmt.Sprintf("Font: %s", fonts[s.sel])
	}
	return xent.Column{Gap: 20, AlignItems: xent.AlignStretch, Children: xent.Elements{
		common.Header("ListBox", "The bordered list surface with accent-filled selection."),
		common.Example(
			"Selection fills the row with the accent at WinUI's 0.6/0.8/0.9 opacities.",
			xent.Row{Gap: 16, Wrap: true, Children: xent.Elements{
				xent.ListBox{
					Width: 260, Height: 320, ItemHeight: 40, SelectedIndex: s.sel,
					OnSelect: func(i int) xent.Msg { return selectMsg(i) },
					Count:    len(fonts), Item: listboxRow,
				},
				xent.Text{Text: status, FontSize: 13},
			}},
		),
	}}
}
