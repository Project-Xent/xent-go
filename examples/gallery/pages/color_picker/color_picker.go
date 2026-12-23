package color_picker

import (
	"fmt"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

type solidMsg xent.Color
type alphaMsg xent.Color

type ringMsg xent.Color
type boxShapeMsg bool
type hideSpectrumMsg bool

type State struct {
	solid        xent.Color
	alpha        xent.Color
	ring         xent.Color
	boxShape     bool
	hideSpectrum bool
}

func New() *State { return &State{solid: 0x0078D4FF, alpha: 0xE81123C0, ring: 0x3B82F6FF} }

func (s *State) Update(msg xent.Msg) xent.Cmd {
	switch m := msg.(type) {
	case solidMsg:
		s.solid = xent.Color(m)
	case alphaMsg:
		s.alpha = xent.Color(m)
	case ringMsg:
		s.ring = xent.Color(m)
	case boxShapeMsg:
		s.boxShape = bool(m)
	case hideSpectrumMsg:
		s.hideSpectrum = bool(m)
	}
	return nil
}

func (s *State) View() xent.Element {
	shape := xent.SpectrumShapeRing
	if s.boxShape {
		shape = xent.SpectrumShapeBox
	}
	return xent.Column{Gap: 20, AlignItems: xent.AlignStretch, Children: xent.Elements{
		common.Header(
			"ColorPicker",
			"A spectrum, a hue slider and channel inputs. Drag in the spectrum or type a value; the color updates live.",
		),
		common.Example(
			"A ColorPicker without alpha.",
			common.Demo(
				xent.Elements{
					xent.ColorPicker{Color: s.solid, OnChange: func(c xent.Color) xent.Msg { return solidMsg(c) }},
				},
				fmt.Sprintf("#%08X", s.solid),
			),
		),
		common.Example(
			"With the alpha channel enabled.",
			common.Demo(
				xent.Elements{
					xent.ColorPicker{
						Color: s.alpha, AlphaEnabled: true,
						OnChange: func(c xent.Color) xent.Msg { return alphaMsg(c) },
					},
				},
				fmt.Sprintf("#%08X", s.alpha),
			),
		),
		common.Example(
			"Ring spectrum, PreviousColor, Hue range (180..300), More button, and section visibility.",
			common.Demo(
				xent.Elements{
					xent.Column{Gap: 12, Children: xent.Elements{
						xent.Row{Gap: 16, Wrap: true, Children: xent.Elements{
							xent.CheckBox{
								Text: "Box shape", Checked: s.boxShape,
								OnChange: func(v bool) xent.Msg { return boxShapeMsg(v) },
							},
							xent.CheckBox{
								Text: "Hide spectrum", Checked: s.hideSpectrum,
								OnChange: func(v bool) xent.Msg { return hideSpectrumMsg(v) },
							},
						}},
						xent.ColorPicker{
							Color: s.ring, PreviousColor: 0x10B981FF, MoreButtonVisible: true,
							HideSpectrum: s.hideSpectrum, HideChannelInput: true,
							SpectrumShape: shape, Spectrum: xent.SpectrumHueValue, MinHue: 180, MaxHue: 300,
							OnChange: func(c xent.Color) xent.Msg { return ringMsg(c) },
						},
					}},
				},
				fmt.Sprintf("#%08X", s.ring),
			),
		),
	}}
}
