package main

import (
	"fmt"
	"os"

	"github.com/Project-Xent/xent-go"
)

type incMsg int
type resetMsg struct{}

type Counter struct {
	N int
}

func (c *Counter) Update(m xent.Msg) {
	switch m := m.(type) {
	case incMsg:
		c.N += int(m)
	case resetMsg:
		c.N = 0
	}
}

func (c *Counter) View() xent.Child {
	return xent.Column().Grow(1).Gap(16).P(32).Items(xent.FlexAlignStart).Children(
		xent.Text("Counter").Fontsize(28).Fontweight(xent.FontWeightSemiBold),
		xent.Text(fmt.Sprintf("Value: %d", c.N)).Fontsize(20),
		xent.Row().Gap(8).Items(xent.FlexAlignCenter).Children(
			xent.Button("−").W(48).OnInvoke(incMsg(-1)),
			xent.Button("+").W(48).Style(xent.ButtonStyleAccent).OnInvoke(incMsg(1)),
			xent.Button("Reset").Style(xent.ButtonStyleSubtle).OnInvoke(resetMsg{}),
		),
	)
}

var app = xent.Hot(xent.Window{Title: "xent-go counter"}, "./examples/counter", func() *Counter {
	return &Counter{}
})

func main() {
	os.Exit(app.Run())
}
