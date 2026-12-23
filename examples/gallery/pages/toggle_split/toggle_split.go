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

func (s *State) Update(msg xent.Msg) xent.Cmd {
	switch m := msg.(type) {
	case toggleMsg:
		s.checked = bool(m)
	case clickMsg:
		s.last = alignPrimary
	case menuMsg:
		s.last = align(m)
	}
	return nil
}

func (s *State) View() xent.Element {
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
	return xent.Column{Gap: 20, AlignItems: xent.AlignStretch, Children: xent.Elements{
		common.Header(
			"ToggleSplitButton",
			"The left zone toggles checked state; the chevron opens a menu of secondary actions.",
		),
		common.Example(
			"Toggle + menu split button.",
			common.Demo(
				xent.Elements{
					xent.ToggleSplitButton{
						Text: "Bold", Icon: "Bold", Checked: s.checked,
						OnChange: func(v bool) xent.Msg { return toggleMsg(v) },
						OnClick:  clickMsg{},
						Menu: xent.Menu{
							xent.MenuItem{Text: "Align left", OnClick: menuMsg(alignLeft)},
							xent.MenuItem{Text: "Align center", OnClick: menuMsg(alignCenter)},
							xent.MenuItem{Text: "Align right", OnClick: menuMsg(alignRight)},
						},
					},
				},
				fmt.Sprintf("%s — %s", state, last),
			),
		),
	}}
}
