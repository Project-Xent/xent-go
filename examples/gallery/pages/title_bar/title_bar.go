package title_bar

import (
	"fmt"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

type backMsg struct{}
type paneMsg struct{}
type slotsMsg struct{}

type State struct {
	back  int
	pane  int
	slots bool
}

func New() *State {
	return &State{}
}

func (s *State) Update(msg xent.Msg) xent.Cmd {
	switch msg.(type) {
	case backMsg:
		s.back++
	case paneMsg:
		s.pane++
	case slotsMsg:
		s.slots = !s.slots
	}
	return nil
}

func slotsDemo(visible bool) xent.Element {
	bar := xent.TitleBar{Text: "FluXent Gallery", Subtitle: "Preview"}
	if !visible {
		return bar
	}
	bar.LeftHeader = xent.Text{Text: "Left header", FontSize: 12}
	bar.Content = xent.Button{Text: "Remove slots", OnClick: slotsMsg{}}
	bar.RightHeader = xent.Text{Text: "Right header", FontSize: 12}
	return bar
}

func (s *State) View() xent.Element {
	return xent.Column{Gap: 20, AlignItems: xent.AlignStretch, Children: xent.Elements{
		common.Header(
			"TitleBar",
			"A window title-bar band: an app icon, title and subtitle, plus optional back and pane-toggle buttons. Opt into window integration to make the band drag the window.",
		),
		common.Example(
			"Icon, title, subtitle, back and pane-toggle buttons.",
			xent.Card{
				Gap: new(0.0), AlignItems: xent.AlignStretch, Padding: new(xent.All(0)),
				Children: xent.Elements{
					xent.TitleBar{
						Text: "FluXent Gallery", Subtitle: "Preview", Icon: "Home", ShowBack: true,
						ShowPaneToggle: true, OnBack: backMsg{},
						OnPaneToggle: func(bool) xent.Msg { return paneMsg{} },
					},
				},
			},
		),
		common.Example(
			"Content, left header, and right header",
			xent.Column{Gap: 8, AlignItems: xent.AlignStretch, Children: xent.Elements{
				xent.Button{Text: "Toggle title bar slots", OnClick: slotsMsg{}},
				slotsDemo(s.slots),
			}},
		),
		common.Example(
			"Button events.",
			common.Card(
				xent.Text{Text: fmt.Sprintf("Back clicks: %d.  Pane-toggle clicks: %d.", s.back, s.pane), FontSize: 13},
			),
		),
	}}
}
