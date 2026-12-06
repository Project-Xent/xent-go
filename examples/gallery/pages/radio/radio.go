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

type State struct {
	picked int
}

func New() *State { return &State{} }

func (s *State) Update(msg xent.Msg) {
	if m, ok := msg.(pickMsg); ok && m.checked {
		s.picked = m.idx
	}
}

func (s *State) View() xent.Child {
	radios := make([]xent.Child, len(options))
	for i, label := range options {
		idx := i
		radios[i] = xent.Radio(label).Checked(s.picked == idx).OnChange(func(v bool) xent.Msg {
			return pickMsg{idx: idx, checked: v}
		})
	}
	return xent.Column().Gap(20).Items(xent.FlexAlignStretch).Children(
		common.Header(
			"RadioButton",
			"RadioButtons present a set of mutually exclusive options — the model holds the index.",
		),
		common.Example(
			"A group of RadioButtons.",
			common.Demo(
				[]xent.Child{xent.Column().Gap(8).Extend(radios)},
				fmt.Sprintf("You selected %s", options[s.picked]),
			),
		),
	)
}
