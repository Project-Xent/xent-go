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

type lazyExpandMsg struct {
	index    int
	expanded bool
}

type State struct {
	sel              int
	invoke           int
	docsExpanded     bool
	picturesExpanded bool
	lazyLoaded       bool
	lazyExpanded     bool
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

func (s *State) Update(msg xent.Msg) xent.Cmd {
	switch m := msg.(type) {
	case selectMsg:
		s.sel = max(0, m.index)
	case invokeMsg:
		s.invoke = int(m)
	case expandMsg:
		s.expand(m.index, m.expanded)
	case lazyExpandMsg:
		if m.index == 0 {
			s.lazyLoaded = s.lazyLoaded || m.expanded
			s.lazyExpanded = m.expanded
		}
	}
	return nil
}

func (s *State) View() xent.Element {
	sel := "Nothing selected."
	if s.sel > 0 {
		sel = fmt.Sprintf("Selected flat row: %d", s.sel-1)
	}
	inv := "Double-click a row to invoke."
	if s.invoke >= 0 {
		inv = fmt.Sprintf("Last invoked: %d", s.invoke)
	}
	lazy := xent.TreeNode{
		Text: "Lazy Folder (Click chevron)", Icon: "Folder", Expanded: s.lazyExpanded, HasUnrealizedChildren: true,
	}
	if s.lazyLoaded {
		lazy.Text = "Lazy Folder (Loaded)"
		lazy.HasUnrealizedChildren = false
		lazy.Children = []xent.TreeNode{{Text: "Loaded A"}, {Text: "Loaded B"}}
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
	return xent.Column{Gap: 20, AlignItems: xent.AlignStretch, Children: xent.Elements{
		common.Header(
			"TreeView",
			"Hierarchical data flattened into a virtualized list. Chevron toggles expand; row selects and invokes.",
		),
		common.Example(
			"Sample folder tree.",
			xent.Column{Gap: 12, AlignItems: xent.AlignStretch, Children: xent.Elements{
				xent.TreeView{
					Height: 280, Items: roots, SelectedIndex: s.sel,
					OnSelect: func(i int, b bool) xent.Msg { return selectMsg{index: i, selected: b} },
					OnInvoke: func(i int) xent.Msg { return invokeMsg(i) },
					OnExpand: func(i int, b bool) xent.Msg { return expandMsg{index: i, expanded: b} },
				},
				xent.Text{Text: sel, FontSize: 13},
				xent.Text{Text: inv, FontSize: 13},
			}},
		),
		common.Example(
			"Custom glyphs (+/-) and HasUnrealizedChildren lazy loading on expand.",
			xent.TreeView{
				Height: 140, Items: []xent.TreeNode{lazy}, ExpandedGlyph: "-", CollapsedGlyph: "+",
				OnExpand: func(i int, b bool) xent.Msg { return lazyExpandMsg{index: i, expanded: b} },
			},
		),
	}}
}
