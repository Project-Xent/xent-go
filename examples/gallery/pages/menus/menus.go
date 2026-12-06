package menus

import (
	"fmt"
	"strings"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

var choices = [10]string{
	"(nothing yet)",
	"Send email",
	"Open calendar",
	"Print",
	"File > New",
	"File > Open...",
	"File > Exit",
	"Edit > Undo",
	"Edit > Redo",
	"Help > About",
}

type menuMsg int
type repeatMsg struct{}

type State struct {
	choice  int
	repeats int
}

func New() *State { return &State{} }

func (s *State) Update(msg xent.Msg) {
	switch m := msg.(type) {
	case menuMsg:
		s.choice = int(m)
	case repeatMsg:
		s.repeats++
	}
}

func item(i int, icon string) xent.Child {
	label := choices[i]
	if _, rest, ok := strings.Cut(label, " > "); ok {
		label = rest
	}
	el := xent.Menuitem(label).OnInvoke(menuMsg(i))
	if icon != "" {
		return el.Icon(icon)
	}
	return el
}

func (s *State) View() xent.Child {
	plural := "s"
	if s.repeats == 1 {
		plural = ""
	}
	return xent.Column().Gap(20).Items(xent.FlexAlignStretch).Children(
		common.Header(
			"Menus & links",
			"MenuBar and DropDownButton open flyout menus; RepeatButton fires while held; HyperlinkButton opens a URL.",
		),
		common.Example(
			"A MenuBar with File / Edit / Help menus.",
			xent.Card().Items(xent.FlexAlignStretch).Child(
				xent.Menubar().Children(
					xent.Menufly().Text("File").Children(item(4, ""), item(5, ""), xent.Menusep(), item(6, "")),
					xent.Menufly().Text("Edit").Children(item(7, "Undo"), item(8, "Redo")),
					xent.Menufly().Text("Help").Child(item(9, "")),
				),
			),
		),
		common.Example(
			"A DropDownButton with a menu.",
			common.Demo(
				[]xent.Child{
					xent.Dropdown("Actions").Menu(
						xent.Menuitem(choices[1]).Icon("Mail").OnInvoke(menuMsg(1)),
						xent.Menuitem(choices[2]).Icon("Forward").OnInvoke(menuMsg(2)),
						xent.Menusep(),
						xent.Menuitem(choices[3]).Icon("Print").OnInvoke(menuMsg(3)),
					),
				},
				fmt.Sprintf("Last choice: %s", choices[s.choice]),
			),
		),
		common.Example(
			"A RepeatButton keeps firing while pressed.",
			common.Demo(
				[]xent.Child{xent.Repeat("Click and hold").OnInvoke(repeatMsg{})},
				fmt.Sprintf("Fired %d time%s", s.repeats, plural),
			),
		),
		common.Example(
			"A HyperlinkButton opens the project page.",
			common.Card(xent.Link("FluXent on GitHub").Url("https://github.com/Project-Xent")),
		),
	)
}
