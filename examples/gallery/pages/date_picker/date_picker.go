package date_picker

import (
	"fmt"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

type pickMsg xent.Date

type clearMsg struct{}

type State struct {
	date xent.Date
}

func New() *State {
	return &State{date: xent.Date{Year: 2026, Month: 10, Day: 12}}
}

func (s *State) Update(msg xent.Msg) xent.Cmd {
	switch m := msg.(type) {
	case pickMsg:
		s.date = xent.Date(m)
	case clearMsg:
		s.date = xent.Date{}
	}
	return nil
}

func dateText(date xent.Date) string {
	if date == (xent.Date{}) {
		return "(no date)"
	}
	return fmt.Sprintf("Picked: %04d-%02d-%02d", date.Year, date.Month, date.Day)
}

func (s *State) View() xent.Element {
	return xent.Column{Gap: 20, AlignItems: xent.AlignStretch, Children: xent.Elements{
		common.Header(
			"DatePicker",
			"A button that shows the date in the system locale's order. It opens a flyout of looping selectors, and the date is only committed when the check button (or Enter) accepts it.",
		),
		common.Example(
			"A DatePicker with nullable SelectedDate. Clear resets it to empty placeholders.",
			common.Demo(
				xent.Elements{
					xent.Row{Gap: 12, AlignItems: xent.AlignEnd, Children: xent.Elements{
						xent.DatePicker{
							Header: "Pick a date", Date: s.date,
							OnChange: func(d xent.Date) xent.Msg { return pickMsg(d) },
						},
						xent.Button{Text: "Clear date", OnClick: clearMsg{}},
					}},
				},
				dateText(s.date),
			),
		),
		common.Example(
			"Column visibility, custom format templates, and CalendarIdentifier.",
			common.Plain(xent.Row{Gap: 16, Wrap: true, Children: xent.Elements{
				xent.DatePicker{
					Header: "Card expiry (Month / Year)", Date: xent.Date{Year: 2028, Month: 9, Day: 1},
					HideDay: true, MonthFormat: "{month.abbreviated}", YearFormat: "{year.full}",
				},
				xent.DatePicker{
					Header: "JapaneseCalendar", Date: xent.Date{Year: 2026, Month: 5, Day: 1},
					CalendarID: "JapaneseCalendar",
				},
			}}),
		),
		common.Example(
			"With no date each column shows its name.",
			common.Plain(xent.DatePicker{Header: "Birthday"}),
		),
		common.Example(
			"Years are limited to a range with MinYear and MaxYear.",
			common.Plain(xent.DatePicker{
				Header: "2024 to 2030", Date: xent.Date{Year: 2027, Month: 6, Day: 15}, MinYear: 2024, MaxYear: 2030,
			}),
		),
		common.Example(
			"A disabled DatePicker.",
			common.Plain(xent.DatePicker{Header: "Disabled", Date: xent.Date{Year: 2026, Month: 10, Day: 12}, Disabled: true}),
		),
	}}
}
