package dialog

import (
	"fmt"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

var results = [3]string{"Cancelled", "Deleted", "Secondary"}

type openMsg struct{}
type resultMsg int

type State struct {
	open   bool
	result int
}

func New() *State { return &State{result: -1} }

func (s *State) Update(msg xent.Msg) {
	switch m := msg.(type) {
	case openMsg:
		s.open = true
	case resultMsg:
		s.open = false
		s.result = int(m)
	}
}

func (s *State) View() xent.Child {
	result := "(none yet)"
	if s.result >= 0 && s.result < len(results) {
		result = results[s.result]
	}
	return xent.Column().Gap(20).Items(xent.FlexAlignStretch).Children(
		common.Header("ContentDialog", "A modal dialog controlled by the model: open while a flag is true."),
		common.Example(
			"A dialog with Delete / Cancel buttons. Cancel is the default.",
			common.Demo(
				[]xent.Child{xent.Button("Show dialog").OnInvoke(openMsg{})},
				fmt.Sprintf("Last result: %s", result),
			),
		),
		xent.Dialog("Delete file?").
			Open(s.open).
			Primary("Delete").
			Close("Cancel").
			DefaultButton(xent.DialogButtonClose).
			W(400).
			Contenth(56).
			OnClose(func(r int) xent.Msg { return resultMsg(r) }).
			Child(xent.Text("This file will be permanently removed. This cannot be undone.").Fontsize(14)),
	)
}
