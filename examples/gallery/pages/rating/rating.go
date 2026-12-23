package rating

import (
	"fmt"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

type rateMsg float64
type glyphMsg float64

type State struct {
	value float64
	glyph float64
}

func New() *State { return &State{value: -1, glyph: -1} }

func (s *State) Update(msg xent.Msg) xent.Cmd {
	switch m := msg.(type) {
	case rateMsg:
		s.value = float64(m)
	case glyphMsg:
		s.glyph = float64(m)
	}
	return nil
}

func rated(value float64) string {
	if value >= 0 {
		return fmt.Sprintf("Value: %.0f", value)
	}
	return "Unset (-1). Click a star to rate."
}

func (s *State) View() xent.Element {
	return xent.Column{Gap: 20, AlignItems: xent.AlignStretch, Children: xent.Elements{
		common.Header(
			"RatingControl",
			"A star strip: hovering previews the prospective rating under the pointer, a click commits, and re-clicking the current rating clears it back to unset (-1).",
		),
		common.Example(
			"An interactive RatingControl with a caption.",
			common.Demo(
				xent.Elements{
					xent.RatingControl{
						Value: s.value, ClearEnabled: true, Text: "Your rating",
						OnChange: func(v float64) xent.Msg { return rateMsg(v) },
					},
				},
				rated(s.value),
			),
		),
		common.Example(
			"Read-only, displaying a fractional average as a partial fill.",
			common.Demo(
				xent.Elements{
					xent.RatingControl{Value: 3.5, ReadOnly: true, Text: "154 ratings"},
				},
				"Value: 3.5",
			),
		),
		common.Example(
			"Custom ItemInfo glyphs.",
			common.Demo(
				xent.Elements{
					xent.RatingControl{
						Value: s.glyph, ClearEnabled: true, Glyph: "\uEB52", UnsetGlyph: "\uEB51",
						OnChange: func(v float64) xent.Msg { return glyphMsg(v) },
					},
				},
				rated(s.glyph),
			),
		),
	}}
}
