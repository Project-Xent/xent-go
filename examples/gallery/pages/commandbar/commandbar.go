package commandbar

import (
	"fmt"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

var commands = [10]string{"Add", "Edit", "Share", "Save", "Delete", "Copy", "Cut", "Paste", "Settings", "Print"}

var shareTargets = [3]string{"Email", "Copy link", "Nearby share"}

type actionMsg int
type stageMsg string
type overflowMsg xent.DynamicOverflowAction
type shareMsg int
type filterMsg string
type openMsg bool
type favMsg bool
type boldMsg bool

type State struct {
	last int
	open bool
	fav  bool
	bold bool

	stage         string
	stages        int
	overflow      xent.DynamicOverflowAction
	overflowCount int
	share         int
	filter        string
}

func New() *State { return &State{last: -1, stage: "Closed", share: -1} }

func (s *State) Update(msg xent.Msg) xent.Cmd {
	switch m := msg.(type) {
	case actionMsg:
		s.last = int(m)
	case openMsg:
		s.open = bool(m)
	case favMsg:
		s.fav = bool(m)
	case boldMsg:
		s.bold = bool(m)
	case stageMsg:
		s.stage = string(m)
		s.stages++
	case overflowMsg:
		s.overflow = xent.DynamicOverflowAction(m)
		s.overflowCount++
	case shareMsg:
		s.share = int(m)
	case filterMsg:
		s.filter = string(m)
	}
	return nil
}

func command(i int, secondary bool, accel string) xent.Element {
	return xent.AppBarButton{
		Text: commands[i], Icon: commands[i], Secondary: secondary, Accelerator: accel, OnClick: actionMsg(i),
	}
}

func shareButton() xent.Element {
	return xent.AppBarButton{
		Text: "Share", Icon: "Share", OnClick: actionMsg(2),
		Menu: xent.Menu{
			xent.MenuItem{Text: shareTargets[0], Icon: "Mail", OnClick: shareMsg(0)},
			xent.MenuItem{Text: shareTargets[1], Icon: "Link", OnClick: shareMsg(1)},
			xent.MenuItem{Text: shareTargets[2], Icon: "Share", OnClick: shareMsg(2)},
		},
	}
}

func (s *State) barStatus() string {
	cmd, share, filter := "none", "none", "empty"
	if s.last >= 0 {
		cmd = commands[s.last]
	}
	if s.share >= 0 {
		share = shareTargets[s.share]
	}
	if s.filter != "" {
		filter = s.filter
	}
	return fmt.Sprintf("Cmd: %s | Share flyout: %s | Filter: %s | Stage: %s (%d)", cmd, share, filter, s.stage, s.stages)
}

func (s *State) overflowStatus() string {
	action := "none"
	switch s.overflow {
	case xent.DynamicOverflowActionAdding:
		action = "AddingToOverflow"
	case xent.DynamicOverflowActionRemoving:
		action = "RemovingFromOverflow"
	}
	return fmt.Sprintf("DynamicOverflowItemsChanging: %s (%d)", action, s.overflowCount)
}

func barCard(bar xent.Element, status string) xent.Element {
	return xent.Card{Gap: new(12.0), AlignItems: xent.AlignStretch, Children: xent.Elements{
		xent.Text{Text: status, FontSize: 13},
		bar,
	}}
}

func (s *State) View() xent.Element {
	labeled := xent.CommandBar{
		Open:      s.open,
		OnOpen:    func(v bool) xent.Msg { return openMsg(v) },
		OnOpening: stageMsg("Opening"), OnOpened: stageMsg("Opened"),
		OnClosing: stageMsg("Closing"), OnClosed: stageMsg("Closed"),
		Children: xent.Elements{
			xent.Text{
				Text: "Now editing: roadmap.docx", FontSize: 13, FontWeight: xent.FontWeightSemiBold,
				Margin: xent.Insets{Left: 8, Right: 12},
			},
			xent.AppBarElementContainer{
				Padding: xent.Insets{Left: 4, Top: 8, Right: 4},
				Content: xent.TextBox{
					Placeholder: "Quick filter...", Width: 136, Text: s.filter,
					OnChange: func(v string) xent.Msg { return filterMsg(v) },
				},
			},
			command(0, false, ""),
			command(1, false, ""),
			shareButton(),
			xent.AppBarSeparator{},
			xent.AppBarToggleButton{
				Text: "Favorite", Icon: "Favorite", Checked: s.fav,
				OnChange: func(v bool) xent.Msg { return favMsg(v) },
			},
			command(8, true, "Ctrl+I"),
			command(9, true, "Ctrl+P"),
		},
	}
	dynamic := xent.CommandBar{
		DefaultLabelPosition: xent.LabelPositionRight, DynamicOverflow: true,
		OnOverflowChanging: func(a xent.DynamicOverflowAction) xent.Msg { return overflowMsg(a) },
		Children: xent.Elements{
			xent.Text{Text: "Toolbar", FontSize: 13, Margin: xent.Insets{Left: 8, Right: 12}},
			command(0, false, ""),
			command(1, false, ""),
			command(2, false, ""),
			command(3, false, ""),
			xent.AppBarSeparator{},
			command(4, false, ""),
			command(5, false, ""),
			command(6, false, ""),
			command(7, false, ""),
			xent.AppBarToggleButton{
				Text: "Bold", Icon: "Font", Checked: s.bold, Secondary: true,
				OnChange: func(v bool) xent.Msg { return boldMsg(v) },
			},
			command(8, true, "Ctrl+I"),
		},
	}
	minimal := xent.CommandBar{ClosedDisplayMode: xent.AppBarModeMinimal, Children: xent.Elements{
		command(0, false, ""),
		command(1, false, ""),
		command(9, true, "Ctrl+P"),
	}}
	return xent.Column{Gap: 20, AlignItems: xent.AlignStretch, Children: xent.Elements{
		common.Header("CommandBar", "A toolbar for primary commands, with secondary commands in an overflow menu."),
		common.Example(
			"Custom left Content, AppBarElementContainer (TextBox), AppBarButton Menu (Share), Opening/Closing.",
			barCard(labeled, s.barStatus()),
		),
		common.Example(
			"Labels on the right with dynamic overflow and DynamicOverflowItemsChanging.",
			barCard(dynamic, s.overflowStatus()),
		),
		common.Example("Minimal closed display mode.", barCard(minimal, s.barStatus())),
	}}
}
