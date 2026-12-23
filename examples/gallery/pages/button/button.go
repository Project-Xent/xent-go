package button

import (
	"fmt"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

type clickMsg struct{}
type pressMsg struct{}
type hoverMsg struct{}
type disableMsg bool

type State struct {
	clicks   int
	presses  int
	hovers   int
	disabled bool
}

func New() *State { return &State{} }

func (s *State) Update(msg xent.Msg) xent.Cmd {
	switch m := msg.(type) {
	case clickMsg:
		s.clicks++
	case pressMsg:
		s.presses++
	case hoverMsg:
		s.hovers++
	case disableMsg:
		s.disabled = bool(m)
	}
	return nil
}

func (s *State) View() xent.Element {
	plural := "s"
	if s.clicks == 1 {
		plural = ""
	}
	return xent.Column{Gap: 20, AlignItems: xent.AlignStretch, Children: xent.Elements{
		common.Header(
			"Button",
			"The Button control provides a Click event to respond to user input. It posts a message; nothing calls back into your code.",
		),
		common.Example(
			"A simple Button with text content.",
			common.Demo(
				xent.Elements{
					xent.Button{Text: "Standard button", OnClick: clickMsg{}, Disabled: s.disabled},
					xent.CheckBox{
						Text: "Disable button", Checked: s.disabled,
						OnChange: func(v bool) xent.Msg { return disableMsg(v) },
					},
				},
				fmt.Sprintf("Clicked %d time%s", s.clicks, plural),
			),
		),
		common.Example(
			"Built-in styles applied to Button.",
			common.Card(
				xent.Row{Gap: 8, AlignItems: xent.AlignCenter, Wrap: true, Children: xent.Elements{
					xent.Button{Text: "Accent style button", Style: xent.ButtonStyleAccent},
					xent.Button{Text: "Standard style button"},
					xent.Button{Text: "Subtle style button", Style: xent.ButtonStyleSubtle},
					xent.Button{Text: "Text style button", Style: xent.ButtonStyleText},
				}},
			),
		),
		common.Example(
			"A Button with graphical content.",
			common.Card(
				xent.Row{Gap: 8, AlignItems: xent.AlignCenter, Wrap: true, Children: xent.Elements{
					xent.Button{Text: "Save", Icon: "Save"},
					xent.Button{Text: "Share", Icon: "Share"},
					xent.Button{Icon: "Mail", A11y: &xent.A11y{Name: "Mail"}},
				}},
			),
		),
		common.Example(
			"ClickMode Press / Hover.",
			common.Demo(
				xent.Elements{
					xent.Button{Text: "Press mode", ClickMode: xent.ClickModePress, OnClick: pressMsg{}},
					xent.Button{Text: "Hover mode", ClickMode: xent.ClickModeHover, OnClick: hoverMsg{}},
				},
				fmt.Sprintf("Press: %d | Hover: %d", s.presses, s.hovers),
			),
		),
	}}
}
