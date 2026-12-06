package color_picker

import (
	"fmt"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

type solidMsg uint32
type alphaMsg uint32

type State struct {
	solid uint32
	alpha uint32
}

func New() *State { return &State{solid: 0x0078D4FF, alpha: 0xE81123C0} }

func (s *State) Update(msg xent.Msg) {
	switch m := msg.(type) {
	case solidMsg:
		s.solid = uint32(m)
	case alphaMsg:
		s.alpha = uint32(m)
	}
}

func (s *State) View() xent.Child {
	return xent.Column().Gap(20).Items(xent.FlexAlignStretch).Children(
		common.Header(
			"ColorPicker",
			"A spectrum, a hue slider and channel inputs. Drag in the spectrum or type a value; the color updates live.",
		),
		common.Example(
			"A ColorPicker without alpha.",
			common.Demo(
				[]xent.Child{
					xent.Colorpicker().Color(s.solid).OnValue(func(v int) xent.Msg { return solidMsg(uint32(v)) }),
				},
				fmt.Sprintf("#%08X", s.solid),
			),
		),
		common.Example(
			"With the alpha channel enabled.",
			common.Demo(
				[]xent.Child{
					xent.Colorpicker().Color(s.alpha).Alpha(true).OnValue(func(v int) xent.Msg { return alphaMsg(uint32(v)) }),
				},
				fmt.Sprintf("#%08X", s.alpha),
			),
		),
	)
}
