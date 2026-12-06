package title_bar

import (
	"fmt"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

type backMsg struct{}
type paneMsg struct{}

type State struct {
	back int
	pane int
}

func New() *State {
	return &State{}
}

func (s *State) Update(msg xent.Msg) {
	switch msg.(type) {
	case backMsg:
		s.back++
	case paneMsg:
		s.pane++
	}
}

func slotsDemo(visible bool) xent.Child {
	bar := xent.Titlebar("FluXent Gallery").Subtitle("Preview")
	if !visible {
		return bar
	}
	return bar.Children(
		xent.Navslot().Key("left-header").Titleslot(xent.TitleBarSlotLeftHeader).Child(xent.Text("Left header").Fontsize(12)),
		xent.Navslot().Key("content").Titleslot(xent.TitleBarSlotContent).Child(xent.Button("Remove slots").OnInvoke(paneMsg{})),
		xent.Navslot().Key("right-header").Titleslot(xent.TitleBarSlotRightHeader).Child(xent.Text("Right header").Fontsize(12)),
	)
}

func (s *State) View() xent.Child {
	return xent.Column().Gap(20).Items(xent.FlexAlignStretch).Children(
		common.Header(
			"TitleBar",
			"A window title-bar band: an app icon, title and subtitle, plus optional back and pane-toggle buttons. Opt into window integration to make the band drag the window.",
		),
		common.Example(
			"Icon, title, subtitle, back and pane-toggle buttons.",
			xent.Card().Gap(0).Items(xent.FlexAlignStretch).Padding(0, 0, 0, 0).Child(
				xent.Titlebar("FluXent Gallery").
					Subtitle("Preview").
					Icon("Home").
					Showback(true).
					Showtoggle(true).
					OnInvoke(backMsg{}).
					OnToggle(func(bool) xent.Msg { return paneMsg{} }),
			),
		),
		common.Example(
			"Content, left header, and right header",
			xent.Column().Gap(8).Items(xent.FlexAlignStretch).Children(
				xent.Button("Toggle title bar slots").OnInvoke(paneMsg{}),
				slotsDemo(s.pane&1 != 0),
			),
		),
		common.Example(
			"Button events.",
			common.Card(
				xent.Text(fmt.Sprintf("Back clicks: %d.  Pane-toggle clicks: %d.", s.back, s.pane)).Fontsize(13),
			),
		),
	)
}
