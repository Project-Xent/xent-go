package dialog

import (
	"fmt"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

var results = [3]string{"Cancelled", "Deleted", "Archived"}

type openMsg struct{}
type resultMsg int

type primaryMsg bool
type fullMsg bool
type lockMsg bool
type closingMsg struct{}

type State struct {
	open      bool
	result    int
	noPrimary bool
	full      bool
	lock      bool
	closings  int
}

func New() *State { return &State{result: -1} }

func (s *State) Update(msg xent.Msg) xent.Cmd {
	switch m := msg.(type) {
	case openMsg:
		s.open = true
	case resultMsg:
		s.open = false
		s.result = int(m)
	case primaryMsg:
		s.noPrimary = !bool(m)
	case fullMsg:
		s.full = bool(m)
	case lockMsg:
		s.lock = bool(m)
	case closingMsg:
		s.closings++
	}
	return nil
}

func (s *State) View() xent.Element {
	lock := xent.CheckBox{
		Text: "Cancel Closing event", Checked: s.lock,
		OnChange: func(v bool) xent.Msg { return lockMsg(v) },
	}
	result := "(none yet)"
	if s.result >= 0 && s.result < len(results) {
		result = results[s.result]
	}
	return xent.Column{Gap: 20, AlignItems: xent.AlignStretch, Children: xent.Elements{
		common.Header("ContentDialog", "A modal dialog controlled by the model: open while a flag is true."),
		common.Example(
			"A dialog with Delete / Cancel buttons, enabled toggles, FullSizeDesired, and cancellable Closing.",
			common.Demo(
				xent.Elements{xent.Column{Gap: 8, Children: xent.Elements{
					xent.Button{Text: "Show dialog", OnClick: openMsg{}},
					xent.CheckBox{
						Text: "IsPrimaryButtonEnabled", Checked: !s.noPrimary,
						OnChange: func(v bool) xent.Msg { return primaryMsg(v) },
					},
					xent.CheckBox{
						Text: "FullSizeDesired", Checked: s.full,
						OnChange: func(v bool) xent.Msg { return fullMsg(v) },
					},
					lock,
				}}},
				fmt.Sprintf("Last result: %s | Closing events: %d", result, s.closings),
			),
		),
		xent.ContentDialog{
			Text: "Delete file?", Open: s.open, PrimaryText: "Delete", SecondaryText: "Archive", CloseText: "Cancel",
			DefaultButton: xent.DialogButtonClose, PrimaryDisabled: s.noPrimary, FullSize: s.full, CancelClose: s.lock,
			OnClosing: closingMsg{},
			OnClose:   func(r xent.DialogResult) xent.Msg { return resultMsg(r) },
			Content: xent.Elements{
				xent.Text{Text: "This file will be permanently removed. This cannot be undone.", FontSize: 14},
				lock,
			},
		},
	}}
}
