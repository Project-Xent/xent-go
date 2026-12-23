package navigation_view

import (
	"fmt"
	"slices"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

type page int

const (
	none page = iota
	home
	documents
	specs
	drafts
	favorites
	help
	settings
)

const settingsIndex = -2

var pageNames = [...]string{"None", "Home", "Documents", "Specs", "Drafts", "Favorites", "Help", "Settings"}

var modeNames = []string{"LeftCompact", "LeftMinimal", "Top", "Left", "Auto"}

var modeValues = []xent.NavPaneMode{
	xent.NavPaneModeLeftCompact,
	xent.NavPaneModeLeftMinimal,
	xent.NavPaneModeTop,
	xent.NavPaneModeLeft,
	xent.NavPaneModeAuto,
}

var displayNames = map[xent.NavDisplayMode]string{
	xent.NavDisplayModeMinimal:  "Minimal",
	xent.NavDisplayModeCompact:  "Compact",
	xent.NavDisplayModeExpanded: "Expanded",
}

var suggestions = []string{"Documents", "Favorites"}

type navEntry struct {
	page page
	item xent.NavItem
}

type visit struct {
	page       page
	transition xent.NavTransitionKind
}

type option int

const (
	hideSettings option = iota
	hideHeader
	hideToggle
	narrowPane
	followFocus
	optionCount
)

type selectMsg int
type backMsg struct{}
type forwardMsg struct{}
type modeMsg int
type pickSettingsMsg struct{}
type displayMsg xent.NavDisplayMode
type paneEventMsg struct{}
type expandMsg struct {
	index    int
	expanded bool
}
type optionMsg struct {
	option option
	on     bool
}

type State struct {
	history      []visit
	at           int
	wentBack     bool
	mode         int
	display      xent.NavDisplayMode
	paneEvents   int
	docsLoaded   bool
	docsExpanded bool

	options [optionCount]bool
}

func New() *State {
	return &State{
		history: []visit{{page: home, transition: xent.NavTransitionKindSuppress}},
		display: xent.NavDisplayModeCompact,
	}
}

func (s *State) entries() []navEntry {
	docs := xent.NavItem{
		Icon: "Folder", Text: "Documents", HasUnrealizedChildren: !s.docsLoaded, Expanded: s.docsExpanded,
	}
	out := []navEntry{
		{none, xent.NavItem{Kind: xent.NavKindHeader, Text: "Tools"}},
		{home, xent.NavItem{Icon: "Home", Text: "Home"}},
		{documents, docs},
	}
	if s.docsLoaded {
		out = append(out,
			navEntry{specs, xent.NavItem{Kind: xent.NavKindChild, Icon: "Document", Text: "Specs"}},
			navEntry{drafts, xent.NavItem{Kind: xent.NavKindChild, Icon: "Edit", Text: "Drafts"}},
		)
	}
	return append(out,
		navEntry{favorites, xent.NavItem{
			Icon: "Favorite", Text: "Favorites", Badge: &xent.NavBadge{Mode: xent.BadgeModeNumber, Value: 3},
		}},
		navEntry{none, xent.NavItem{Kind: xent.NavKindFooterHeader, Text: "Info"}},
		navEntry{help, xent.NavItem{
			Kind: xent.NavKindFooter, Icon: "Help", Text: "Help", Badge: &xent.NavBadge{Mode: xent.BadgeModeDot},
		}},
	)
}

func (s *State) indexOf(p page) int {
	if p == settings {
		return settingsIndex
	}
	return slices.IndexFunc(s.entries(), func(e navEntry) bool { return e.page == p })
}

func (s *State) pageAt(index int) page {
	if index == settingsIndex {
		return settings
	}
	if entries := s.entries(); index >= 0 && index < len(entries) {
		return entries[index].page
	}
	return none
}

func (s *State) current() page { return s.history[s.at].page }

func (s *State) navigate(p page) {
	if p == none || p == s.current() {
		return
	}
	transition := xent.NavTransition(s.indexOf(s.current()), s.indexOf(p), modeValues[s.mode])
	s.history = append(s.history[:s.at+1], visit{p, transition})
	s.at++
	s.wentBack = false
}

func (s *State) step(delta int) {
	next := s.at + delta
	if next < 0 || next >= len(s.history) {
		return
	}
	if delta < 0 {
		s.history[next].transition = s.history[s.at].transition
	}
	s.at = next
	s.wentBack = delta < 0
}

func (s *State) Update(msg xent.Msg) xent.Cmd {
	switch m := msg.(type) {
	case selectMsg:
		s.navigate(s.pageAt(int(m)))
	case pickSettingsMsg:
		s.navigate(settings)
	case backMsg:
		s.step(-1)
	case forwardMsg:
		s.step(1)
	case modeMsg:
		if m >= 0 && int(m) < len(modeValues) {
			s.mode = int(m)
		}
	case expandMsg:
		if s.pageAt(m.index) == documents {
			s.docsExpanded = m.expanded
			s.docsLoaded = s.docsLoaded || m.expanded
		}
	case displayMsg:
		s.display = xent.NavDisplayMode(m)
	case paneEventMsg:
		s.paneEvents++
	case optionMsg:
		s.options[m.option] = m.on
	}
	return nil
}

func (s *State) checkBox(text string, o option) xent.Element {
	return xent.CheckBox{
		Text: text, Checked: s.options[o],
		OnChange: func(on bool) xent.Msg { return optionMsg{o, on} },
	}
}

func options(s *State) xent.Element {
	return xent.Row{Gap: 12, AlignItems: xent.AlignCenter, Wrap: true, Children: xent.Elements{
		xent.ComboBox{
			Placeholder: "Pane display mode", Items: modeNames, SelectedIndex: s.mode,
			OnSelect: func(i int) xent.Msg { return modeMsg(i) },
		},
		xent.Button{Text: "Forward", Disabled: s.at+1 >= len(s.history), OnClick: forwardMsg{}},
		s.checkBox("Hide Settings", hideSettings),
		xent.Button{Text: "Select Settings", OnClick: pickSettingsMsg{}},
		s.checkBox("Hide page header outside Minimal", hideHeader),
		s.checkBox("Hide pane toggle", hideToggle),
		s.checkBox("OpenPaneLength 240", narrowPane),
		s.checkBox("SelectionFollowsFocus", followFocus),
	}}
}

func paneHeader() xent.Element {
	return xent.Row{
		Height: 48, AlignItems: xent.AlignCenter,
		Children: xent.Elements{xent.Text{Text: "Menu", FontSize: 14, NoWrap: true}},
	}
}

func body(s *State) xent.Element {
	now := s.history[s.at]
	return xent.Frame{
		Grow: 1, PageKey: int(now.page), Transition: now.transition, Back: s.wentBack,
		Content: xent.Column{Gap: 6, Padding: xent.XY(16, 12), Children: xent.Elements{
			xent.Text{Text: "Selected: " + pageNames[now.page], FontSize: 14},
			xent.Text{
				Text: fmt.Sprintf(
					"DisplayMode: %s | Pane events: %d | BackStack: %d | ForwardStack: %d",
					displayNames[s.display], s.paneEvents, s.at, len(s.history)-s.at-1,
				),
				FontSize: 12,
			},
		}},
	}
}

func preview(s *State) xent.Element {
	entries := s.entries()
	items := make([]xent.NavItem, len(entries))
	for i, e := range entries {
		items[i] = e.item
	}
	paneLength := 0.0
	if s.options[narrowPane] {
		paneLength = 240
	}
	mode := modeValues[s.mode]
	var header xent.Element
	if mode == xent.NavPaneModeTop {
		header = paneHeader()
	}
	return xent.NavigationView{
		Height: 440, Items: items, SelectedIndex: s.indexOf(s.current()), DisplayMode: mode,
		PaneTitle: "Navigation", HideSettings: s.options[hideSettings], HideHeader: s.options[hideHeader],
		HidePaneToggle: s.options[hideToggle], OpenPaneLength: paneLength, SelectionFollowsFocus: s.options[followFocus],
		BackEnabled: s.at > 0, OnBackRequested: backMsg{},
		OnExpand:  func(i int, on bool) xent.Msg { return expandMsg{i, on} },
		OnOpening: paneEventMsg{}, OnOpened: paneEventMsg{}, OnClosing: paneEventMsg{}, OnClosed: paneEventMsg{},
		OnDisplayModeChange: func(m xent.NavDisplayMode) xent.Msg { return displayMsg(m) },
		OnSelect:            func(i int) xent.Msg { return selectMsg(i) },
		PaneHeader:          header,
		PaneFooter:          xent.Text{Text: "Pane footer", FontSize: 12, Margin: xent.XY(12, 4)},
		Search:              xent.AutoSuggestBox{Placeholder: "Find a page", Items: suggestions, Icon: "Search"},
		PageHeader: xent.Text{
			Text: "Page header", FontSize: 28, FontWeight: xent.FontWeightSemiBold,
			Margin: xent.Insets{Left: 16, Top: 8, Right: 16},
		},
		ContentOverlay: xent.Text{Text: "Navigation preview", FontSize: 12, Margin: xent.XY(8, 6)},
		Content:        body(s),
	}
}

func (s *State) View() xent.Element {
	return xent.Column{Gap: 16, AlignItems: xent.AlignStretch, Children: xent.Elements{
		common.Header("NavigationView", "Try the pane modes, Back, and the built-in Settings item."),
		options(s),
		preview(s),
	}}
}
