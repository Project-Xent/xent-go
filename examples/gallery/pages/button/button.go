package button

import (
	"fmt"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

type clickMsg struct{}
type disableMsg bool

type State struct {
	clicks   int
	disabled bool
}

func New() *State { return &State{} }

func (s *State) Update(msg xent.Msg) {
	switch m := msg.(type) {
	case clickMsg:
		s.clicks++
	case disableMsg:
		s.disabled = bool(m)
	}
}

func (s *State) View() xent.Child {
	plural := "s"
	if s.clicks == 1 {
		plural = ""
	}
	return xent.Column().Gap(20).Items(xent.FlexAlignStretch).Children(
		common.Header(
			"Button",
			"The Button control provides a Click event to respond to user input. It posts a message; nothing calls back into your code.",
		),
		common.Example(
			"A simple Button with text content.",
			common.Demo(
				[]xent.Child{
					xent.Button("Standard button").OnInvoke(clickMsg{}).Enabled(!s.disabled),
					xent.Checkbox("Disable button").Checked(s.disabled).OnChange(func(v bool) xent.Msg { return disableMsg(v) }),
				},
				fmt.Sprintf("Clicked %d time%s", s.clicks, plural),
			),
		),
		common.Example(
			"Built-in styles applied to Button.",
			common.Card(
				xent.Row().Gap(8).Items(xent.FlexAlignCenter).Wrap(xent.FlexWrapWrap).Children(
					xent.Button("Accent style button").Style(xent.ButtonStyleAccent),
					xent.Button("Standard style button"),
					xent.Button("Subtle style button").Style(xent.ButtonStyleSubtle),
					xent.Button("Text style button").Style(xent.ButtonStyleText),
				),
			),
		),
		common.Example(
			"A Button with graphical content.",
			common.Card(
				xent.Row().Gap(8).Items(xent.FlexAlignCenter).Wrap(xent.FlexWrapWrap).Children(
					xent.Button("Save").Icon("Save"),
					xent.Button("Share").Icon("Share"),
					xent.Iconbutton().Icon("Mail").A11y(xent.NewA11y().Name("Mail")),
				),
			),
		),
	)
}
