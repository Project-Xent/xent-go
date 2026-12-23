package teaching_tip

import (
	"fmt"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

type toggleMsg struct{}
type actionMsg struct{}
type closeMsg int

type heroMsg struct{}
type unconstrainMsg bool

var (
	heroNames  = [3]string{"Auto", "Top", "Bottom"}
	heroPlaces = [3]xent.HeroPlacement{xent.HeroPlacementAuto, xent.HeroPlacementTop, xent.HeroPlacementBottom}
)

type State struct {
	open          bool
	actions       int
	reason        int
	hero          int
	unconstrained bool
}

func New() *State { return &State{reason: -1} }

func (s *State) Update(msg xent.Msg) xent.Cmd {
	switch m := msg.(type) {
	case toggleMsg:
		s.open = !s.open
	case actionMsg:
		s.actions++
	case closeMsg:
		s.open = false
		s.reason = int(m)
	case heroMsg:
		s.hero = (s.hero + 1) % len(heroNames)
	case unconstrainMsg:
		s.unconstrained = bool(m)
	}
	return nil
}

func (s *State) View() xent.Element {
	btnText := "Show tip"
	outText := "Tip is closed."
	if s.open {
		btnText = "Hide tip"
		outText = "Tip is open."
	}
	return xent.Column{Gap: 20, AlignItems: xent.AlignStretch, Children: xent.Elements{
		common.Header(
			"TeachingTip",
			"A lightweight teaching surface with subtitle, action, and close affordances.",
		),
		common.Example(
			"TeachingTip with HeroContent, custom Content, and ShouldConstrainToRootBounds.",
			common.Demo(
				xent.Elements{xent.Column{Gap: 8, Children: xent.Elements{
					xent.Row{Gap: 8, Children: xent.Elements{
						xent.Button{Text: btnText, OnClick: toggleMsg{}},
						xent.Button{Text: "Hero: " + heroNames[s.hero], OnClick: heroMsg{}},
					}},
					xent.CheckBox{
						Text: "Unconstrained to window bounds", Checked: s.unconstrained,
						OnChange: func(v bool) xent.Msg { return unconstrainMsg(v) },
					},
				}}},
				outText,
			),
		),
		xent.TeachingTip{
			Text: "Welcome to FluXent", Open: s.open, Subtitle: "Explore the WinUI 3 control gallery.",
			Icon: "Lightbulb", ActionText: "Got it", ActionAccent: true, Untargeted: true,
			Unconstrained: s.unconstrained, HeroPlacement: heroPlaces[s.hero],
			Hero: xent.Column{
				Padding: xent.All(12), AlignItems: xent.AlignCenter, Visual: &xent.Visual{Background: 0x0078D433},
				Children: xent.Elements{
					xent.Text{Text: "HERO BANNER", FontSize: 12, FontWeight: xent.FontWeightSemiBold},
				},
			},
			Content:  xent.Text{Text: "Custom body content inside MainContentPresenter.", FontSize: 12},
			OnAction: actionMsg{},
			OnClose:  func(r xent.TipCloseReason) xent.Msg { return closeMsg(r) },
		},
		common.Example(
			"Tip events.",
			common.Card(
				xent.Text{Text: fmt.Sprintf("Action clicks: %d. Last close reason: %d.", s.actions, s.reason), FontSize: 13},
			),
		),
	}}
}
