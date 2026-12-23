package main

import (
	"context"
	"fmt"
	"log"

	"github.com/Project-Xent/xent-go"
)

type (
	openPage   int
	openTab    int
	fruitTyped string
	changed    int
)

type Nav struct {
	Page  int
	Tab   int
	Fruit string
	Count int
}

var titles = []string{"Home", "Library", "", "About"}

func stepper(count int) xent.Element {
	return xent.Row{Gap: 8, AlignItems: xent.AlignCenter, Children: xent.Elements{
		xent.Button{Text: "−", Width: 40, OnClick: -1},
		xent.Text{Text: fmt.Sprint(count), Width: 40},
		xent.Button{Text: "+", Width: 40, Style: xent.ButtonStyleAccent, OnClick: 1},
	}}
}

func (n *Nav) Update(msg xent.Msg) xent.Cmd {
	switch msg := msg.(type) {
	case openPage:
		n.Page = int(msg)
	case openTab:
		n.Tab = int(msg)
	case fruitTyped:
		n.Fruit = string(msg)
	case changed:
		n.Count += int(msg)
	}
	return nil
}

func (n *Nav) View() xent.Element {
	title := ""
	if n.Page >= 0 && n.Page < len(titles) {
		title = titles[n.Page]
	}
	return xent.NavigationView{
		Items: []xent.NavItem{
			{Text: "Home", Icon: "Home"},
			{Text: "Library", Icon: "List"},
			{Kind: xent.NavKindSeparator},
			{Kind: xent.NavKindFooter, Text: "About", Icon: "Help"},
		},
		AppTitle: "xent-go navigation", WindowTitleBar: xent.NavTitleBarTall,
		SelectedIndex: n.Page, Grow: 1,
		OnSelect: func(i int) xent.Msg { return openPage(i) },
		Content: xent.Column{Grow: 1, Gap: 16, Padding: xent.XY(36, 28), Children: xent.Elements{
			xent.Text{Text: title, FontSize: 28, FontWeight: xent.FontWeightSemiBold},
			xent.SelectorBar{
				Items: []xent.SelectorItem{
					{Text: "List", Icon: "List"},
					{Text: "Grid", Icon: "Edit"},
					{Text: "Disabled", Disabled: true},
				},
				SelectedIndex: n.Tab,
				OnSelect:      func(i int) xent.Msg { return openTab(i) },
			},
			xent.AutoSuggestBox{
				Placeholder: "Fruit", Width: 280, Text: n.Fruit,
				Items:    []string{"apple", "banana", "cherry"},
				OnChange: func(s string) xent.Msg { return fruitTyped(s) },
			},
			xent.Map(stepper(n.Count), func(delta int) xent.Msg { return changed(delta) }),
			xent.Memo{Key: "footer", Build: func() xent.Element {
				return xent.Text{Text: "Built with xent-go", FontSize: 12}
			}},
		}},
	}
}

func main() {
	app := &xent.App{Title: "xent-go navigation", Model: &Nav{}}
	if err := app.Run(context.Background()); err != nil {
		log.Fatal(err)
	}
}
