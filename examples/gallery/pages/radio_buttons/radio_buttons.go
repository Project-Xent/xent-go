package radio_buttons

import (
	"fmt"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

var items = []string{"Option A", "Option B", "Option C"}

type selectMsg int

type State struct {
	sel int
}

func New() *State { return &State{} }

func (s *State) Update(msg xent.Msg) {
	if m, ok := msg.(selectMsg); ok {
		s.sel = int(m)
	}
}

func (s *State) View() xent.Child {
	status := "Nothing selected"
	if s.sel >= 0 && s.sel < len(items) {
		status = items[s.sel]
	}
	return xent.Column().Gap(20).Items(xent.FlexAlignStretch).Children(
		common.Header(
			"RadioButtons",
			"A grouped set of mutually exclusive radio options — one control, one selection index.",
		),
		common.Example(
			"A RadioButtons group with a header.",
			common.Demo(
				[]xent.Child{
					xent.Radiogroup().Sel(s.sel).OnSelect(func(v int) xent.Msg { return selectMsg(v) }).Header("Background").Items(items),
				},
				fmt.Sprintf("Selected: %s", status),
			),
		),
	)
}
