package image

import (
	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

type State struct{}

func New() *State { return &State{} }

func (s *State) Update(msg xent.Msg) xent.Cmd {
	return nil
}

func stretchCol(source xent.ImageSource, fit xent.ImageStretch, label string) xent.Element {
	return xent.Column{Gap: 6, Children: xent.Elements{
		xent.Image{Width: 180, Height: 110, Source: source, Stretch: fit},
		xent.Text{Text: label, FontSize: 12},
	}}
}

func labeled(img xent.Element, label string) xent.Element {
	return xent.Column{Gap: 6, Children: xent.Elements{
		img,
		xent.Text{Text: label, FontSize: 12},
	}}
}

func (s *State) View() xent.Element {
	source := common.Wallpaper()
	logo := common.Asset("logo.svg")
	spinner := common.Asset("spinner.gif")
	bounce := common.Asset("bounce.png")
	frame := common.Asset("frame.png")
	return xent.Column{Gap: 20, AlignItems: xent.AlignStretch, Children: xent.Elements{
		common.Header("Image", "WIC-decoded images with the WinUI stretch modes."),
		common.Example(
			"The same source under each Stretch mode.",
			common.Card(
				xent.Row{Gap: 24, Wrap: true, Children: xent.Elements{
					stretchCol(source, xent.ImageStretchUniform, "Uniform"),
					stretchCol(source, xent.ImageStretchFill, "Fill"),
					stretchCol(source, xent.ImageStretchUniformToFill, "UniformToFill"),
				}},
			),
		),
		common.Example(
			"No Width or Height: each image measures to its natural size once its header is decoded off the UI thread.",
			common.Card(
				xent.Row{Gap: 24, Wrap: true, AlignItems: xent.AlignEnd, Children: xent.Elements{
					labeled(xent.Image{Source: logo, Stretch: xent.ImageStretchUniform}, "SVG"),
					labeled(xent.Image{Source: spinner, Stretch: xent.ImageStretchUniform}, "Animated GIF"),
					labeled(xent.Image{Source: bounce, Stretch: xent.ImageStretchUniform}, "APNG"),
					labeled(xent.Image{Width: 192, Height: 192, Source: logo, Stretch: xent.ImageStretchUniform}, "SVG at 192 × 192"),
				}},
			),
		),
		common.Example(
			"NineGrid = 12: corners keep their size, edges and center stretch.",
			common.Card(
				xent.Row{Gap: 24, Wrap: true, Children: xent.Elements{
					labeled(xent.Image{Width: 240, Height: 80, Source: frame, Stretch: xent.ImageStretchFill}, "Fill"),
					labeled(
						xent.Image{
							Width: 240, Height: 80, Source: frame, Stretch: xent.ImageStretchFill,
							NineGrid: xent.All(12),
						},
						"Fill + NineGrid",
					),
				}},
			),
		),
	}}
}
