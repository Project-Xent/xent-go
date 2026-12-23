package segmented

import (
	"fmt"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

var labeled = []xent.SegmentedItem{
	{Text: "All", Icon: "List"},
	{Text: "Music", Icon: "MusicNote"},
	{Text: "Video", Icon: "Video"},
	{Text: "Photos", Icon: "Pictures"},
}

var icons = []xent.SegmentedItem{
	{Icon: "List", ToolTip: "All"},
	{Icon: "MusicNote", ToolTip: "Music"},
	{Icon: "Video", ToolTip: "Video"},
	{Icon: "Pictures", ToolTip: "Photos"},
}

var plain = []xent.SegmentedItem{{Text: "Day"}, {Text: "Week"}, {Text: "Month"}, {Text: "Year", Disabled: true}}

type demo struct {
	caption string
	strip   xent.Segmented
}

var demos = [...]demo{
	{"Icon and text items; nothing is selected until you pick one.", xent.Segmented{Items: labeled}},
	{"Icon-only items with tooltips.", xent.Segmented{Items: icons}},
	{"Text-only items; the last one is disabled.", xent.Segmented{Items: plain}},
	{"A vertical strip stacks the icon above the text.", xent.Segmented{Items: labeled, Orientation: xent.OrientationVertical}},
	{"The Pivot style.", xent.Segmented{Items: plain, Style: xent.SegmentedStylePivot}},
	{"The Button style.", xent.Segmented{Items: labeled, Style: xent.SegmentedStyleButton}},
}

type selectMsg struct{ demo, index int }
type rangesMsg []xent.SelRange

type State struct {
	selected [len(demos)]int
	ranges   []xent.SelRange
}

func New() *State {
	s := &State{}
	s.selected[0] = -1
	return s
}

func (s *State) Update(msg xent.Msg) xent.Cmd {
	switch m := msg.(type) {
	case selectMsg:
		s.selected[m.demo] = m.index
	case rangesMsg:
		s.ranges = m
	}
	return nil
}

func (s *State) status(i int) string {
	items, sel := demos[i].strip.Items, s.selected[i]
	if sel < 0 || sel >= len(items) {
		return "Nothing selected yet"
	}
	if items[sel].Text != "" {
		return "Selected: " + items[sel].Text
	}
	return "Selected: " + items[sel].ToolTip
}

func (s *State) View() xent.Element {
	rows := xent.Elements{
		common.Header("Segmented", "A compact set of mutually exclusive or combinable options in one strip."),
	}
	for i, d := range demos {
		strip := d.strip
		strip.SelectedIndex = s.selected[i]
		strip.OnSelect = func(index int) xent.Msg { return selectMsg{i, index} }
		rows = append(rows, common.Example(d.caption, common.Demo(xent.Elements{strip}, s.status(i))))
	}
	rows = append(rows, common.Example("Multiple selection.", common.Demo(
		xent.Elements{xent.Segmented{
			Items: labeled, SelectedIndex: -1, SelectionMode: xent.SelectionModeMultiple, SelectedRanges: s.ranges,
			OnSelectRanges: func(ranges []xent.SelRange, _ int) xent.Msg { return rangesMsg(ranges) },
		}},
		fmt.Sprintf("Selected: %d", xent.SelectionCount(s.ranges)),
	)))
	return xent.Column{Gap: 20, AlignItems: xent.AlignStretch, Children: rows}
}
