package listview

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

var (
	firstNames = [...]string{"Ada", "Grace", "Alan", "Edsger", "Donald", "Barbara", "John", "Ken", "Dennis", "Bjarne", "Anders", "Lin"}
	lastNames  = [...]string{"Lovelace", "Hopper", "Turing", "Dijkstra", "Knuth", "Liskov", "Backus", "Thompson", "Ritchie", "Stroustrup", "Hejlsberg", "Xu"}
	words      = [...]string{
		"layout", "measures", "every", "realized", "row", "while", "the", "rest", "of", "the", "list", "uses", "an",
		"average", "so", "scrolling", "stays", "smooth", "even", "when", "heights", "vary",
	}
	contactGroups = makeContactGroups()
	contactNames  = makeContactNames()
)

func makeContactGroups() []int {
	groups := make([]int, 26)
	for i := range groups {
		if i%9 == 8 {
			groups[i] = 0
		} else {
			groups[i] = 2 + (i*7)%11
		}
	}
	return groups
}

func contactGroup(index int) int {
	rem := index
	for i, size := range contactGroups {
		if rem < size {
			return i
		}
		rem -= size
	}
	return 25
}

func makeContactNames() []string {
	total := 0
	for _, size := range contactGroups {
		total += size
	}
	if total > 256 {
		total = 256
	}
	names := make([]string, total)
	for i := range names {
		letter := byte('A' + contactGroup(i))
		names[i] = fmt.Sprintf("%c. %s (#%d)", letter, firstNames[i%len(firstNames)], i)
	}
	return names
}

type selectMsg int
type multiMsg int

type State struct {
	sel       int
	multiLead int
}

func New() *State { return &State{sel: -1, multiLead: -1} }

func (s *State) Update(msg xent.Msg) {
	switch m := msg.(type) {
	case selectMsg:
		s.sel = int(m)
	case multiMsg:
		s.multiLead = int(m)
	}
}

func listRow(i int) xent.Child {
	first := firstNames[i%len(firstNames)]
	last := lastNames[(i/7)%len(lastNames)]
	return xent.Row().Gap(12).Children(
		xent.Text(strconv.Itoa(i)).W(64).Fontsize(12),
		xent.Text(fmt.Sprintf("%s %s", first, last)),
	)
}

func noteText(index int) string {
	nwords := 3 + (index*7)%41
	parts := make([]string, nwords)
	for i := range parts {
		parts[i] = words[(index+i*5)%len(words)]
	}
	return strings.Join(parts, " ") + "."
}

func noteRow(i int) xent.Child {
	return xent.Column().Gap(2).Py(8).Items(xent.FlexAlignStretch).Children(
		xent.Text(fmt.Sprintf("Note %d", i)).Fontweight(xent.FontWeightSemiBold),
		xent.Text(noteText(i)).Fontsize(13),
	)
}

func contactHeader(group int) xent.Child {
	return xent.Text(string(byte('A' + group)))
}

func contactRow(i int) xent.Child {
	return xent.Text(contactNames[i])
}

func (s *State) View() xent.Child {
	status := "Nothing selected yet."
	if s.sel >= 0 {
		status = fmt.Sprintf("Selected row: %d", s.sel)
	}
	multiStatus := "Selection is control-retained; the lead index posts here."
	if s.multiLead >= 0 {
		multiStatus = fmt.Sprintf("Lead selection: row %d", s.multiLead)
	}
	return xent.Column().Gap(20).Items(xent.FlexAlignStretch).Children(
		common.Header(
			"ListView",
			"A virtualized list: 100,000 rows, but only the viewport's worth of controls exist. Scrolling recycles rows in place.",
		),
		common.Example(
			"Click a row to select it.",
			xent.Column().Gap(12).Items(xent.FlexAlignStretch).Children(
				xent.List().H(420).Itemh(40).Sel(s.sel).OnSelect(func(i int) xent.Msg { return selectMsg(i) }).Items(100_000, listRow),
				xent.Text(status).Fontsize(13),
			),
		),
		common.Example(
			"SelectionMode Extended: Ctrl+click toggles, Shift+click ranges, Ctrl+A selects all. Drag from the empty area below the rows to box-select; Ctrl inverts, Shift extends.",
			xent.Column().Gap(12).Items(xent.FlexAlignStretch).Children(
				xent.List().H(600).Itemh(40).Mode(xent.ListSelModeExtended).Rectsel(true).OnSelect(func(i int) xent.Msg { return multiMsg(i) }).Items(12, listRow),
				xent.Text(multiStatus).Fontsize(13),
			),
		),
		common.Example(
			"Variable-height rows: 10,000 notes measured as they are realized; resize the window to rewrap.",
			xent.List().H(360).Sel(-1).Items(10_000, noteRow),
		),
		common.Example(
			"Grouped with sticky headers: the current group's header stays pinned until the next one pushes it out.",
			xent.List().H(360).Sel(-1).Groups(contactGroups, contactHeader).Names(contactNames).Items(0, contactRow),
		),
	)
}
