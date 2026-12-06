package selector_bar

import (
	"fmt"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

var items = []xent.SelectorItem{
	{Icon: "List", Text: "All"},
	{Icon: "MusicNote", Text: "Music"},
	{Icon: "Video", Text: "Video"},
	{Icon: "Pictures", Text: "Photos"},
}

type selectMsg int

type State struct {
	sel int
}

func New() *State { return &State{} }

func (s *State) Update(msg xent.Msg) {
	switch m := msg.(type) {
	case selectMsg:
		s.sel = int(m)
	}
}

func (s *State) View() xent.Child {
	status := "No filter selected."
	if s.sel >= 0 && s.sel < len(items) {
		status = fmt.Sprintf("Filter: %s", items[s.sel].Text)
	}
	return xent.Column().Gap(20).Items(xent.FlexAlignStretch).Children(
		common.Header("SelectorBar", "A horizontal strip of pill toggles — one selected item at a time."),
		common.Example(
			"Icon+text selector items.",
			common.Demo(
				[]xent.Child{xent.Selector().Items(items).Sel(s.sel).OnSelect(func(i int) xent.Msg { return selectMsg(i) })},
				status,
			),
		),
	)
}
