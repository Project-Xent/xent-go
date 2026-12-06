package tooltip

import (
	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

type State struct{}

func New() *State {
	return &State{}
}

func (s *State) Update(msg xent.Msg) {}

func (s *State) View() xent.Child {
	return xent.Column().Gap(20).Items(xent.FlexAlignStretch).Children(
		common.Header("ToolTip", "Give any element a `tip`; it shows after a short hover."),
		common.Example(
			"A Button with a ToolTip.",
			common.Card(
				xent.Row().Gap(8).Items(xent.FlexAlignCenter).Wrap(xent.FlexWrapWrap).Children(
					xent.Button("Hover me").Tip("A simple ToolTip on a Button"),
					xent.Iconbutton().Icon("Save").Tip("Icon-only buttons especially need one").A11y(xent.NewA11y().Name("Save")),
				),
			),
		),
	)
}
