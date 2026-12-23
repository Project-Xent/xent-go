package pull_refresh

import (
	"fmt"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

type refreshMsg struct{}
type doneMsg struct{}

type State struct {
	busy  bool
	count int
}

func New() *State { return &State{} }

func (s *State) Update(msg xent.Msg) xent.Cmd {
	switch msg.(type) {
	case refreshMsg:
		s.busy = true
		s.count++
	case doneMsg:
		s.busy = false
	}
	return nil
}

func refreshRow(i int) xent.Element {
	return xent.Text{Text: fmt.Sprintf("Row %d", i)}
}

func (s *State) View() xent.Element {
	state := "Idle"
	if s.busy {
		state = "Refreshing…"
	}
	return xent.Column{Gap: 20, AlignItems: xent.AlignStretch, Children: xent.Elements{
		common.Header(
			"PullToRefresh",
			"A RefreshContainer wrapping scrollable content. Pull from the top edge to refresh.",
		),
		common.Example(
			"List inside a top-edge pull container.",
			xent.Column{Gap: 12, AlignItems: xent.AlignStretch, Children: xent.Elements{
				xent.RefreshContainer{
					Height: 360, Refreshing: s.busy,
					OnRefresh: func(int) xent.Msg { return refreshMsg{} },
					Content:   xent.ListView{Grow: 1, ItemHeight: 40, Count: 40, Item: refreshRow},
				},
				xent.Text{Text: fmt.Sprintf("Refresh count: %d. %s", s.count, state), FontSize: 13},
				xent.Button{Text: "End refresh", OnClick: doneMsg{}, Disabled: !s.busy},
			}},
		),
	}}
}
