package time_picker

import (
	"fmt"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

type pick12Msg xent.TimeOfDay
type pick24Msg xent.TimeOfDay

type clearMsg struct{}

type State struct {
	t12 *xent.TimeOfDay
	t24 xent.TimeOfDay
}

func New() *State {
	return &State{t12: &xent.TimeOfDay{Hour: 14, Minute: 30}, t24: xent.TimeOfDay{Hour: 9}}
}

func (s *State) Update(msg xent.Msg) xent.Cmd {
	switch m := msg.(type) {
	case pick12Msg:
		s.t12 = new(xent.TimeOfDay(m))
	case clearMsg:
		s.t12 = nil
	case pick24Msg:
		s.t24 = xent.TimeOfDay(m)
	}
	return nil
}

func timeText(t *xent.TimeOfDay) string {
	if t == nil {
		return "(no time)"
	}
	return fmt.Sprintf("Picked: %02d:%02d", t.Hour, t.Minute)
}

func (s *State) View() xent.Element {
	return xent.Column{Gap: 20, AlignItems: xent.AlignStretch, Children: xent.Elements{
		common.Header(
			"TimePicker",
			"Like the DatePicker, a button over a flyout of looping selectors. The clock follows Windows.Globalization DateTimeFormatter unless 12 or 24 hours is specified, and SelectedTime is nullable.",
		),
		common.Example(
			"A 12-hour TimePicker with nullable SelectedTime.",
			common.Demo(
				xent.Elements{
					xent.Row{Gap: 12, AlignItems: xent.AlignEnd, Children: xent.Elements{
						xent.TimePicker{
							Header: "Alarm", Time: s.t12, Clock: xent.Clock12H,
							OnChange: func(t xent.TimeOfDay) xent.Msg { return pick12Msg(t) },
						},
						xent.Button{Text: "Clear time", OnClick: clearMsg{}},
					}},
				},
				timeText(s.t12),
			),
		),
		common.Example(
			"A 24-hour clock with a 15 minute increment.",
			common.Demo(
				xent.Elements{
					xent.TimePicker{
						Header: "Departure", Time: &s.t24, Clock: xent.Clock24H, MinuteIncrement: 15,
						OnChange: func(t xent.TimeOfDay) xent.Msg { return pick24Msg(t) },
					},
				},
				timeText(&s.t24),
			),
		),
		common.Example(
			"With no time each column shows its name.",
			common.Plain(xent.TimePicker{Header: "Reminder"}),
		),
		common.Example(
			"A disabled TimePicker.",
			common.Plain(xent.TimePicker{Header: "Disabled", Time: &xent.TimeOfDay{Hour: 8}, Disabled: true}),
		),
	}}
}
