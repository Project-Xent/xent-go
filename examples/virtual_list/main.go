package main

import (
	"fmt"
	"os"

	"github.com/Project-Xent/xent-go"
)

type selectMsg int

type Rows struct {
	Selected int
}

func (r *Rows) Update(m xent.Msg) {
	if s, ok := m.(selectMsg); ok {
		r.Selected = int(s)
	}
}

func (r *Rows) View() xent.Child {
	status := "Nothing selected yet."
	if r.Selected >= 0 {
		status = fmt.Sprintf("Selected row: %d", r.Selected)
	}
	return xent.Column().Grow(1).Gap(12).P(32).Children(
		xent.Text("100,000 rows").Fontsize(28).Fontweight(xent.FontWeightSemiBold),
		xent.Text(status),
		xent.List().Grow(1).Itemh(40).Mode(xent.ListSelModeSingle).Sel(r.Selected).OnSelect(func(i int) xent.Msg {
			return selectMsg(i)
		}).Items(100_000, func(i int) xent.Child {
			return xent.Row().Gap(12).Items(xent.FlexAlignCenter).Children(
				xent.Text(fmt.Sprintf("%d", i)).W(72).Fontsize(12),
				xent.Text(fmt.Sprintf("Item number %d", i)).Fontsize(14),
			)
		}),
	)
}

func main() {
	os.Exit(xent.Run(xent.Window{Title: "xent-go virtual list"}, &Rows{Selected: -1}))
}
