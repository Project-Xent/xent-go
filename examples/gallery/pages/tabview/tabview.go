package tabview

import (
	"fmt"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

const maxTabs = 8

type selectMsg int
type closeMsg int
type moveMsg struct {
	from int
	to   int
}
type addMsg struct{}

type State struct {
	ids  []int
	next int
	sel  int
}

func New() *State { return &State{ids: []int{1, 2, 3}, next: 4} }

func selectionAfterClose(s *State, index int) int {
	count := len(s.ids)
	if count == 1 {
		return -1
	}
	sel := max(s.sel, 0)
	if sel > index {
		return s.sel - 1
	}
	if sel != index {
		return s.sel
	}
	if index < count-1 {
		return index
	}
	return count - 2
}

func closeTab(s *State, index int) {
	if index < 0 || index >= len(s.ids) {
		return
	}
	sel := selectionAfterClose(s, index)
	s.ids = append(s.ids[:index], s.ids[index+1:]...)
	s.sel = sel
}

func selectionAfterMove(sel, from, to int) int {
	if sel == from {
		return to
	}
	if from < sel && sel <= to {
		return sel - 1
	}
	if to <= sel && sel < from {
		return sel + 1
	}
	return sel
}

func moveTab(s *State, from, to int) {
	if from < 0 || to < 0 || from >= len(s.ids) || to >= len(s.ids) {
		return
	}
	id := s.ids[from]
	s.ids = append(s.ids[:from], s.ids[from+1:]...)
	s.ids = append(s.ids, 0)
	copy(s.ids[to+1:], s.ids[to:])
	s.ids[to] = id
	s.sel = selectionAfterMove(s.sel, from, to)
}

func addTab(s *State) {
	if len(s.ids) >= maxTabs {
		return
	}
	s.ids = append(s.ids, s.next)
	s.next++
	s.sel = len(s.ids) - 1
}

func (s *State) Update(msg xent.Msg) {
	switch m := msg.(type) {
	case selectMsg:
		s.sel = int(m)
	case closeMsg:
		closeTab(s, int(m))
	case moveMsg:
		moveTab(s, m.from, m.to)
	case addMsg:
		addTab(s)
	}
}

func (s *State) View() xent.Child {
	tabs := make([]xent.TabItem, len(s.ids))
	for i, id := range s.ids {
		tabs[i] = xent.TabItem{Icon: "OpenFile", Label: fmt.Sprintf("Document %d", id)}
	}
	sel := 0
	if s.sel >= 0 && s.sel < len(s.ids) {
		sel = s.sel
	}
	var content xent.Child
	if len(s.ids) > 0 {
		content = xent.Column().Gap(8).P(16).Children(
			xent.Text(fmt.Sprintf("Document %d", s.ids[sel])).Fontsize(20).Fontweight(xent.FontWeightSemiBold),
			xent.Text("This page is a function of the model's selection — the same view subtree follows it.").Fontsize(13),
		)
	}
	return xent.Column().Gap(20).Items(xent.FlexAlignStretch).Children(
		common.Header(
			"TabView",
			"Tabs live in the model: selection, close, and add update the retained control.",
		),
		common.Example(
			"A TabView with closable tabs and an add button.",
			xent.Tabs().
				H(280).
				Items(tabs).
				Sel(sel).
				Addvisible(true).
				OnSelect(func(i int) xent.Msg { return selectMsg(i) }).
				OnClose(func(i int) xent.Msg { return closeMsg(i) }).
				OnMove(func(from, to int) xent.Msg { return moveMsg{from: from, to: to} }).
				OnInvoke(addMsg{}).
				Child(content),
		),
	)
}
