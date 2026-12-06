package date_picker

import (
	"fmt"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

type pickMsg int

type State struct {
	date int
}

func New() *State {
	return &State{date: 20261012}
}

func (s *State) Update(msg xent.Msg) {
	if m, ok := msg.(pickMsg); ok {
		s.date = int(m)
	}
}

func dateText(date int) string {
	if date == 0 {
		return "(no date)"
	}
	return fmt.Sprintf("Picked: %04d-%02d-%02d", date/10000, date/100%100, date%100)
}

func (s *State) View() xent.Child {
	return xent.Column().Gap(20).Items(xent.FlexAlignStretch).Children(
		common.Header(
			"DatePicker",
			"A button that shows the date in the system locale's order. It opens a flyout of looping selectors, and the date is only committed when the check button (or Enter) accepts it.",
		),
		common.Example(
			"A DatePicker with a header. Escape or a click outside dismisses it unchanged.",
			common.Demo(
				[]xent.Child{
					xent.Datepicker().Header("Pick a date").Date(s.date).OnValue(func(d int) xent.Msg { return pickMsg(d) }),
				},
				dateText(s.date),
			),
		),
		common.Example(
			"With no date each column shows its name.",
			common.Plain(xent.Datepicker().Header("Birthday")),
		),
		common.Example(
			"Years are limited to a range with MinYear and MaxYear.",
			common.Plain(xent.Datepicker().Header("2024 to 2030").Date(20270615).Minyear(2024).Maxyear(2030)),
		),
		common.Example(
			"A disabled DatePicker.",
			common.Plain(xent.Datepicker().Header("Disabled").Date(s.date).Enabled(false)),
		),
	)
}
