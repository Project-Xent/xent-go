package expander

import (
	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

type expandMsg bool
type checkMsg bool

type State struct {
	expanded bool
	checked  bool
}

func New() *State { return &State{} }

func (s *State) Update(msg xent.Msg) {
	switch m := msg.(type) {
	case expandMsg:
		s.expanded = bool(m)
	case checkMsg:
		s.checked = bool(m)
	}
}

func (s *State) View() xent.Child {
	return xent.Column().Gap(20).Items(xent.FlexAlignStretch).Children(
		common.Header("Expander", "An Expander shows a header and reveals a content region when toggled."),
		common.Example(
			"An Expander with interactive content.",
			xent.Expander("This Expander is bound to the model").
				Expanded(s.expanded).
				OnToggle(func(b bool) xent.Msg { return expandMsg(b) }).
				Children(
					xent.Text("Anything can live in here — it is a normal container."),
					xent.Checkbox("Even this checkbox from the CheckBox page").
						Checked(s.checked).
						OnChange(func(b bool) xent.Msg { return checkMsg(b) }),
				),
		),
	)
}
