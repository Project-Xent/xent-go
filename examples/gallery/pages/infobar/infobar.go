package infobar

import (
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

type State struct {
	open [4]bool
}

func New() *State { return &State{open: [4]bool{true, true, true, true}} }

func (s *State) Update(msg xent.Msg) {
	switch m := msg.(type) {
	case closeMsg:
		if int(m) >= 0 && int(m) < len(s.open) {
			s.open[int(m)] = false
		}
	case resetMsg:
		s.open = [4]bool{true, true, true, true}
	}
}

func bar(s *State, i int) xent.Child {
	if !s.open[i] {
		return nil
	}
	return xent.Infobar(titles[i]).
		Key(i).
		Message("Essential app message; closable like the real control.").
		Severity(severities[i]).
		Closable(true).
		OnClose(func(int) xent.Msg { return closeMsg(i) })
}

func (s *State) View() xent.Child {
	return xent.Column().Gap(20).Items(xent.FlexAlignStretch).Children(
		common.Header(
			"InfoBar",
			"Use an InfoBar for essential status messages. Closing one just flips a model flag.",
		),
		common.Example(
			"One bar per severity; close them, then restore.",
			xent.Column().Gap(8).Items(xent.FlexAlignStretch).Children(
				xent.Column().Gap(8).Items(xent.FlexAlignStretch).Children(
					bar(s, 0),
					bar(s, 1),
					bar(s, 2),
					bar(s, 3),
				),
				xent.Button("Restore all info bars").Alignself(xent.FlexAlignStart).OnInvoke(resetMsg{}),
			),
		),
	)
}
