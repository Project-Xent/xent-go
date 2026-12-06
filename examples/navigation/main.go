package main

import (
	"fmt"
	"os"

	"github.com/Project-Xent/xent-go"
)

type pageMsg int
type viewMsg int
type fruitMsg string
type countMsg int

type Nav struct {
	page  int
	view  int
	fruit string
	count int
}

var titles = []string{"Home", "Library", "", "About"}

func counterBar(count int) xent.Child {
	return xent.Row().Gap(8).Items(xent.FlexAlignCenter).Children(
		xent.Button("−").W(40).OnInvoke(-1),
		xent.Text(fmt.Sprintf("%d", count)).W(40),
		xent.Button("+").W(40).Style(xent.ButtonStyleAccent).OnInvoke(1),
	)
}

func (n *Nav) Update(m xent.Msg) {
	switch m := m.(type) {
	case pageMsg:
		n.page = int(m)
	case viewMsg:
		n.view = int(m)
	case fruitMsg:
		n.fruit = string(m)
	case countMsg:
		n.count += int(m)
	}
}

func (n *Nav) View() xent.Child {
	title := ""
	if n.page >= 0 && n.page < len(titles) {
		title = titles[n.page]
	}
	page := xent.Column().Grow(1).Gap(16).Px(36).Py(28).Children(
		xent.Text(title).Fontsize(28).Fontweight(xent.FontWeightSemiBold),
		xent.Selector().Items([]xent.SelectorItem{
			{Icon: "List", Text: "List"},
			{Icon: "Edit", Text: "Grid"},
			{Text: "Disabled", Disabled: true},
		}).Sel(n.view).OnSelect(func(i int) xent.Msg {
			return viewMsg(i)
		}),
		xent.Suggest("Fruit").Focus(0).W(280).Text(n.fruit).Items([]string{"apple", "banana", "cherry"}).OnChange(func(t string) xent.Msg {
			return fruitMsg(t)
		}),
		xent.Map(func(delta xent.Msg) xent.Msg {
			return countMsg(delta.(int))
		}, func() xent.Child {
			return counterBar(n.count)
		}),
		xent.Static("footer", func() xent.Child {
			return xent.Text("Built with xent-go").Fontsize(12)
		}),
	)
	return xent.Nav().Items([]xent.NavItem{
		{Kind: xent.NavKindItem, Icon: "Home", Label: "Home"},
		{Kind: xent.NavKindItem, Icon: "List", Label: "Library"},
		{Kind: xent.NavKindSeparator},
		{Kind: xent.NavKindFooter, Icon: "Help", Label: "About"},
	}).WindowTitlebar(xent.NavTitleBarTall).AppTitle("xent-go navigation").Sel(n.page).Grow(1).OnSelect(func(i int) xent.Msg {
		return pageMsg(i)
	}).Child(page)
}

func main() {
	os.Exit(xent.Run(xent.Window{Title: "xent-go navigation"}, &Nav{}))
}
