package toggle_split

import (
	"fmt"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

type align int

const (
	alignPrimary align = iota
	alignLeft
	alignCenter
	alignRight
)

type toggleMsg bool
type clickMsg struct{}
type menuMsg align

type State struct {
	checked bool
	last    align
}

func New() *State { return &State{} }

func (s *State) Update(msg xent.Msg) {
	switch m := msg.(type) {
	case toggleMsg:
		s.checked = bool(m)
	case clickMsg:
		s.last = alignPrimary
	case menuMsg:
		s.last = align(m)
	}
}

func (s *State) View() xent.Child {
	last := "(primary click)"
	switch s.last {
	case alignLeft:
		last = "Align left"
	case alignCenter:
		last = "Align center"
	case alignRight:
		last = "Align right"
	}
	state := "Off"
	if s.checked {
		state = "On"
	}
	return xent.Column().Gap(20).Items(xent.FlexAlignStretch).Children(
		common.Header(
			"ToggleSplitButton",
			"The left zone toggles checked state; the chevron opens a menu of secondary actions.",
		),
		common.Example(
			"Toggle + menu split button.",
			common.Demo(
				[]xent.Child{
					xent.Togglesplit("Bold").
						Icon("Bold").
						Checked(s.checked).
						OnChange(func(v bool) xent.Msg { return toggleMsg(v) }).
						OnInvoke(clickMsg{}).
						Menu(
							xent.Menuitem("Align left").OnInvoke(menuMsg(alignLeft)),
							xent.Menuitem("Align center").OnInvoke(menuMsg(alignCenter)),
							xent.Menuitem("Align right").OnInvoke(menuMsg(alignRight)),
						),
				},
				fmt.Sprintf("%s — %s", state, last),
			),
		),
	)
}
