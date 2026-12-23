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
type rangesMsg struct {
	ranges []xent.SelRange
	lead   int
}
type presetMsg bool

type State struct {
	sel         int
	multiLead   int
	multiRanges []xent.SelRange
}

func New() *State { return &State{sel: -1, multiLead: -1} }

func (s *State) Update(msg xent.Msg) xent.Cmd {
	switch m := msg.(type) {
	case selectMsg:
		s.sel = int(m)
	case multiMsg:
		s.multiLead = int(m)
	case rangesMsg:
		s.multiRanges = m.ranges
		s.multiLead = m.lead
	case presetMsg:
		if bool(m) {
			s.multiRanges = []xent.SelRange{{First: 1, Last: 3}, {First: 6, Last: 7}}
			s.multiLead = 6
		} else {
			s.multiRanges = nil
			s.multiLead = -1
		}
	}
	return nil
}

func listRow(i int) xent.Element {
	first := firstNames[i%len(firstNames)]
	last := lastNames[(i/7)%len(lastNames)]
	return xent.Row{Gap: 12, Children: xent.Elements{
		xent.Text{Text: strconv.Itoa(i), Width: 64, FontSize: 12},
		xent.Text{Text: fmt.Sprintf("%s %s", first, last)},
	}}
}

func noteText(index int) string {
	nwords := 3 + (index*7)%41
	parts := make([]string, nwords)
	for i := range parts {
		parts[i] = words[(index+i*5)%len(words)]
	}
	return strings.Join(parts, " ") + "."
}

func noteRow(i int) xent.Element {
	return xent.Column{Gap: 2, AlignItems: xent.AlignStretch, Padding: xent.XY(0, 8), Children: xent.Elements{
		xent.Text{Text: fmt.Sprintf("Note %d", i), FontWeight: xent.FontWeightSemiBold},
		xent.Text{Text: noteText(i), FontSize: 13},
	}}
}

func contactHeader(group int) xent.Element {
	return xent.Text{Text: string(byte('A' + group))}
}

func contactRow(i int) xent.Element {
	return xent.Text{Text: contactNames[i]}
}

func (s *State) View() xent.Element {
	status := "Nothing selected yet."
	if s.sel >= 0 {
		status = fmt.Sprintf("Selected row: %d", s.sel)
	}
	multiStatus := "Selection is control-retained; drag or click rows to read intervals."
	if len(s.multiRanges) > 0 {
		parts := make([]string, len(s.multiRanges))
		for i, r := range s.multiRanges {
			if r.First == r.Last {
				parts[i] = strconv.Itoa(int(r.First))
			} else {
				parts[i] = fmt.Sprintf("%d..%d", r.First, r.Last)
			}
		}
		multiStatus = fmt.Sprintf(
			"Lead: %d | Selected: %d | Ranges: [%s] | contains(2): %v",
			s.multiLead, xent.SelectionCount(s.multiRanges), strings.Join(parts, ", "), xent.SelectionContains(s.multiRanges, 2),
		)
	} else if s.multiLead >= 0 {
		multiStatus = fmt.Sprintf("Lead: row %d | Selected: 0", s.multiLead)
	}
	return xent.Column{Gap: 20, AlignItems: xent.AlignStretch, Children: xent.Elements{
		common.Header(
			"ListView",
			"A virtualized list: 100,000 rows, but only the viewport's worth of controls exist. Scrolling recycles rows in place.",
		),
		common.Example(
			"Click a row to select it.",
			xent.Column{Gap: 12, AlignItems: xent.AlignStretch, Children: xent.Elements{
				xent.ListView{
					Height: 420, ItemHeight: 40, SelectedIndex: s.sel,
					OnSelect: func(i int) xent.Msg { return selectMsg(i) },
					Count:    100_000, Item: listRow,
				},
				xent.Text{Text: status, FontSize: 13},
			}},
		),
		common.Example(
			"SelectionMode Extended: Ctrl+click toggles, Shift+click ranges, Ctrl+A selects all. Drag from the empty area below the rows to box-select; Ctrl inverts, Shift extends.",
			xent.Column{Gap: 12, AlignItems: xent.AlignStretch, Children: xent.Elements{
				xent.ListView{
					Height: 600, ItemHeight: 40, SelectionMode: xent.SelectionModeExtended,
					RectangleSelection: true, SelectedRanges: s.multiRanges,
					OnSelect:       func(i int) xent.Msg { return multiMsg(i) },
					OnSelectRanges: func(rs []xent.SelRange, lead int) xent.Msg { return rangesMsg{rs, lead} },
					Count:          12, Item: listRow,
				},
				xent.Row{Gap: 8, Children: xent.Elements{
					xent.Button{Text: "Select [1..3, 6..7]", OnClick: presetMsg(true)},
					xent.Button{Text: "Clear selection", OnClick: presetMsg(false)},
				}},
				xent.Text{Text: multiStatus, FontSize: 13},
			}},
		),
		common.Example(
			"Variable-height rows: 10,000 notes measured as they are realized; resize the window to rewrap.",
			xent.ListView{Height: 360, SelectedIndex: -1, Count: 10_000, Item: noteRow},
		),
		common.Example(
			"Grouped with sticky headers: the current group's header stays pinned until the next one pushes it out.",
			xent.ListView{
				Height: 360, SelectedIndex: -1, Groups: contactGroups, GroupHeader: contactHeader,
				Names: contactNames, Count: 0, Item: contactRow,
			},
		),
		common.Example(
			"Multi-select without check boxes (NoMultiCheckBox).",
			xent.ListView{
				Height: 160, ItemHeight: 36, SelectionMode: xent.SelectionModeMultiple, NoMultiCheckBox: true,
				Count: 6, Item: listRow,
			},
		),
	}}
}
