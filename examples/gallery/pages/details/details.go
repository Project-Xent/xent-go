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
	cellPad float64 = 8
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
	width float64
}

type fitMsg int

type reorderMsg struct {
	col int
	to  int
}

type scrollMsg float64

type ctxMsg struct {
	act  string
	name string
}

type toggleColMsg int
type fitAllMsg struct{}

type State struct {
	sort    int
	desc    bool
	order   [cols]int
	widths  [cols]float64
	scrollX float64
	ctxAct  string
	ctxName string
	hidden  [cols]bool
}

func New() *State {
	return &State{
		sort:   0,
		desc:   false,
		order:  [cols]int{0, 1, 2, 3},
		widths: [cols]float64{340, 280, 240, 200},
	}
}

func fitWidth(col int) float64 {
	longest := len(headers[col])
	for _, r := range data {
		if len(r.cells[col]) > longest {
			longest = len(r.cells[col])
		}
	}
	return float64(longest)*7 + 36 + 12
}

func (s *State) toggleSort(col int) {
	if s.sort == col {
		s.desc = !s.desc
		return
	}
	s.desc = false
	s.sort = col
}

func (s *State) visible() []int {
	out := make([]int, 0, cols)
	for _, col := range s.order {
		if !s.hidden[col] {
			out = append(out, col)
		}
	}
	return out
}

func (s *State) reorder(col, to int) {
	from, vis := slices.Index(s.order[:], col), s.visible()
	if from < 0 || to < 0 || to >= len(vis) {
		return
	}
	at := slices.Index(s.order[:], vis[to])
	rest := slices.Delete(slices.Clone(s.order[:]), from, from+1)
	copy(s.order[:], slices.Insert(rest, at, col))
}

func (s *State) resize(col int, w float64) {
	if col >= 0 && col < cols {
		s.widths[col] = w
	}
}

func (s *State) fit(col int) {
	if col >= 0 && col < cols {
		s.widths[col] = fitWidth(col)
	}
}

func (s *State) Update(msg xent.Msg) xent.Cmd {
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
		s.scrollX = float64(m)
	case ctxMsg:
		s.ctxAct = m.act
		s.ctxName = m.name
	case toggleColMsg:
		if m > 0 && m < cols {
			s.hidden[m] = !s.hidden[m]
		}
	case fitAllMsg:
		for _, col := range s.visible() {
			s.fit(col)
		}
	}
	return nil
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

func align(col int) xent.TextAlign {
	if col == 3 {
		return xent.TextAlignRight
	}
	return xent.TextAlignLeft
}

func columnMenu(s *State) xent.Menu {
	var menu xent.Menu
	for col := 1; col < cols; col++ {
		menu = append(menu, xent.MenuItem{
			Text: headers[col], Kind: xent.MenuItemKindToggle, Checked: !s.hidden[col], OnClick: toggleColMsg(col),
		})
	}
	return append(menu, xent.MenuSeparator{},
		xent.MenuItem{Text: "Size all columns to fit", Icon: "AutoEnhanceOn", OnClick: fitAllMsg{}})
}

func toolbar(s *State) xent.Element {
	kids := make(xent.Elements, 0, cols)
	for col := 1; col < cols; col++ {
		kids = append(kids, xent.CheckBox{
			Text: headers[col], Checked: !s.hidden[col],
			OnChange: func(bool) xent.Msg { return toggleColMsg(col) },
		})
	}
	kids = append(kids, xent.Button{Text: "Size all to fit", OnClick: fitAllMsg{}})
	return xent.Row{Gap: 12, AlignItems: xent.AlignCenter, Wrap: true, Children: kids}
}

