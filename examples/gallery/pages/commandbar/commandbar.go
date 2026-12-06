package commandbar

import (
	"fmt"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

var commands = [10]string{"Add", "Edit", "Share", "Save", "Delete", "Copy", "Cut", "Paste", "Settings", "Print"}

type actionMsg int
type openMsg bool
type favMsg bool
type boldMsg bool

type State struct {
	last int
	open bool
	fav  bool
	bold bool
}

func New() *State { return &State{last: -1} }

func (s *State) Update(msg xent.Msg) {
	switch m := msg.(type) {
	case actionMsg:
		s.last = int(m)
	case openMsg:
		s.open = bool(m)
	case favMsg:
		s.fav = bool(m)
	case boldMsg:
		s.bold = bool(m)
	}
}

func command(i int, secondary bool, accel string) xent.Child {
	btn := xent.Appbarbutton(commands[i]).Icon(commands[i]).Secondary(secondary).OnInvoke(actionMsg(i))
	if accel == "" {
		return btn
	}
	return btn.Accel(accel)
}

func barCard(bar xent.Child, status string) xent.Child {
	return xent.Card().Gap(12).Items(xent.FlexAlignStretch).Children(
		xent.Text(status).Fontsize(14),
		bar,
	)
}

func (s *State) View() xent.Child {
	last := "Click a command."
	if s.last >= 0 && s.last < len(commands) {
		last = fmt.Sprintf("You clicked: %s", commands[s.last])
	}
	labeled := xent.Commandbar().Open(s.open).OnOpen(func(v bool) xent.Msg { return openMsg(v) }).Children(
		command(0, false, ""),
		command(1, false, ""),
		command(2, false, ""),
		xent.Appbarsep(),
		xent.Appbartoggle("Favorite").Icon("Favorite").Checked(s.fav).OnChange(func(v bool) xent.Msg { return favMsg(v) }),
		command(8, true, "Ctrl+I"),
		command(9, true, "Ctrl+P"),
	)
	dynamic := xent.Commandbar().Labels(xent.LabelPositionRight).Dynamic(true).Children(
		command(0, false, ""),
		command(1, false, ""),
		command(2, false, ""),
		command(3, false, ""),
		xent.Appbarsep(),
		command(4, false, ""),
		command(5, false, ""),
		command(6, false, ""),
		command(7, false, ""),
		xent.Appbartoggle("Bold").Icon("Font").Checked(s.bold).Secondary(true).OnChange(func(v bool) xent.Msg { return boldMsg(v) }),
		command(8, true, "Ctrl+I"),
	)
	minimal := xent.Commandbar().Mode(xent.AppBarModeMinimal).Children(
		command(0, false, ""),
		command(1, false, ""),
		command(9, true, "Ctrl+P"),
	)
	return xent.Column().Gap(20).Items(xent.FlexAlignStretch).Children(
		common.Header("CommandBar", "A toolbar for primary commands, with secondary commands in an overflow menu."),
		common.Example(
			"Labels show when the bar is open; secondary commands go to the overflow menu.",
			barCard(labeled, last),
		),
		common.Example(
			"Labels on the right with dynamic overflow. Narrow the window to move commands into the menu.",
			barCard(dynamic, last),
		),
		common.Example("Minimal closed display mode.", barCard(minimal, last)),
	)
}
