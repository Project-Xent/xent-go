package radio

import (
	"fmt"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

var options = []string{"Option 1", "Option 2", "Option 3"}

type pickMsg struct {
	idx     int
	checked bool
}

type groupMsg struct {
	group, idx int
	checked    bool
}

type State struct {
	picked int
	groups [2]int
}

func New() *State { return &State{} }

func (s *State) Update(msg xent.Msg) xent.Cmd {
	switch m := msg.(type) {
	case pickMsg:
		if m.checked {
			s.picked = m.idx
		}
	case groupMsg:
		if m.checked {
			s.groups[m.group] = m.idx
		}
	}
	return nil
}

func (s *State) grouped(group, idx int) xent.Element {
	name := string(rune('A' + group))
	return xent.RadioButton{
		Text: fmt.Sprintf("Group %s - %d", name, idx+1), GroupName: name, Checked: s.groups[group] == idx,
		OnChange: func(v bool) xent.Msg { return groupMsg{group, idx, v} },
	}
}

func (s *State) View() xent.Element {
	radios := make(xent.Elements, len(options))
	for i, label := range options {
		idx := i
		radios[i] = xent.RadioButton{
			Text: label, Checked: s.picked == idx,
			OnChange: func(v bool) xent.Msg {
				return pickMsg{idx: idx, checked: v}
			},
		}
	}
	return xent.Column{Gap: 20, AlignItems: xent.AlignStretch, Children: xent.Elements{
		common.Header(
			"RadioButton",
			"RadioButtons present a set of mutually exclusive options — the model holds the index.",
		),
		common.Example(
			"A group of RadioButtons.",
			common.Demo(
				xent.Elements{xent.Column{
					Gap:      8,
					Children: radios,
				}},
				fmt.Sprintf("You selected %s", options[s.picked]),
			),
		),
		common.Example(
			"Two groups via GroupName in one panel.",
			common.Demo(
				xent.Elements{xent.Column{Gap: 8, Children: xent.Elements{
					s.grouped(0, 0), s.grouped(0, 1), s.grouped(1, 0), s.grouped(1, 1),
				}}},
				fmt.Sprintf("A: %d, B: %d", s.groups[0], s.groups[1]),
			),
		),
	}}
}
