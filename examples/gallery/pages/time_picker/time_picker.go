package time_picker

import (
	"fmt"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

type pick12Msg int
type pick24Msg int

type State struct {
	t12 int
	t24 int
}

func New() *State {
	return &State{t12: 14*60 + 30, t24: 9 * 60}
}

func (s *State) Update(msg xent.Msg) {
	switch m := msg.(type) {
	case pick12Msg:
		s.t12 = int(m)
	case pick24Msg:
		s.t24 = int(m)
	}
}

func timeText(minutes int) string {
	return fmt.Sprintf("Picked: %02d:%02d", minutes/60, minutes%60)
}

func (s *State) View() xent.Child {
	return xent.Column().Gap(20).Items(xent.FlexAlignStretch).Children(
		common.Header(
			"TimePicker",
			"Like the DatePicker, a button over a flyout of looping selectors. The clock follows the system unless the control says 12 or 24 hours, and the minutes step by the minute increment.",
		),
		common.Example(
			"A 12-hour TimePicker.",
			common.Demo(
				[]xent.Child{
					xent.Timepicker().Header("Alarm").Time(s.t12).Clock(xent.ClockH12).OnValue(func(t int) xent.Msg { return pick12Msg(t) }),
				},
				timeText(s.t12),
			),
		),
		common.Example(
			"A 24-hour clock with a 15 minute increment.",
			common.Demo(
				[]xent.Child{
					xent.Timepicker().Header("Departure").Time(s.t24).Clock(xent.ClockH24).Step(15).OnValue(func(t int) xent.Msg { return pick24Msg(t) }),
				},
				timeText(s.t24),
			),
		),
		common.Example(
			"With no time each column shows its name.",
			common.Plain(xent.Timepicker().Header("Reminder")),
		),
		common.Example(
			"A disabled TimePicker.",
			common.Plain(xent.Timepicker().Header("Disabled").Time(8*60).Enabled(false)),
		),
	)
}
