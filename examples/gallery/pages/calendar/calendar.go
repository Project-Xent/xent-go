package calendar

import (
	"fmt"
	"slices"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

type selectMsg struct {
	date     xent.Date
	selected bool
}

type multiMsg struct {
	date     xent.Date
	selected bool
}

type presetMsg struct{}
type clearMsg struct{}
type displayMsg xent.CalendarDisplayMode
type rangeMsg struct{ first, last xent.Date }

var modeNames = map[xent.CalendarDisplayMode]string{
	xent.CalendarDisplayModeMonth:  "Month",
	xent.CalendarDisplayModeYear:   "Year",
	xent.CalendarDisplayModeDecade: "Decade",
}

var blackout = []xent.Date{{Year: 2026, Month: 4, Day: 12}, {Year: 2026, Month: 4, Day: 18}}

var densities = []xent.CalendarDensity{
	{Date: xent.Date{Year: 2026, Month: 4, Day: 15}, Colors: []xent.Color{0x3B82F6FF, 0x10B981FF, 0xF59E0BFF}},
	{Date: xent.Date{Year: 2026, Month: 4, Day: 20}, Colors: []xent.Color{0xEF4444FF, 0x8B5CF6FF}},
}

type State struct {
	date      xent.Date
	multi     []xent.Date
	display   xent.CalendarDisplayMode
	loaded    rangeMsg
	loadedOff []xent.Date
}

func New() *State {
	return &State{date: xent.Date{Year: 2026, Month: 10, Day: 14}, display: xent.CalendarDisplayModeMonth}
}

func (s *State) selectDate(date xent.Date, selected bool) {
	if selected {
		s.date = date
		return
	}
	if s.date == date {
		s.date = xent.Date{}
	}
}

func blackoutFor(first, last xent.Date) []xent.Date {
	var out []xent.Date
	for y, m := first.Year, first.Month; y < last.Year || y == last.Year && m <= last.Month; {
		for day := 5; day <= 25; day += 10 {
			out = append(out, xent.Date{Year: y, Month: m, Day: day})
		}
		if m++; m > 12 {
			y, m = y+1, 1
		}
	}
	return out
}

func (s *State) Update(msg xent.Msg) xent.Cmd {
	switch m := msg.(type) {
	case selectMsg:
		s.selectDate(m.date, m.selected)
	case multiMsg:
		s.multi = slices.DeleteFunc(s.multi, func(d xent.Date) bool { return d == m.date })
		if m.selected {
			s.multi = append(s.multi, m.date)
		}
	case presetMsg:
		s.multi = []xent.Date{
			{Year: 2026, Month: 4, Day: 10}, {Year: 2026, Month: 4, Day: 15}, {Year: 2026, Month: 4, Day: 22},
		}
	case clearMsg:
		s.multi = nil
	case displayMsg:
		s.display = xent.CalendarDisplayMode(m)
	case rangeMsg:
		s.loaded = m
		s.loadedOff = blackoutFor(m.first, m.last)
	}
	return nil
}

func compact(d xent.Date) string { return fmt.Sprintf("%04d%02d%02d", d.Year, d.Month, d.Day) }

func dateText(date xent.Date) string {
	if date == (xent.Date{}) {
		return "Nothing selected"
	}
	return fmt.Sprintf("Selected: %04d-%02d-%02d", date.Year, date.Month, date.Day)
}

func (s *State) View() xent.Element {
	plural := "s"
	if len(s.multi) == 1 {
		plural = ""
	}
	multi := fmt.Sprintf("%d date%s selected", len(s.multi), plural)
	return xent.Column{Gap: 20, AlignItems: xent.AlignStretch, Children: xent.Elements{
		common.Header(
			"CalendarView",
			"A month grid that scrolls through MinDate..MaxDate. The header button zooms out to the year and decade views, the arrows page by month, year or decade, and Ctrl+Up / Ctrl+Down switch views from the keyboard.",
		),
		common.Example(
			"A CalendarView with single selection (the default).",
			common.Demo(
				xent.Elements{
					xent.CalendarView{
						Date: s.date, SelectionMode: xent.CalendarSelectionModeSingle,
						OnSelect: func(d xent.Date, b bool) xent.Msg {
							return selectMsg{date: d, selected: b}
						},
					},
				},
				dateText(s.date),
			),
		),
		common.Example(
			"SelectionMode Multiple with controlled SelectedDates.",
			common.Demo(
				xent.Elements{
					xent.Column{Gap: 12, Children: xent.Elements{
						xent.Row{Gap: 8, Children: xent.Elements{
							xent.Button{Text: "Select 3 dates", OnClick: presetMsg{}},
							xent.Button{Text: "Clear dates", OnClick: clearMsg{}},
						}},
						xent.CalendarView{
							SelectionMode: xent.CalendarSelectionModeMultiple, SelectedDates: s.multi,
							OnSelect: func(d xent.Date, b bool) xent.Msg {
								return multiMsg{date: d, selected: b}
							},
						},
					}},
				},
				multi,
			),
		),
		common.Example(
			"Controlled DisplayMode, 4 weeks in view, group labels, blackout dates, and density bars.",
			common.Demo(
				xent.Elements{
					xent.Column{Gap: 12, Children: xent.Elements{
						xent.Row{Gap: 8, Children: xent.Elements{
							xent.Button{Text: "Month", OnClick: displayMsg(xent.CalendarDisplayModeMonth)},
							xent.Button{Text: "Year", OnClick: displayMsg(xent.CalendarDisplayModeYear)},
							xent.Button{Text: "Decade", OnClick: displayMsg(xent.CalendarDisplayModeDecade)},
						}},
						xent.CalendarView{
							Date:              xent.Date{Year: 2026, Month: 4, Day: 15},
							MinDate:           xent.Date{Year: 2026, Month: 3, Day: 10},
							MaxDate:           xent.Date{Year: 2026, Month: 7, Day: 20},
							WeeksInView:       4,
							GroupLabelVisible: true,
							DayOfWeekFormat:   "{dayofweek.abbreviated}",
							DisplayMode:       s.display,
							BlackoutDates:     blackout,
							Densities:         densities,
							OnDisplayModeChange: func(m xent.CalendarDisplayMode) xent.Msg {
								return displayMsg(m)
							},
						},
					}},
				},
				"DisplayMode: "+modeNames[s.display],
			),
		),
		common.Example(
			"The visible range is announced before it shows; the 5th, 15th and 25th are blacked out for that range only.",
			common.Demo(
				xent.Elements{
					xent.CalendarView{
						Date: xent.Date{Year: 2026, Month: 4, Day: 10}, BlackoutDates: s.loadedOff,
						OnVisibleRangeChange: func(first, last xent.Date) xent.Msg { return rangeMsg{first, last} },
					},
				},
				fmt.Sprintf("Loaded: %s to %s", compact(s.loaded.first), compact(s.loaded.last)),
			),
		),
		common.Example(
			"A disabled CalendarView.",
			common.Plain(xent.CalendarView{Disabled: true}),
		),
	}}
}
