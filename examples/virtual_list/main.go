package main

import (
	"context"
	"fmt"
	"log"

	"github.com/Project-Xent/xent-go"
)

type selected int

type Rows struct {
	Selected int
}

func (r *Rows) Update(msg xent.Msg) xent.Cmd {
	if msg, ok := msg.(selected); ok {
		r.Selected = int(msg)
	}
	return nil
}

func (r *Rows) View() xent.Element {
	status := "Nothing selected yet."
	if r.Selected >= 0 {
		status = fmt.Sprintf("Selected row: %d", r.Selected)
	}
	return xent.Column{Grow: 1, Gap: 12, Padding: xent.All(32), Children: xent.Elements{
		xent.Text{Text: "100,000 rows", FontSize: 28, FontWeight: xent.FontWeightSemiBold},
		xent.Text{Text: status},
		xent.ListView{
			Grow: 1, ItemHeight: 40, SelectionMode: xent.SelectionModeSingle,
			SelectedIndex: r.Selected,
			OnSelect:      func(i int) xent.Msg { return selected(i) },
			Count:         100_000,
			Item:          row,
		},
	}}
}

func row(i int) xent.Element {
	return xent.Row{Gap: 12, AlignItems: xent.AlignCenter, Children: xent.Elements{
		xent.Text{Text: fmt.Sprint(i), Width: 72, FontSize: 12},
		xent.Text{Text: fmt.Sprintf("Item number %d", i), FontSize: 14},
	}}
}

func main() {
	app := &xent.App{Title: "xent-go virtual list", Model: &Rows{Selected: -1}}
	if err := app.Run(context.Background()); err != nil {
		log.Fatal(err)
	}
}
