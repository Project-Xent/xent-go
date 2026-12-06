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
type openLenMsg float32
type compactLenMsg float32
type navMsg int

type State struct {
	open       bool
	mode       int
	right      bool
	openLen    float32
	compactLen float32
	nav        int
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
		s.openLen = float32(m)
	case compactLenMsg:
		s.compactLen = float32(m)
	default:
		return false
	}
	return true
}

func (s *State) Update(msg xent.Msg) {
	if s.updateLayout(msg) {
		return
	}
	switch m := msg.(type) {
	case toggleMsg:
		s.open = !s.open
	case openMsg:
		s.open = bool(m)
	case navMsg:
		s.nav = int(m)
	}
}

func navRow(right bool, i int) xent.Child {
	icon := xent.Fonticon(nav[i])
	if right {
		return xent.Row().Gap(24).Items(xent.FlexAlignCenter).Pr(2).Children(xent.Text(nav[i]).Grow(1), icon)
	}
	return xent.Row().Gap(24).Items(xent.FlexAlignCenter).Pl(2).Children(icon, xent.Text(nav[i]))
}

func pane(s *State) xent.Child {
	right := s.right
	return xent.Column().Gap(12).Fill(true).Items(xent.FlexAlignStretch).Pt(12).Children(
		xent.Text("PANE CONTENT").Fontsize(14).Fontweight(xent.FontWeightSemiBold).Ml(60),
		xent.List().
			Grow(1).
			Itemh(40).
			Sel(s.nav).
			OnSelect(func(i int) xent.Msg { return navMsg(i) }).
			Items(len(nav), func(i int) xent.Child { return navRow(right, i) }),
	)
}

func content(s *State) xent.Child {
	label := ""
	if s.nav >= 0 && s.nav < len(nav) {
		label = fmt.Sprintf("%s Page", nav[s.nav])
	}
	return xent.Column().Gap(12).Pl(12).Pt(12).Children(
		xent.Text("SPLITVIEW CONTENT").Fontsize(14).Fontweight(xent.FontWeightSemiBold),
		xent.Text(label).Fontsize(14),
	)
}

func option(header string, control xent.Child) xent.Child {
	return xent.Column().Gap(4).Children(xent.Text(header).Fontsize(14), control)
}

func options(s *State) xent.Child {
	style := xent.ButtonStyleStandard
	if s.open {
		style = xent.ButtonStyleAccent
	}
	placeText := "Left"
	if s.right {
		placeText = "Right"
	}
	return xent.Column().Gap(12).Items(xent.FlexAlignStart).Children(
		xent.Button("IsPaneOpen").Style(style).OnInvoke(toggleMsg{}),
		option(
			"Placement",
			xent.Row().Gap(12).Items(xent.FlexAlignCenter).Children(
				xent.Toggleswitch().Checked(s.right).OnChange(func(b bool) xent.Msg { return placeMsg(b) }),
				xent.Text(placeText),
			),
		),
		option(
			"DisplayMode",
			xent.Combo("").W(196).Items(modes).Sel(s.mode).OnSelect(func(i int) xent.Msg { return modeMsg(i) }),
		),
		option(
			"OpenPaneLength",
			xent.Slider().W(196).Min(128).Max(500).Value(s.openLen).Step(8).OnChange(func(v float32) xent.Msg { return openLenMsg(v) }),
		),
		option(
			"CompactPaneLength",
			xent.Slider().W(196).Min(24).Max(128).Value(s.compactLen).Step(8).OnChange(func(v float32) xent.Msg { return compactLenMsg(v) }),
		),
	)
}

func (s *State) View() xent.Child {
	mode := xent.SplitViewDisplayModeInline
	if s.mode >= 0 && s.mode < len(modeValues) {
		mode = modeValues[s.mode]
	}
	placement := xent.SplitViewPanePlacementLeft
	if s.right {
		placement = xent.SplitViewPanePlacementRight
	}
	return xent.Column().Gap(20).Items(xent.FlexAlignStretch).Children(
		common.Header(
			"SplitView",
			"A collapsible side pane beside main content: Inline and CompactInline push the content; Overlay and CompactOverlay float the pane over it.",
		),
		common.Example(
			"A basic SplitView.",
			xent.Row().Gap(24).Wrap(xent.FlexWrapWrap).Children(
				xent.Splitview().
					W(400).
					H(300).
					Open(s.open).
					OnOpen(func(b bool) xent.Msg { return openMsg(b) }).
					Display(mode).
					Placement(placement).
					Openlen(s.openLen).
					Compactlen(s.compactLen).
					Children(
						xent.Splitbody().Child(content(s)),
						xent.Splitpane().Child(pane(s)),
					),
				options(s),
			),
		),
	)
}
