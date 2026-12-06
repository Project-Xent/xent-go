package main

import (
	"os"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
	"github.com/Project-Xent/xent-go/examples/gallery/pages"
	"github.com/Project-Xent/xent-go/examples/gallery/pages/home"
	"github.com/Project-Xent/xent-go/examples/gallery/pages/settings"
)

type navMsg int
type searchTextMsg string
type searchQueryMsg string
type rtlMsg bool
type topNavMsg bool

type pageMsg struct {
	page common.Page
	msg  xent.Msg
}

type Gallery struct {
	page     common.Page
	prev     common.Page
	query    string
	rtl      bool
	topNav   bool
	pages    *pages.Registry
	navItems []xent.NavItem
}

func (g *Gallery) goPage(p common.Page) {
	if p != g.page {
		g.prev = g.page
		g.page = p
	}
}

func (g *Gallery) Update(raw xent.Msg) {
	switch m := raw.(type) {
	case navMsg:
		g.goPage(common.Entries[int(m)].Page)
	case searchTextMsg:
		g.query = string(m)
	case searchQueryMsg:
		if p, ok := common.Find(string(m)); ok {
			g.goPage(p)
			g.query = ""
		}
	case rtlMsg:
		g.rtl = bool(m)
	case topNavMsg:
		g.topNav = bool(m)
	case pageMsg:
		if app := g.pages.Get(m.page); app != nil {
			app.Update(m.msg)
		}
	}
}

func (g *Gallery) pageView() xent.Child {
	if common.IsCategory(g.page) {
		return common.Category(g.page)
	}
	if g.page == common.PageSettings {
		return settings.View(
			g.rtl,
			g.topNav,
			func(v bool) xent.Msg { return rtlMsg(v) },
			func(v bool) xent.Msg { return topNavMsg(v) },
		)
	}
	if g.page == common.PageHome {
		return home.View()
	}
	if app := g.pages.Get(g.page); app != nil {
		p := g.page
		return xent.Map(func(m xent.Msg) xent.Msg {
			return pageMsg{page: p, msg: m}
		}, app.View)
	}
	return common.Category(g.page)
}

func (g *Gallery) searchSlot() xent.Child {
	return xent.Navslot().Key("control-search").Slot(xent.NavSlotSearch).Child(
		xent.Suggest("Search controls").
			Text(g.query).
			Items(common.Search(g.query)).
			Icon("Search").
			OnChange(func(t string) xent.Msg { return searchTextMsg(t) }).
			OnQuery(func(t string, _ int) xent.Msg { return searchQueryMsg(t) }),
	)
}

func (g *Gallery) View() xent.Child {
	mode := xent.NavPaneModeAuto
	if g.topNav {
		mode = xent.NavPaneModeTop
	}
	transition := xent.NavTransition(int(g.prev), int(g.page), mode)
	page := xent.Scroll().Key(int(g.page)).Grow(1).Fill(true).Items(xent.FlexAlignStretch).Child(
		xent.Column().Px(36).Py(28).Items(xent.FlexAlignStretch).Fill(true).Child(g.pageView()),
	)
	body := xent.Frame().Key("page-frame").Grow(1).Transition(transition).PageKey(int(g.page) + 1).Child(page)
	shell := xent.Nav().
		Items(g.navItems).
		Sel(int(g.page)).
		Display(mode).
		WindowTitlebar(xent.NavTitleBarTall).
		BackButton(xent.NavBackButtonCollapsed).
		AppTitle("FluXent Gallery").
		SettingsVisible(false).
		Grow(1).
		OnSelect(func(i int) xent.Msg { return navMsg(i) }).
		Children(g.searchSlot(), body)
	flow := xent.DirectionLtr
	if g.rtl {
		flow = xent.DirectionRtl
	}
	return xent.Column().Grow(1).Items(xent.FlexAlignStretch).Flow(flow).Child(shell)
}

func main() {
	saved := common.BackdropLoad()
	app := &Gallery{
		page:     common.PageHome,
		prev:     common.PageHome,
		pages:    pages.New(saved),
		navItems: common.NavItems(),
	}
	win := xent.Window{
		Title:    "FluXent Gallery (Go)",
		Width:    1100,
		Height:   760,
		Backdrop: common.BackdropFromIndex(saved),
	}
	os.Exit(xent.Run(win, app))
}
