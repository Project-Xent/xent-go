package teaching_tip

import (
	"fmt"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

type toggleMsg struct{}
type actionMsg struct{}
type closeMsg int

type State struct {
	open    bool
	actions int
	reason  int
}

func New() *State { return &State{reason: -1} }

func (s *State) Update(msg xent.Msg) {
	switch m := msg.(type) {
	case toggleMsg:
		s.open = !s.open
	case actionMsg:
		s.actions++
	case closeMsg:
		s.open = false
		s.reason = int(m)
	}
}

func (s *State) View() xent.Child {
	btnText := "Show tip"
	outText := "Tip is closed."
	if s.open {
		btnText = "Hide tip"
		outText = "Tip is open."
	}
	return xent.Column().Gap(20).Items(xent.FlexAlignStretch).Children(
		common.Header(
			"TeachingTip",
			"A lightweight teaching surface with subtitle, action, and close affordances.",
		),
		common.Example(
			"Untargeted tip toggled from the model.",
			common.Demo(
				[]xent.Child{xent.Button(btnText).OnInvoke(toggleMsg{})},
				outText,
			),
		),
		xent.Teachtip("Welcome to FluXent").
			Open(s.open).
			Subtitle("Explore the WinUI 3 control gallery.").
			Icon("Lightbulb").
			Action("Got it").
			Actionaccent(true).
			Untargeted(true).
			OnInvoke(actionMsg{}).
			OnClose(func(r int) xent.Msg { return closeMsg(r) }),
		common.Example(
			"Tip events.",
			common.Card(
				xent.Text(fmt.Sprintf("Action clicks: %d. Last close reason: %d.", s.actions, s.reason)).Fontsize(13),
			),
		),
	)
}
