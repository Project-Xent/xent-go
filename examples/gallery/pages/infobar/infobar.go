package infobar

import (
	"fmt"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

var titles = [4]string{"Informational", "Success", "Warning", "Error"}

var severities = [4]xent.InfoBarSeverity{
	xent.InfoBarSeverityInformational,
	xent.InfoBarSeveritySuccess,
	xent.InfoBarSeverityWarning,
	xent.InfoBarSeverityError,
}

type closeMsg int
type resetMsg struct{}

type syncToggleMsg struct{}
type iconMsg bool
type actionMsg struct{}

type State struct {
	open       [4]bool
	syncClosed bool
	hideIcon   bool
	actions    int
}

func New() *State { return &State{open: [4]bool{true, true, true, true}} }

func (s *State) Update(msg xent.Msg) xent.Cmd {
	switch m := msg.(type) {
	case closeMsg:
		if int(m) >= 0 && int(m) < len(s.open) {
			s.open[int(m)] = false
		}
	case resetMsg:
		s.open = [4]bool{true, true, true, true}
	case syncToggleMsg:
		s.syncClosed = !s.syncClosed
	case iconMsg:
		s.hideIcon = !bool(m)
	case actionMsg:
		s.actions++
	}
	return nil
}

func bar(s *State, i int) xent.Element {
	if !s.open[i] {
		return nil
	}
	return xent.InfoBar{
		Text: titles[i], Key: i, Message: "Essential app message; closable like the real control.",
		Severity: severities[i], Closable: true,
		OnClose: closeMsg(i),
	}
}

func (s *State) View() xent.Element {
	toggle := "Close InfoBar"
	if s.syncClosed {
		toggle = "Open InfoBar"
	}
	return xent.Column{Gap: 20, AlignItems: xent.AlignStretch, Children: xent.Elements{
		common.Header(
			"InfoBar",
			"Use an InfoBar for essential status messages. Closing one just flips a model flag.",
		),
		common.Example(
			"One bar per severity; close them, then restore.",
			xent.Column{Gap: 8, AlignItems: xent.AlignStretch, Children: xent.Elements{
				xent.Column{Gap: 8, AlignItems: xent.AlignStretch, Children: xent.Elements{
					bar(s, 0),
					bar(s, 1),
					bar(s, 2),
					bar(s, 3),
				}},
				xent.Button{Text: "Restore all info bars", AlignSelf: xent.AlignStart, OnClick: resetMsg{}},
			}},
		),
		common.Example(
			"Controlled Closed, ActionText, custom Icon, HideIcon, and custom Content.",
			xent.Column{Gap: 8, AlignItems: xent.AlignStretch, Children: xent.Elements{
				xent.Row{Gap: 12, AlignItems: xent.AlignCenter, Children: xent.Elements{
					xent.Button{Text: toggle, OnClick: syncToggleMsg{}},
					xent.CheckBox{
						Text: "IsIconVisible", Checked: !s.hideIcon,
						OnChange: func(v bool) xent.Msg { return iconMsg(v) },
					},
					xent.Text{Text: fmt.Sprintf("Action clicks: %d", s.actions), FontSize: 13},
				}},
				xent.InfoBar{
					Text: "Syncing", Message: "Background workspace sync in progress.",
					Severity: xent.InfoBarSeverityInformational, Closable: true, Closed: s.syncClosed,
					HideIcon: s.hideIcon, Icon: "Sync", ActionText: "Retry",
					OnAction: actionMsg{}, OnClose: syncToggleMsg{},
					Content: xent.ProgressBar{Value: 65, Max: 100},
				},
			}},
		),
	}}
}
