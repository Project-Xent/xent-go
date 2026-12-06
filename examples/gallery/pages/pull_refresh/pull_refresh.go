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

func (s *State) Update(msg xent.Msg) {
	switch msg.(type) {
	case refreshMsg:
		s.busy = true
		s.count++
	case doneMsg:
		s.busy = false
	}
}

func refreshRow(i int) xent.Child {
	return xent.Text(fmt.Sprintf("Row %d", i))
}

func (s *State) View() xent.Child {
	state := "Idle"
	if s.busy {
		state = "Refreshing…"
	}
	return xent.Column().Gap(20).Items(xent.FlexAlignStretch).Children(
		common.Header(
			"PullToRefresh",
			"A RefreshContainer wrapping scrollable content. Pull from the top edge to refresh.",
		),
		common.Example(
			"List inside a top-edge pull container.",
			xent.Column().Gap(12).Items(xent.FlexAlignStretch).Children(
				xent.Refresh().H(360).Refreshing(s.busy).OnRefresh(func(int) xent.Msg { return refreshMsg{} }).Child(
					xent.List().Grow(1).Itemh(40).Items(40, refreshRow),
				),
				xent.Text(fmt.Sprintf("Refresh count: %d. %s", s.count, state)).Fontsize(13),
				xent.Button("End refresh").OnInvoke(doneMsg{}).Enabled(s.busy),
			),
		),
	)
}