func column(s *State, col int) xent.ColumnHeaderItem {
	dir := xent.SortDirectionNone
	if s.sort == col && s.desc {
		dir = xent.SortDirectionDescending
	} else if s.sort == col {
		dir = xent.SortDirectionAscending
	}
	return xent.ColumnHeaderItem{
		Text: headers[col], Width: s.widths[col], MinWidth: 80, MaxWidth: 480, TextAlign: align(col),
		Sort: dir, OnClick: sortMsg(col),
		OnResize:  func(w float64) xent.Msg { return resizeMsg{col: col, width: w} },
		OnFit:     fitMsg(col),
		OnReorder: func(to int) xent.Msg { return reorderMsg{col: col, to: to} },
	}
}

func detailsRow(s *State, rows []int, index int) xent.Element {
	name := data[rows[index]].cells[0]
	vis := s.visible()
	cells := make(xent.Elements, len(vis))
	for i, col := range vis {
		fs := 14.0
		if col > 0 {
			fs = 12
		}
		cells[i] = xent.Text{
			Text: data[rows[index]].cells[col], Width: s.widths[col] - 2*cellPad, FontSize: fs, TextAlign: align(col),
			NoWrap: true, Trimming: xent.TextTrimmingCharEllipsis,
			Margin: xent.XY(cellPad, 0),
		}
	}
	return xent.Row{
		AlignItems: xent.AlignCenter,
		ContextMenu: xent.Menu{
			xent.MenuItem{Text: "Open item", Icon: "OpenInNewWindow", OnClick: ctxMsg{act: "Open", name: name}},
			xent.MenuItem{Text: "Copy name", Icon: "Copy", OnClick: ctxMsg{act: "Copy", name: name}},
			xent.MenuSeparator{},
			xent.MenuItem{Text: "Properties", Icon: "Info", OnClick: ctxMsg{act: "Properties", name: name}},
		},
		Children: cells,
	}
}

func (s *State) View() xent.Element {
	rows := sortedRows(s)
	vis := s.visible()
	heads := make([]xent.ColumnHeaderItem, len(vis))
	var totalW float64
	for i, col := range vis {
		heads[i] = column(s, col)
		totalW += s.widths[col]
	}
	header := xent.ColumnHeader{
		ScrollX:     s.scrollX,
		OnScroll:    func(p xent.ScrollPos) xent.Msg { return scrollMsg(p.X) },
		Margin:      xent.Insets{Left: 16, Right: 12},
		Columns:     heads,
		ContextMenu: columnMenu(s),
	}
	list := xent.ListView{
		Height: 380, ItemHeight: 36, ContentWidth: totalW + 28, ScrollX: s.scrollX,
		ScrollY:  math.NaN(),
		OnScroll: func(p xent.ScrollPos) xent.Msg { return scrollMsg(p.X) },
		Count:    len(rows),
		Item: func(i int) xent.Element {
			return detailsRow(s, rows, i)
		},
	}
	table := xent.Column{AlignItems: xent.AlignStretch, Children: xent.Elements{header, list}}
	status := fmt.Sprintf("Scroll X: %.0f px | Right-click header to toggle columns, Tab to splitter or Alt+Left/Right to reorder", s.scrollX)
	if s.ctxAct != "" {
		status = fmt.Sprintf("Scroll X: %.0f px | Context menu: %s %q", s.scrollX, s.ctxAct, s.ctxName)
	}
	return xent.Column{Gap: 20, AlignItems: xent.AlignStretch, Children: xent.Elements{
		common.Header("Details header", "File Explorer's column header over a virtualized list, horizontally synced."),
		common.Example(
			"Click to sort, drag/double-click/keyboard splitter to resize, drag or Alt+Left/Right to reorder.",
			xent.Column{
				Gap: 8, AlignItems: xent.AlignStretch,
				ContextMenu: xent.Menu{
					xent.MenuItem{Text: "Reset sort", Icon: "Sort", OnClick: sortMsg(0)},
					xent.MenuItem{Text: "Size all to fit", Icon: "AutoEnhanceOn", OnClick: fitAllMsg{}},
				},
				Children: xent.Elements{
					toolbar(s),
					table,
					xent.Text{Text: status, FontSize: 12},
				},
			},
		),
	}}
}
