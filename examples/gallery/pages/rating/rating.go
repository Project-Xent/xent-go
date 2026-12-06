package rating

import (
	"fmt"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

type rateMsg float64

type State struct {
	value float64
}

func New() *State { return &State{value: -1.0} }

func (s *State) Update(msg xent.Msg) {
	if m, ok := msg.(rateMsg); ok {
		s.value = float64(m)
	}
}

func (s *State) View() xent.Child {
	out := "Unset (-1). Click a star to rate."
	if s.value >= 0.0 {
		out = fmt.Sprintf("Value: %.0f", s.value)
	}
	return xent.Column().Gap(20).Items(xent.FlexAlignStretch).Children(
		common.Header(
			"RatingControl",
			"A star strip: hovering previews the prospective rating under the pointer, a click commits, and re-clicking the current rating clears it back to unset (-1).",
		),
		common.Example(
			"An interactive RatingControl with a caption.",
			common.Demo(
				[]xent.Child{
					xent.Rating().Value(s.value).Clear(true).Text("Your rating").OnRating(func(v float64, _ int) xent.Msg { return rateMsg(v) }),
				},
				out,
			),
		),
		common.Example(
			"Read-only, displaying a fractional average as a partial fill.",
			common.Demo(
				[]xent.Child{
					xent.Rating().Value(3.5).Readonly(true).Text("154 ratings"),
				},
				"Value: 3.5",
			),
		),
	)
}
