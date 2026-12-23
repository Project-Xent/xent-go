package split

import (
	"fmt"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

type action int

const (
	actionNone action = iota
	actionSave
	actionSaveAs
	actionSaveAll
)

type primaryMsg struct{}
type menuMsg action

type State struct {
	action action
}

func New() *State { return &State{} }

func (s *State) Update(msg xent.Msg) xent.Cmd {
	switch m := msg.(type) {
	case primaryMsg:
		s.action = actionSave
	case menuMsg:
		s.action = action(m)
	}
	return nil
}

func (s *State) View() xent.Element {
	text := "(nothing yet)"
	switch s.action {
	case actionSave:
		text = "Saved"
	case actionSaveAs:
		text = "Saved as..."
	case actionSaveAll:
		text = "Saved all"
	}
	return xent.Column{Gap: 20, AlignItems: xent.AlignStretch, Children: xent.Elements{
		common.Header(
			"SplitButton",
			"The left zone fires the default action; the chevron opens a menu of alternatives.",
		),
		common.Example(
			"A SplitButton for saving with alternatives.",
			common.Demo(
				xent.Elements{
					xent.SplitButton{
						Text: "Save", Icon: "Save", OnClick: primaryMsg{},
						Menu: xent.Menu{
							xent.MenuItem{Text: "Save as...", OnClick: menuMsg(actionSaveAs)},
							xent.MenuItem{Text: "Save all", OnClick: menuMsg(actionSaveAll)},
						},
					},
				},
				fmt.Sprintf("Last action: %s", text),
			),
		),
	}}
}
