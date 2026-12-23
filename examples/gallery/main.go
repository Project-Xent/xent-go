package main

import (
	"context"
	"log"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
	"github.com/Project-Xent/xent-go/examples/gallery/pages"
	"github.com/Project-Xent/xent-go/examples/gallery/pages/home"
	"github.com/Project-Xent/xent-go/examples/gallery/pages/settings"
)

type (
	navMsg         int
	searchTextMsg  string
	searchQueryMsg string
	rtlMsg         bool
	topNavMsg      bool
	pageMsg        struct {
		page common.Page
		msg  xent.Msg
	}
)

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
		if page, ok := g.pages.Get(g.page).(interface{ Leave() }); ok {
			page.Leave()
		}
		g.prev = g.page
		g.page = p
	}
}

func inPage(p common.Page) func(xent.Msg) xent.Msg {
	return func(msg xent.Msg) xent.Msg { return pageMsg{p, msg} }
}

func (g *Gallery) Update(msg xent.Msg) xent.Cmd {
	switch m := msg.(type) {
	case navMsg:
		g.goPage(common.Entries[m].Page)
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
		if page := g.pages.Get(m.page); page != nil {
			return xent.MapCmd(page.Update(m.msg), inPage(m.page))
		}
	}
	return nil
}

func (g *Gallery) pageView() xent.Element {
	switch g.page {
	case common.PageHome:
		return home.View()
	case common.PageSettings:
		return settings.View(
			g.rtl,
			g.topNav,
			func(v bool) xent.Msg { return rtlMsg(v) },
			func(v bool) xent.Msg { return topNavMsg(v) },
		)
	}
	if page := g.pages.Get(g.page); page != nil {
		return xent.Map(page.View(), inPage(g.page))
	}
	return common.Category(g.page)
}

func (g *Gallery) View() xent.Element {
	mode := xent.NavPaneModeAuto
	if g.topNav {
		mode = xent.NavPaneModeTop
	}
	flow := xent.FlowDirectionLTR
	if g.rtl {
		flow = xent.FlowDirectionRTL
	}
	return xent.Column{Grow: 1, AlignItems: xent.AlignStretch, FlowDirection: flow, Children: xent.Elements{
		xent.NavigationView{
			Items: g.navItems, SelectedIndex: int(g.page),
			OnSelect:    func(i int) xent.Msg { return navMsg(i) },
			DisplayMode: mode, WindowTitleBar: xent.NavTitleBarTall, AppTitle: "FluXent Gallery",
			BackButton: xent.NavBackButtonCollapsed, HideSettings: true, Grow: 1,
			Search: xent.AutoSuggestBox{
				Placeholder: "Search controls", Icon: "Search", Text: g.query,
				Items:    common.Search(g.query),
				OnChange: func(s string) xent.Msg { return searchTextMsg(s) },
				OnQuery:  func(s string, _ int) xent.Msg { return searchQueryMsg(s) },
			},
			Content: xent.Frame{
				Key: "page-frame", Grow: 1, PageKey: int(g.page) + 1,
				Transition: xent.NavTransition(int(g.prev), int(g.page), mode),
				Content: xent.ScrollViewer{
					Key: int(g.page), Grow: 1, AlignItems: xent.AlignStretch,
					Content: xent.Column{
						Padding: xent.XY(36, 28), AlignItems: xent.AlignStretch, Fill: true,
						Children: xent.Elements{g.pageView()},
					},
				},
			},
		},
	}}
}

func main() {
	saved := common.BackdropLoad()
	app := &xent.App{
		Title:    "FluXent Gallery (Go)",
		Width:    1100,
		Height:   760,
		Backdrop: common.BackdropFromIndex(saved),
		Model: &Gallery{
			pages:    pages.New(saved),
			navItems: common.NavItems(),
		},
	}
	if err := app.Run(context.Background()); err != nil {
		log.Fatal(err)
	}
}
