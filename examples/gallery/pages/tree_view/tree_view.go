package tree_view

import (
	"fmt"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

type selectMsg struct {
	index    int
	selected bool
}

type invokeMsg int

type expandMsg struct {
	index    int
	expanded bool
}

type State struct {
	sel              int
	invoke           int
	docsExpanded     bool
	picturesExpanded bool
}

func New() *State {
	return &State{sel: 0, invoke: -1, docsExpanded: true, picturesExpanded: false}
}

func (s *State) expand(index int, expanded bool) {
	if index == 0 {
		s.docsExpanded = expanded
		return
	}
	pictures := 1
	if s.docsExpanded {
		pictures = 3
	}
	if index == pictures {
		s.picturesExpanded = expanded
	}
}

func (s *State) Update(msg xent.Msg) {
	switch m := msg.(type) {
	case selectMsg:
		s.sel = max(0, m.index)
	case invokeMsg:
		s.invoke = int(m)
	case expandMsg:
		s.expand(m.index, m.expanded)
	}
}

func (s *State) View() xent.Child {
	sel := "Nothing selected."
	if s.sel > 0 {
		sel = fmt.Sprintf("Selected flat row: %d", s.sel-1)
	}
	inv := "Double-click a row to invoke."
	if s.invoke >= 0 {
		inv = fmt.Sprintf("Last invoked: %d", s.invoke)
	}
	roots := []xent.TreeNode{
		{
			Text:     "Documents",
			Icon:     "Folder",
			Expanded: s.docsExpanded,
			Children: []xent.TreeNode{{Text: "Proposal.docx"}, {Text: "Budget.xlsx"}},
		},
		{
			Text:     "Pictures",
			Icon:     "Pictures",
			Expanded: s.picturesExpanded,
			Children: []xent.TreeNode{{Text: "Vacation"}, {Text: "Screenshots"}},
		},
		{Text: "Music", Icon: "MusicNote"},
	}
	return xent.Column().Gap(20).Items(xent.FlexAlignStretch).Children(
		common.Header(
			"TreeView",
			"Hierarchical data flattened into a virtualized list. Chevron toggles expand; row selects and invokes.",
		),
		common.Example(
			"Sample folder tree.",
			xent.Column().Gap(12).Items(xent.FlexAlignStretch).Children(
				xent.Tree().
					H(280).
					Items(roots).
					Sel(s.sel).
					OnSelect(func(i int, b bool) xent.Msg { return selectMsg{index: i, selected: b} }).
					OnInvoke(func(i int) xent.Msg { return invokeMsg(i) }).
					OnExpand(func(i int, b bool) xent.Msg { return expandMsg{index: i, expanded: b} }),
				xent.Text(sel).Fontsize(13),
				xent.Text(inv).Fontsize(13),
			),
		),
	)
}
