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

type State struct {
	clicked int
}

func New() *State { return &State{clicked: -1} }

func (s *State) Update(msg xent.Msg) {
	switch m := msg.(type) {
	case clickMsg:
		s.clicked = int(m)
	}
}

func (s *State) View() xent.Child {
	status := "Click a crumb to navigate."
	if s.clicked >= 0 {
		status = fmt.Sprintf("Last clicked segment: %d", s.clicked+1)
	}
	onClick := func(i int) xent.Msg { return clickMsg(i) }
	return xent.Column().Gap(20).Items(xent.FlexAlignStretch).Children(
		common.Header(
			"BreadcrumbBar",
			"Shows the path to the current location. Every crumb posts ItemClicked.",
		),
		common.Example(
			"A four-segment breadcrumb.",
			common.Plain(xent.Breadcrumb().Items(crumbs).OnClick(onClick)),
		),
		common.Example(
			"A path with 150 segments. Open the ellipsis to scroll through the hidden folders.",
			common.Plain(xent.Breadcrumb().W(300).Items(folders).OnClick(onClick)),
		),
		xent.Text(status).Fontsize(13),
	)
}
