package main

import (
	"context"
	"fmt"
	"log"

	"github.com/Project-Xent/xent-go"
)

type (
	add   int
	reset struct{}
)

type Counter struct {
	N int
}

func (c *Counter) Update(msg xent.Msg) xent.Cmd {
	switch msg := msg.(type) {
	case add:
		c.N += int(msg)
	case reset:
		c.N = 0
	}
	return nil
}

func (c *Counter) View() xent.Element {
	return xent.Column{
		Grow: 1, Gap: 16, Padding: xent.All(32), AlignItems: xent.AlignStart,
		Children: xent.Elements{
			xent.Text{Text: "Counter", FontSize: 28, FontWeight: xent.FontWeightSemiBold},
			xent.Text{Text: fmt.Sprintf("Value: %d", c.N), FontSize: 20},
			xent.Row{Gap: 8, AlignItems: xent.AlignCenter, Children: xent.Elements{
				xent.Button{Text: "−", Width: 48, OnClick: add(-1)},
				xent.Button{Text: "+", Width: 48, Style: xent.ButtonStyleAccent, OnClick: add(1)},
				xent.Button{Text: "Reset", Style: xent.ButtonStyleSubtle, OnClick: reset{}},
			}},
		},
	}
}

func main() {
	app := &xent.App{Title: "xent-go counter", Model: &Counter{}}
	if err := app.Run(context.Background()); err != nil {
		log.Fatal(err)
	}
}
