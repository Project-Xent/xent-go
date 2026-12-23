package combo

import (
	"fmt"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

var (
	colors = []string{"Blue", "Green", "Red", "Yellow"}
	fonts  = []string{
		"Arial", "Bahnschrift", "Cambria", "Candara", "Comic Sans MS", "Consolas", "Constantia", "Corbel",
		"Courier New", "Ebrima", "Gabriola", "Gadugi", "Georgia", "Impact", "Lucida Console", "MS Gothic",
		"MV Boli", "Marlett", "Segoe Print", "Segoe Script", "Segoe UI", "SimSun", "Sylfaen", "Symbol",
		"Tahoma", "Times New Roman", "Trebuchet MS", "Verdana",
	}
)

type colorMsg int
type fontMsg int
type dropFontMsg int
type editMsg int
type submitMsg string

type openMsg bool
type toggleOpenMsg struct{}

type State struct {
	color     int
	font      int
	dropFont  int
	edit      int
	submitted string
	open      bool
}

func New() *State { return &State{color: -1, font: -1, dropFont: -1, edit: -1} }

func (s *State) Update(msg xent.Msg) xent.Cmd {
	switch m := msg.(type) {
	case colorMsg:
		s.color = int(m)
	case fontMsg:
		s.font = int(m)
	case dropFontMsg:
		s.dropFont = int(m)
	case editMsg:
		s.edit = int(m)
	case submitMsg:
		s.submitted = string(m)
	case openMsg:
		s.open = bool(m)
	case toggleOpenMsg:
		s.open = !s.open
	}
	return nil
}

func picked(items []string, i int) string {
	if i >= 0 && i < len(items) {
		return fmt.Sprintf("Selected: %s", items[i])
	}
	return "Nothing selected yet"
}

func (s *State) View() xent.Element {
	editOut := "Nothing submitted yet"
	if s.edit >= 0 {
		editOut = picked(colors, s.edit)
	} else if s.submitted != "" {
		editOut = fmt.Sprintf("Submitted: %s", s.submitted)
	}
	dropFont := "none"
	if s.dropFont >= 0 {
		dropFont = fonts[s.dropFont]
	}
	return xent.Column{Gap: 20, AlignItems: xent.AlignStretch, Children: xent.Elements{
		common.Header("ComboBox", "Use a ComboBox to let the user pick one item from a drop-down list."),
		common.Example(
			"A ComboBox with items defined inline.",
			common.Demo(
				xent.Elements{
					xent.ComboBox{
						Placeholder: "Pick a color", Items: colors, SelectedIndex: s.color, NoTextSearch: true,
						OnSelect: func(v int) xent.Msg { return colorMsg(v) },
					},
				},
				picked(colors, s.color),
			),
		),
		common.Example(
			"A ComboBox with a long scrolling list.",
			common.Demo(
				xent.Elements{
					xent.ComboBox{
						Placeholder: "Pick a font", Items: fonts, SelectedIndex: s.font,
						OnSelect: func(v int) xent.Msg { return fontMsg(v) },
					},
				},
				picked(fonts, s.font),
			),
		),
		common.Example(
			"An editable ComboBox: type to highlight a match, press Enter to submit any text.",
			common.Demo(
				xent.Elements{
					xent.ComboBox{
						Placeholder: "Type or pick a color", Items: colors, SelectedIndex: s.edit, Editable: true,
						OnSelect: func(v int) xent.Msg { return editMsg(v) },
						OnSubmit: func(v string) xent.Msg { return submitMsg(v) },
					},
				},
				editOut,
			),
		),
		common.Example(
			"A ComboBox with a controlled drop-down and a short max height.",
			common.Demo(
				xent.Elements{
					xent.ComboBox{
						Placeholder: "Controlled drop-down", Items: fonts, SelectedIndex: s.dropFont,
						MaxDropDownHeight: 200, Open: s.open,
						OnSelect: func(v int) xent.Msg { return dropFontMsg(v) },
						OnOpen:   func(v bool) xent.Msg { return openMsg(v) },
					},
					xent.Button{Text: "Toggle drop-down", OnClick: toggleOpenMsg{}},
				},
				fmt.Sprintf("Selected: %s | Open: %t", dropFont, s.open),
			),
		),
	}}
}
