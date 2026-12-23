package breadcrumb

import (
	"fmt"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

var crumbs = []string{"Home", "Documents", "Projects", "FluXent"}
var folders = makeFolders()

func makeFolders() []string {
	out := make([]string, 150)
	for i := range out {
		out[i] = fmt.Sprintf("Folder %d", i+1)
	}
	return out
}

type clickMsg int
type deepMsg int

type State struct {
	clicked int
	deep    int
}

func New() *State { return &State{clicked: -1, deep: -1} }

func (s *State) Update(msg xent.Msg) xent.Cmd {
	switch m := msg.(type) {
	case clickMsg:
		s.clicked = int(m)
	case deepMsg:
		s.deep = int(m)
	}
	return nil
}

func crumbText(items []string, clicked int) string {
	if clicked >= 0 {
		return "Clicked: " + items[clicked]
	}
	return "Click a crumb to navigate."
}

func (s *State) View() xent.Element {
	return xent.Column{Gap: 20, AlignItems: xent.AlignStretch, Children: xent.Elements{
		common.Header(
			"BreadcrumbBar",
			"Shows the path to the current location. Every crumb posts ItemClicked.",
		),
		common.Example(
			"A four-segment breadcrumb.",
			common.Demo(
				xent.Elements{xent.BreadcrumbBar{Items: crumbs, OnClick: func(i int) xent.Msg { return clickMsg(i) }}},
				crumbText(crumbs, s.clicked),
			),
		),
		common.Example(
			"A path with 150 segments. Open the ellipsis to scroll through the hidden folders.",
			common.Demo(
				xent.Elements{
					xent.BreadcrumbBar{Width: 300, Items: folders, OnClick: func(i int) xent.Msg { return deepMsg(i) }},
				},
				crumbText(folders, s.deep),
			),
		),
	}}
}
