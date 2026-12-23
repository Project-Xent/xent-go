package split_view

import (
	"fmt"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

var modes = []string{"Inline", "CompactInline", "Overlay", "CompactOverlay"}

var modeValues = [4]xent.SplitViewDisplayMode{
	xent.SplitViewDisplayModeInline,
	xent.SplitViewDisplayModeCompactInline,
	xent.SplitViewDisplayModeOverlay,
	xent.SplitViewDisplayModeCompactOverlay,
}

var nav = [4]string{"People", "Globe", "Message", "Mail"}

type toggleMsg struct{}
type openMsg bool
type modeMsg int
type placeMsg bool
type openLenMsg float64
type compactLenMsg float64
type navMsg int

type scrimMsg bool
type eventMsg struct{}

type State struct {
	open       bool
	mode       int
	right      bool
	openLen    float64
	compactLen float64
	nav        int
	scrim      bool
	events     int
}

func New() *State {
	return &State{
		open:       true,
		mode:       0,
		right:      false,
		openLen:    256,
		compactLen: 48,
		nav:        -1,
	}
}

func (s *State) updateLayout(msg xent.Msg) bool {
	switch m := msg.(type) {
	case modeMsg:
		s.mode = int(m)
	case placeMsg:
		s.right = bool(m)
	case openLenMsg:
		s.openLen = float64(m)
	case compactLenMsg:
		s.compactLen = float64(m)
	default:
		return false
	}
	return true
}

func (s *State) Update(msg xent.Msg) xent.Cmd {
	if s.updateLayout(msg) {
		return nil
	}
	switch m := msg.(type) {
	case toggleMsg:
		s.open = !s.open
	case openMsg:
		s.open = bool(m)
	case navMsg:
		s.nav = int(m)
	case scrimMsg:
		s.scrim = bool(m)
	case eventMsg:
		s.events++
	}
	return nil
}

func navRow(right bool, i int) xent.Element {
	icon := xent.FontIcon{Glyph: nav[i]}
	if right {
		return xent.Row{
			Gap: 24, AlignItems: xent.AlignCenter, Padding: xent.Insets{Right: 2},
			Children: xent.Elements{
				xent.Text{Text: nav[i], Grow: 1},
				icon,
			},
		}
	}
	return xent.Row{Gap: 24, AlignItems: xent.AlignCenter, Padding: xent.Insets{Left: 2}, Children: xent.Elements{
		icon,
		xent.Text{Text: nav[i]},
	}}
}

func pane(s *State) xent.Element {
	right := s.right
	return xent.Column{
		Gap: 12, Fill: true, AlignItems: xent.AlignStretch, Padding: xent.Insets{Top: 12},
		Children: xent.Elements{
			xent.Text{
				Text: "PANE CONTENT", FontSize: 14, FontWeight: xent.FontWeightSemiBold,
				Margin: xent.Insets{Left: 60},
			},
			xent.ListView{
				Grow: 1, ItemHeight: 40, SelectedIndex: s.nav,
				OnSelect: func(i int) xent.Msg { return navMsg(i) },
				Count:    len(nav),
				Item:     func(i int) xent.Element { return navRow(right, i) },
			},
		},
	}
}

func content(s *State) xent.Element {
	label := ""
	if s.nav >= 0 && s.nav < len(nav) {
		label = fmt.Sprintf("%s Page", nav[s.nav])
	}
	return xent.Column{Gap: 12, Padding: xent.Insets{Left: 12, Top: 12}, Children: xent.Elements{
		xent.Text{Text: "SPLITVIEW CONTENT", FontSize: 14, FontWeight: xent.FontWeightSemiBold},
		xent.Text{Text: label, FontSize: 14},
	}}
}

func option(header string, control xent.Element) xent.Element {
	return xent.Column{Gap: 4, Children: xent.Elements{
		xent.Text{Text: header, FontSize: 14},
		control,
	}}
}

func options(s *State) xent.Element {
	style := xent.ButtonStyleStandard
	if s.open {
		style = xent.ButtonStyleAccent
	}
	return xent.Column{Gap: 12, AlignItems: xent.AlignStart, Children: xent.Elements{
		xent.Button{Text: "IsPaneOpen", Style: style, OnClick: toggleMsg{}},
		xent.ToggleSwitch{
			Checked: s.right, Header: "Placement", OnContent: "Right", OffContent: "Left",
			OnChange: func(b bool) xent.Msg { return placeMsg(b) },
		},
		option(
			"DisplayMode",
			xent.ComboBox{
				Width: 196, Items: modes, SelectedIndex: s.mode,
				OnSelect: func(i int) xent.Msg { return modeMsg(i) },
			},
		),
		option(
			"OpenPaneLength",
			xent.Slider{
				Width: 196, Min: 128, Max: 500, Value: s.openLen, Step: 8,
				OnChange: func(v float64) xent.Msg { return openLenMsg(v) },
			},
		),
		option(
			"CompactPaneLength",
			xent.Slider{
				Width: 196, Min: 24, Max: 128, Value: s.compactLen, Step: 8,
				OnChange: func(v float64) xent.Msg { return compactLenMsg(v) },
			},
		),
		xent.CheckBox{
			Text: "LightDismissOverlayMode: On", Checked: s.scrim,
			OnChange: func(b bool) xent.Msg { return scrimMsg(b) },
		},
		xent.Text{Text: fmt.Sprintf("Pane events: %d", s.events), FontSize: 13},
	}}
}

func (s *State) View() xent.Element {
	mode := xent.SplitViewDisplayModeInline
	if s.mode >= 0 && s.mode < len(modeValues) {
		mode = modeValues[s.mode]
	}
	overlay := xent.LightDismissOverlayAuto
	if s.scrim {
		overlay = xent.LightDismissOverlayOn
	}
	placement := xent.PanePlacementLeft
	if s.right {
		placement = xent.PanePlacementRight
	}
	return xent.Column{Gap: 20, AlignItems: xent.AlignStretch, Children: xent.Elements{
		common.Header(
			"SplitView",
			"A collapsible side pane beside main content: Inline and CompactInline push the content; Overlay and CompactOverlay float the pane over it.",
		),
		common.Example(
			"A basic SplitView.",
			xent.Row{Gap: 24, Wrap: true, Children: xent.Elements{
				xent.SplitView{
					Width: 400, Height: 300, Open: s.open,
					OnOpen:      func(b bool) xent.Msg { return openMsg(b) },
					DisplayMode: mode, PanePlacement: placement, OpenPaneLength: s.openLen,
					CompactPaneLength: s.compactLen, OverlayMode: overlay,
					OnOpening: eventMsg{}, OnOpened: eventMsg{}, OnClosing: eventMsg{}, OnClosed: eventMsg{},
					Content: content(s),
					Pane:    pane(s),
				},
				options(s),
			}},
		),
	}}
}
