package expander

import (
	"fmt"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

type expandMsg bool
type checkMsg bool

type expandUpMsg bool
type expandingMsg struct{}
type collapsedMsg struct{}

type State struct {
	expanded   bool
	checked    bool
	expandedUp bool
	expanding  int
	collapsed  int
}

func New() *State { return &State{} }

func (s *State) Update(msg xent.Msg) xent.Cmd {
	switch m := msg.(type) {
	case expandMsg:
		s.expanded = bool(m)
	case checkMsg:
		s.checked = bool(m)
	case expandUpMsg:
		s.expandedUp = bool(m)
	case expandingMsg:
		s.expanding++
	case collapsedMsg:
		s.collapsed++
	}
	return nil
}

func (s *State) View() xent.Element {
	return xent.Column{Gap: 20, AlignItems: xent.AlignStretch, Children: xent.Elements{
		common.Header("Expander", "An Expander shows a header and reveals a content region when toggled."),
		common.Example(
			"An Expander with interactive content.",
			xent.Expander{
				Text: "This Expander is bound to the model", Expanded: s.expanded,
				OnToggle: func(b bool) xent.Msg { return expandMsg(b) },
				Content: xent.Elements{
					xent.Text{Text: "Anything can live in here — it is a normal container."},
					xent.CheckBox{
						Text: "A checkbox inside the Expander", Checked: s.checked,
						OnChange: func(b bool) xent.Msg { return checkMsg(b) },
					},
				},
			},
		),
		common.Example(
			"ExpandDirectionUp with separate Expanding / Collapsed events.",
			common.Demo(
				xent.Elements{
					xent.Expander{
						Text: "Expands upward above the header", Expanded: s.expandedUp,
						ExpandDirection: xent.ExpandDirectionUp,
						OnToggle:        func(b bool) xent.Msg { return expandUpMsg(b) },
						OnExpanding:     expandingMsg{}, OnCollapsed: collapsedMsg{},
						Content: xent.Text{Text: "Upward content panel above the header."},
					},
				},
				fmt.Sprintf("Expanding: %d | Collapsed: %d", s.expanding, s.collapsed),
			),
		),
	}}
}
