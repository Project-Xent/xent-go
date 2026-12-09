package details

import (
	"cmp"
	"fmt"
	"math"
	"slices"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

const (
	cols            = 4
	cellPad float32 = 8
)

var headers = [cols]string{"Name", "Date modified", "Type", "Size"}

type row struct {
	cells [cols]string
	size  int64
}

var data = []row{
	{cells: [cols]string{"Assets", "2026/10/02 14:21", "File folder", ""}, size: -1},
	{cells: [cols]string{"Builds", "2026/11/12 09:03", "File folder", ""}, size: -1},
	{cells: [cols]string{"design-notes.md", "2026/11/14 22:47", "Markdown Source", "18 KB"}, size: 18},
	{cells: [cols]string{"gallery.png", "2026/09/30 11:15", "PNG File", "412 KB"}, size: 412},
	{cells: [cols]string{"installer.exe", "2026/11/15 08:30", "Application", "818 KB"}, size: 818},
	{cells: [cols]string{"LICENSE", "2026/08/14 10:00", "File", "1 KB"}, size: 1},
	{cells: [cols]string{"notes.txt", "2026/07/21 16:42", "Text Document", "3 KB"}, size: 3},
	{cells: [cols]string{"palette.json", "2026/10/18 13:05", "JSON Source File", "6 KB"}, size: 6},
	{cells: [cols]string{"release.zip", "2026/11/14 23:59", "Compressed Folder", "1,154 KB"}, size: 1154},
	{cells: [cols]string{"roadmap.docx", "2026/06/02 09:12", "Microsoft Word Doc", "54 KB"}, size: 54},
	{cells: [cols]string{"screenshot-2.png", "2026/11/01 20:40", "PNG File", "980 KB"}, size: 980},
	{cells: [cols]string{"theme.xaml", "2026/05/11 18:27", "XAML File", "22 KB"}, size: 22},
}

type sortMsg int

type resizeMsg struct {
	col   int
	width float32
}

type fitMsg int

type reorderMsg struct {
	col int
	to  int
}

type scrollMsg float32

type ctxMsg struct {
	act  string
	name string
}

type State struct {
	sort    int
	desc    bool
	order   [cols]int
	widths  [cols]float32
	scrollX float32
	ctxAct  string
	ctxName string
}

func New() *State {
	return &State{
		sort:   0,
		desc:   false,
		order:  [cols]int{0, 1, 2, 3},
		widths: [cols]float32{340, 280, 240, 200},
	}
}

func fitWidth(col int) float32 {
	longest := len(headers[col])
	for _, r := range data {
		if len(r.cells[col]) > longest {
			longest = len(r.cells[col])
		}
	}
	return float32(longest)*7.0 + 36.0 + 12.0
}

func (s *State) toggleSort(col int) {
	if s.sort == col {
		s.desc = !s.desc
		return
	}
	s.desc = false
	s.sort = col
}

func (s *State) reorder(col, to int) {
	if to < 0 || to >= cols || slices.Index(s.order[:], col) < 0 {
		return
	}
	var next [cols]int
	pos := 0
	for _, c := range s.order {
		if c == col {
			continue
		}
		if pos == to {
			pos++
		}
		next[pos] = c
		pos++
	}
	next[to] = col
	s.order = next
}

func (s *State) resize(col int, w float32) {
	if col >= 0 && col < cols {
		s.widths[col] = w
	}
}

func (s *State) fit(col int) {
	if col >= 0 && col < cols {
		s.widths[col] = fitWidth(col)
	}
}

func (s *State) Update(msg xent.Msg) {
	switch m := msg.(type) {
	case sortMsg:
		s.toggleSort(int(m))
	case resizeMsg:
		s.resize(m.col, m.width)
	case fitMsg:
		s.fit(int(m))
	case reorderMsg:
		s.reorder(m.col, m.to)
	case scrollMsg:
		s.scrollX = float32(m)
	case ctxMsg:
		s.ctxAct = m.act
		s.ctxName = m.name
	}
}

func compareRows(a, b, col int, desc bool) int {
	var ord int
	if col == 3 {
		ord = cmp.Compare(data[a].size, data[b].size)
	} else {
		ord = cmp.Compare(data[a].cells[col], data[b].cells[col])
	}
	if desc {
		return -ord
	}
	return ord
}

func sortedRows(s *State) []int {
	rows := make([]int, len(data))
	for i := range rows {
		rows[i] = i
	}
	slices.SortFunc(rows, func(a, b int) int {
		return compareRows(a, b, s.sort, s.desc)
	})
	return rows
}

func column(s *State, col int) xent.Child {
	dir := xent.SortDirectionNone
	if s.sort == col && s.desc {
		dir = xent.SortDirectionDescending
	} else if s.sort == col {
		dir = xent.SortDirectionAscending
	}
	return xent.Colitem(headers[col]).
		W(s.widths[col]).
		Sort(dir).
		OnInvoke(sortMsg(col)).
		OnResize(func(w float32) xent.Msg { return resizeMsg{col: col, width: w} }).
		OnFit(fitMsg(col)).
		OnReorder(func(to int) xent.Msg { return reorderMsg{col: col, to: to} })
}

func detailsRow(s *State, rows []int, index int) xent.Child {
	name := data[rows[index]].cells[0]
	cells := make([]xent.Child, cols)
	for i, col := range s.order {
		fs := float32(14)
		if col > 0 {
			fs = 12
		}
		cells[i] = xent.Text(data[rows[index]].cells[col]).
			W(s.widths[col] - cellPad).
			Ml(cellPad).
			Fontsize(fs).
			Textwrap(false).
			Trim(xent.TextTrimChar)
	}
	return xent.Row().Items(xent.FlexAlignCenter).Extend(cells).ContextMenu(
		xent.Menuitem("Open item").Icon("OpenInNewWindow").OnInvoke(ctxMsg{act: "Open item", name: name}),
		xent.Menuitem("Copy name").Icon("Copy").OnInvoke(ctxMsg{act: "Copy name", name: name}),
		xent.Menusep(),
		xent.Menuitem("Properties").Icon("Info").OnInvoke(ctxMsg{act: "Properties", name: name}),
	)
}

func (s *State) View() xent.Child {
	rows := sortedRows(s)
	heads := make([]xent.Child, cols)
	var totalW float32
	for i, col := range s.order {
		heads[i] = column(s, col)
		totalW += s.widths[col]
	}
	header := xent.Colheader().Ml(16).Mr(12).X(s.scrollX).
		OnScroll(func(p xent.ScrollPos) xent.Msg { return scrollMsg(p.X) }).
		Extend(heads)
	list := xent.List().H(380).Itemh(36).Contentw(totalW+28).
		X(s.scrollX).Y(float32(math.NaN())).
		OnScroll(func(p xent.ScrollPos) xent.Msg { return scrollMsg(p.X) }).
		Items(len(rows), func(i int) xent.Child {
			return detailsRow(s, rows, i)
		})
	table := xent.Card().Items(xent.FlexAlignStretch).ContextMenu(
		xent.Menuitem("Reset sort").Icon("Sort").OnInvoke(sortMsg(0)),
		xent.Menuitem("Fit first column").Icon("AutoEnhanceOn").OnInvoke(fitMsg(0)),
	).Child(xent.Column().Items(xent.FlexAlignStretch).Children(header, list))
	status := fmt.Sprintf("Scroll X: %.0f px | Right-click any row for ContextFlyout", s.scrollX)
	if s.ctxAct != "" {
		status = fmt.Sprintf("Scroll X: %.0f px | Context menu: %s %q", s.scrollX, s.ctxAct, s.ctxName)
	}
	return xent.Column().Gap(20).Items(xent.FlexAlignStretch).Children(
		common.Header("Details header", "File Explorer's column header over a virtualized list, horizontally synced."),
		common.Example(
			"Click a header to sort, drag/Shift+wheel to scroll header & list together, right-click any row.",
			xent.Column().Gap(8).Items(xent.FlexAlignStretch).Children(
				table,
				xent.Text(status).Fontsize(12),
			),
		),
	)
}
