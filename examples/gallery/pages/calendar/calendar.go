package calendar

import (
	"fmt"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

func ymd(y, m, d int) int {
	return y*10000 + m*100 + d
}

type selectMsg struct {
	date     int
	selected bool
}

type multiMsg struct {
	date     int
	selected bool
}

type State struct {
	date       int
	multiCount int
}

func New() *State {
	return &State{date: 20261014, multiCount: 0}
}

func (s *State) selectDate(date int, selected bool) {
	if selected {
		s.date = date
		return
	}
	if s.date == date {
		s.date = 0
	}
}

func (s *State) Update(msg xent.Msg) {
	switch m := msg.(type) {
	case selectMsg:
		s.selectDate(m.date, m.selected)
	case multiMsg:
		delta := -1
		if m.selected {
			delta = 1
		}
		s.multiCount = max(0, s.multiCount+delta)
	}
}

func dateText(date int) string {
	if date == 0 {
		return "Nothing selected"
	}
	return fmt.Sprintf("Selected: %04d-%02d-%02d", date/10000, date/100%100, date%100)
}

func (s *State) View() xent.Child {
	plural := "s"
	if s.multiCount == 1 {
		plural = ""
	}
	multi := fmt.Sprintf("%d date%s selected", s.multiCount, plural)
	return xent.Column().Gap(20).Items(xent.FlexAlignStretch).Children(
		common.Header(
			"CalendarView",
			"A month grid that scrolls through MinDate..MaxDate. The header button zooms out to the year and decade views, the arrows page by month, year or decade, and Ctrl+Up / Ctrl+Down switch views from the keyboard.",
		),
		common.Example(
			"A CalendarView with single selection (the default).",
			common.Demo(
				[]xent.Child{
					xent.Calendar().Date(s.date).Mode(xent.CalendarModeSingle).OnDate(func(d int, b bool) xent.Msg {
						return selectMsg{date: d, selected: b}
					}),
				},
				dateText(s.date),
			),
		),
		common.Example(
			"SelectionMode Multiple: each click toggles a date.",
			common.Demo(
				[]xent.Child{
					xent.Calendar().Mode(xent.CalendarModeMultiple).OnDate(func(d int, b bool) xent.Msg {
						return multiMsg{date: d, selected: b}
					}),
				},
				multi,
			),
		),
		common.Example(
			"MinDate and MaxDate limit the range; the arrows disable at the ends.",
			common.Plain(xent.Calendar().Date(ymd(2026, 4, 15)).Mindate(ymd(2026, 3, 10)).Maxdate(ymd(2026, 7, 20))),
		),
		common.Example(
			"A disabled CalendarView.",
			common.Plain(xent.Calendar().Enabled(false)),
		),
	)
}
