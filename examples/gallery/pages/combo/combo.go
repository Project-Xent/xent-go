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
type editMsg int
type submitMsg string

type State struct {
	color     int
	font      int
	edit      int
	submitted string
}

func New() *State { return &State{color: -1, font: -1, edit: -1} }

func (s *State) Update(msg xent.Msg) {
	switch m := msg.(type) {
	case colorMsg:
		s.color = int(m)
	case fontMsg:
		s.font = int(m)
	case editMsg:
		s.edit = int(m)
	case submitMsg:
		s.submitted = string(m)
	}
}

func picked(items []string, i int) string {
	if i >= 0 && i < len(items) {
		return fmt.Sprintf("Selected: %s", items[i])
	}
	return "Nothing selected yet"
}

func (s *State) View() xent.Child {
	editOut := "Nothing submitted yet"
	if s.edit >= 0 {
		editOut = picked(colors, s.edit)
	} else if s.submitted != "" {
		editOut = fmt.Sprintf("Submitted: %s", s.submitted)
	}
	return xent.Column().Gap(20).Items(xent.FlexAlignStretch).Children(
		common.Header("ComboBox", "Use a ComboBox to let the user pick one item from a drop-down list."),
		common.Example(
			"A ComboBox with items defined inline.",
			common.Demo(
				[]xent.Child{
					xent.Combo("Pick a color").Items(colors).Sel(s.color).OnSelect(func(v int) xent.Msg { return colorMsg(v) }),
				},
				picked(colors, s.color),
			),
		),
		common.Example(
			"A ComboBox with a long scrolling list.",
			common.Demo(
				[]xent.Child{
					xent.Combo("Pick a font").Items(fonts).Sel(s.font).OnSelect(func(v int) xent.Msg { return fontMsg(v) }),
				},
				picked(fonts, s.font),
			),
		),
		common.Example(
			"An editable ComboBox: type to highlight a match, press Enter to submit any text.",
			common.Demo(
				[]xent.Child{
					xent.Combo("Type or pick a color").
						Items(colors).
						Sel(s.edit).
						Editable(true).
						OnSelect(func(v int) xent.Msg { return editMsg(v) }).
						OnSubmit(func(v string) xent.Msg { return submitMsg(v) }),
				},
				editOut,
			),
		),
	)
}
