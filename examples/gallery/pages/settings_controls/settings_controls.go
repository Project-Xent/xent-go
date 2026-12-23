package settings_controls

import (
	"fmt"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

type switchMsg struct {
	slot int
	on   bool
}
type themeMsg int
type clickMsg int
type expandMsg bool
type checkMsg bool
type resetMsg struct{}

type State struct {
	on       [5]bool
	theme    int
	clicks   [4]int
	expanded bool
	checked  bool
}

func New() *State { return &State{on: [5]bool{true, true, true, true, true}, theme: 2, expanded: true} }

func (s *State) Update(msg xent.Msg) xent.Cmd {
	switch m := msg.(type) {
	case switchMsg:
		s.on[m.slot] = m.on
	case themeMsg:
		s.theme = int(m)
	case clickMsg:
		s.clicks[m]++
	case expandMsg:
		s.expanded = bool(m)
	case checkMsg:
		s.checked = bool(m)
	case resetMsg:
		s.clicks[2], s.clicks[3], s.checked = 0, 0, false
	}
	return nil
}

func section(title string) xent.Element {
	return xent.Text{
		Text: title, FontSize: 14, FontWeight: xent.FontWeightSemiBold,
		Margin: xent.Insets{Left: 1, Top: 30, Bottom: 6},
	}
}

func (s *State) toggle(slot int) xent.Element {
	return xent.ToggleSwitch{
		Checked: s.on[slot], OnChange: func(on bool) xent.Msg { return switchMsg{slot, on} },
	}
}

func (s *State) clicked(slot int) string { return fmt.Sprintf("Clicked %d times.", s.clicks[slot]) }

func (s *State) expander() xent.Element {
	return xent.SettingsExpander{
		Header: "SettingsExpander", Icon: "\ue91b", Expanded: s.expanded,
		Description: "The header keeps its own control; the items are revealed below it.",
		OnToggle:    func(open bool) xent.Msg { return expandMsg(open) },
		Content:     xent.Button{Text: "Reset", Style: xent.ButtonStyleAccent, OnClick: resetMsg{}},
		Items: xent.Elements{
			xent.SettingsCard{
				Header: "A basic SettingsCard within a SettingsExpander", Description: s.clicked(2),
				Content: xent.Button{Text: "Button", OnClick: clickMsg(2)},
			},
			xent.SettingsCard{
				Header: "Item can be clicked too", Description: "The whole row is one button. " + s.clicked(3),
				Clickable: true, OnClick: clickMsg(3),
			},
			xent.SettingsCard{
				ContentAlignment: xent.ContentAlignmentLeft,
				Content: xent.CheckBox{
					Text: "Left-aligned content", Checked: s.checked, OnChange: func(on bool) xent.Msg { return checkMsg(on) },
				},
			},
		},
	}
}

func (s *State) View() xent.Element {
	rows := xent.Elements{
		common.Header("SettingsCard & SettingsExpander", "Rows for a settings page, with a header and a control."),
		section("Cards"),
		xent.SettingsCard{
			Header: "Toggle card", Icon: "\ue716", Description: "A card that hosts a ToggleSwitch.", Content: s.toggle(0),
		},
		xent.SettingsCard{
			Header: "App theme", Icon: "\ue799", Description: "A card that hosts a ComboBox.",
			Content: xent.ComboBox{
				Items: []string{"Light", "Dark", "Use system setting"}, SelectedIndex: s.theme,
				OnSelect: func(i int) xent.Msg { return themeMsg(i) },
			},
		},
		xent.SettingsCard{
			Header: "Clickable card", Icon: "\ue768", Description: s.clicked(0),
			Clickable: true, OnClick: clickMsg(0),
		},
		xent.SettingsCard{
			Header: "Clickable card without the action icon", Icon: "\ue72e", Description: s.clicked(1),
			Clickable: true, HideActionIcon: true, OnClick: clickMsg(1),
		},
		xent.SettingsCard{
			Header: "Disabled card", Icon: "\ue701", Description: "Its content is disabled with it.", Disabled: true,
			Content: s.toggle(1),
		},
		section("Expander"), s.expander(), section("Narrow widths"),
	}
	for i, width := range [...]float64{560, 420, 260} {
		rows = append(rows, xent.SettingsCard{
			Header: fmt.Sprintf("%.0f px wide", width), Icon: "\ue701", Width: width,
			Description: "Below 476 the content wraps; below 286 the icon hides.", Content: s.toggle(2 + i),
		})
	}
	return xent.Column{Gap: 4, AlignItems: xent.AlignStretch, Children: rows}
}
