package navigation_view

import (
	"fmt"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

const (
	settingsIndex = -2
	homeIndex     = 1
)

var modeNames = []string{"LeftCompact", "LeftMinimal", "Top", "Left", "Auto"}

var modeValues = []xent.NavPaneMode{
	xent.NavPaneModeLeftCompact,
	xent.NavPaneModeLeftMinimal,
	xent.NavPaneModeTop,
	xent.NavPaneModeLeft,
	xent.NavPaneModeAuto,
}

var demoItems = []xent.NavItem{
	{Kind: xent.NavKindHeader, Label: "Tools"},
	{Kind: xent.NavKindItem, Icon: "Home", Label: "Home"},
	{Kind: xent.NavKindItem, Icon: "Folder", Label: "Documents"},
	{Kind: xent.NavKindItem, Icon: "Favorite", Label: "Favorites"},
	{Kind: xent.NavKindFooterHeader, Label: "Info"},
	{Kind: xent.NavKindFooter, Icon: "Help", Label: "Help"},
}

var suggestions = []string{"Documents", "Favorites"}

type selectMsg int
type backMsg struct{}
type hideSettingsMsg bool
type modeMsg int
type pickSettingsMsg struct{}
type hideHeaderMsg bool

type State struct {
	sel          int
	hideSettings bool
	mode         int
	hideHeader   bool
}

func New() *State { return &State{sel: homeIndex} }

func setMode(s *State, i int) {
	if i >= 0 && i < len(modeValues) {
		s.mode = i
	}
}

func (s *State) Update(msg xent.Msg) {
	switch m := msg.(type) {
	case selectMsg:
		s.sel = int(m)
	case backMsg:
		s.sel = homeIndex
	case hideSettingsMsg:
		s.hideSettings = bool(m)
	case modeMsg:
		setMode(s, int(m))
	case pickSettingsMsg:
		s.sel = settingsIndex
	case hideHeaderMsg:
		s.hideHeader = bool(m)
	}
}

func title(sel int) string {
	if sel == settingsIndex {
		return "Settings"
	}
	if sel >= 0 && sel < len(demoItems) && demoItems[sel].Label != "" {
		return demoItems[sel].Label
	}
	return "None"
}

func options(s *State) xent.Child {
	return xent.Row().Gap(12).Items(xent.FlexAlignCenter).Wrap(xent.FlexWrapWrap).Children(
		xent.Combo("Pane display mode").Items(modeNames).Sel(s.mode).OnSelect(func(i int) xent.Msg { return modeMsg(i) }),
		xent.Checkbox("Hide Settings").Checked(s.hideSettings).OnChange(func(v bool) xent.Msg { return hideSettingsMsg(v) }),
		xent.Button("Select Settings").OnInvoke(pickSettingsMsg{}),
		xent.Checkbox("Hide page header outside Minimal").Checked(s.hideHeader).OnChange(func(v bool) xent.Msg { return hideHeaderMsg(v) }),
	)
}

func paneHeader() xent.Child {
	return xent.Navslot().Slot(xent.NavSlotHeader).Child(
		xent.Row().H(48).Items(xent.FlexAlignCenter).Child(xent.Text("Menu").Fontsize(14).Textwrap(false)),
	)
}

func preview(s *State) xent.Child {
	mode := modeValues[s.mode]
	var header xent.Child
	if mode == xent.NavPaneModeTop {
		header = paneHeader()
	}
	return xent.Nav().
		H(440).
		Items(demoItems).
		Sel(s.sel).
		Display(mode).
		PaneTitle("Navigation").
		SettingsVisible(!s.hideSettings).
		AlwaysShowHeader(!s.hideHeader).
		BackEnabled(s.sel != homeIndex).
		OnBackrequested(backMsg{}).
		OnSelect(func(i int) xent.Msg { return selectMsg(i) }).
		Children(
			header,
			xent.Navslot().Slot(xent.NavSlotSearch).Child(xent.Suggest("Find a page").Items(suggestions).Icon("Search")),
			xent.Navslot().Slot(xent.NavSlotPageHeader).Child(
				xent.Text("Page header").Fontsize(28).Fontweight(xent.FontWeightSemiBold).Margin(16, 8, 16, 0),
			),
			xent.Navslot().Slot(xent.NavSlotContentOverlay).Child(
				xent.Text("Navigation preview").Fontsize(12).Margin(8, 6, 8, 6),
			),
			xent.Column().Padding(16, 12, 16, 12).Child(
				xent.Text(fmt.Sprintf("Selected: %s", title(s.sel))).Fontsize(14),
			),
		)
}

func (s *State) View() xent.Child {
	return xent.Column().Gap(16).Items(xent.FlexAlignStretch).Children(
		common.Header("NavigationView", "Try the pane modes, Back, and the built-in Settings item."),
		options(s),
		preview(s),
	)
}
