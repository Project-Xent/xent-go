package image

import (
	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

type State struct{}

func New() *State { return &State{} }

func (s *State) Update(msg xent.Msg) {}

func stretchCol(source uint64, fit xent.ImageStretch, label string) xent.Child {
	return xent.Column().Gap(6).Children(
		xent.Image().W(180).H(110).Src(source).Fit(fit),
		xent.Text(label).Fontsize(12),
	)
}

func labeled(img xent.Child, label string) xent.Child {
	return xent.Column().Gap(6).Children(
		img,
		xent.Text(label).Fontsize(12),
	)
}

func (s *State) View() xent.Child {
	source := common.Wallpaper()
	logo := common.Asset("logo.svg")
	spinner := common.Asset("spinner.gif")
	bounce := common.Asset("bounce.png")
	frame := common.Asset("frame.png")
	return xent.Column().Gap(20).Items(xent.FlexAlignStretch).Children(
		common.Header("Image", "WIC-decoded images with the WinUI stretch modes."),
		common.Example(
			"The same source under each Stretch mode.",
			common.Card(
				xent.Row().Gap(24).Wrap(xent.FlexWrapWrap).Children(
					stretchCol(source, xent.ImageStretchUniform, "Uniform"),
					stretchCol(source, xent.ImageStretchFill, "Fill"),
					stretchCol(source, xent.ImageStretchUniformToFill, "UniformToFill"),
				),
			),
		),
		common.Example(
			"No Width or Height: each image measures to its natural size once its header is decoded off the UI thread.",
			common.Card(
				xent.Row().Gap(24).Wrap(xent.FlexWrapWrap).Items(xent.FlexAlignEnd).Children(
					labeled(xent.Image().Src(logo).Fit(xent.ImageStretchUniform), "SVG"),
					labeled(xent.Image().Src(spinner).Fit(xent.ImageStretchUniform), "Animated GIF"),
					labeled(xent.Image().Src(bounce).Fit(xent.ImageStretchUniform), "APNG"),
					labeled(xent.Image().W(192).H(192).Src(logo).Fit(xent.ImageStretchUniform), "SVG at 192 × 192"),
				),
			),
		),
		common.Example(
			"NineGrid = 12: corners keep their size, edges and center stretch.",
			common.Card(
				xent.Row().Gap(24).Wrap(xent.FlexWrapWrap).Children(
					labeled(xent.Image().W(240).H(80).Src(frame).Fit(xent.ImageStretchFill), "Fill"),
					labeled(
						xent.Image().W(240).H(80).Src(frame).Fit(xent.ImageStretchFill).Nl(12).Nt(12).Nr(12).Nb(12),
						"Fill + NineGrid",
					),
				),
			),
		),
	)
}
