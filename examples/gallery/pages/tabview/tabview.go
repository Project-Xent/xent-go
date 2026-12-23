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

func (s *State) Update(msg xent.Msg) xent.Cmd {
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
	return nil
}

func (s *State) View() xent.Element {
	tabs := make([]xent.TabItem, len(s.ids))
	for i, id := range s.ids {
		tabs[i] = xent.TabItem{Icon: "OpenFile", Text: fmt.Sprintf("Document %d", id)}
	}
	sel := 0
	if s.sel >= 0 && s.sel < len(s.ids) {
		sel = s.sel
	}
	var content xent.Element
	if len(s.ids) > 0 {
		content = xent.Column{Gap: 8, Padding: xent.All(16), Children: xent.Elements{
			xent.Text{Text: fmt.Sprintf("Document %d", s.ids[sel]), FontSize: 20, FontWeight: xent.FontWeightSemiBold},
			xent.Text{
				Text:     "This page is a function of the model's selection — the same view subtree follows it.",
				FontSize: 13,
			},
		}}
	}
	return xent.Column{Gap: 20, AlignItems: xent.AlignStretch, Children: xent.Elements{
		common.Header(
			"TabView",
			"Tabs live in the model: selection, close, and add update the retained control.",
		),
		common.Example(
			"A TabView with closable tabs and an add button.",
			xent.TabView{
				Height: 280, Items: tabs, SelectedIndex: sel,
				OnSelect: func(i int) xent.Msg { return selectMsg(i) },
				OnClose:  func(i int) xent.Msg { return closeMsg(i) },
				OnMove:   func(from, to int) xent.Msg { return moveMsg{from: from, to: to} },
				OnAdd:    addMsg{},
				Content:  content,
			},
		),
		common.Example(
			"Compact width mode, OnHover close buttons, non-closable first tab, reorder disabled.",
			xent.TabView{
				Height: 160, SelectedIndex: 0,
				Items: []xent.TabItem{
					{Icon: "Pin", Text: "Pinned", NotClosable: true},
					{Icon: "Document", Text: "Alpha"},
					{Icon: "Document", Text: "Beta"},
				},
				WidthMode: xent.TabWidthModeCompact, CloseButtonOverlay: xent.TabCloseOverlayOnHover, NoReorder: true,
				Content: xent.Column{Padding: xent.All(12), Children: xent.Elements{
					xent.Text{Text: "Compact + OnHover close + Pinned tab"},
				}},
			},
		),
	}}
}
