package typography

import (
	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

type rampItem struct {
	label  string
	size   float32
	strong bool
}

var ramp = [...]rampItem{
	{"Caption — 12", 12, false},
	{"Body — 14", 14, false},
	{"Body Strong — 14 SemiBold", 14, true},
	{"Body Large — 18", 18, false},
	{"Subtitle — 20 SemiBold", 20, true},
	{"Title — 28 SemiBold", 28, true},
	{"Title Large — 40 SemiBold", 40, true},
	{"Display — 68 SemiBold", 68, true},
}

type State struct{}

func New() *State {
	return &State{}
}

func (s *State) Update(msg xent.Msg) {}

func rampRow(r rampItem) xent.Child {
	weight := xent.FontWeightRegular
	if r.strong {
		weight = xent.FontWeightSemiBold
	}
	return xent.Text(r.label).Fontsize(r.size).Fontweight(weight)
}

func (s *State) View() xent.Child {
	rampKids := make([]xent.Child, len(ramp))
	for i, r := range ramp {
		rampKids[i] = rampRow(r)
	}
	return xent.Column().Gap(20).Items(xent.FlexAlignStretch).Children(
		common.Header("Typography", "The WinUI 3 type ramp, explicit font_family, and FontIcon."),
		xent.Card().Gap(10).Extend(rampKids),
		common.Example(
			"Text with explicit font_family.",
			xent.Card().Gap(8).Children(
				xent.Text("Cascadia Code — Monospace sample").Fontfamily("Cascadia Code").Fontsize(16),
				xent.Text("Consolas — Fallback monospace sample").Fontfamily("Consolas").Fontsize(16),
				xent.Text("Georgia — Serif editorial sample").Fontfamily("Georgia").Fontsize(16),
			),
		),
		common.Example(
			"FontIcon glyphs, sizes, colors, and RTL mirroring.",
			common.Card(
				xent.Row().Gap(16).Items(xent.FlexAlignCenter).Wrap(xent.FlexWrapWrap).Children(
					xent.Fonticon("Home"),
					xent.Fonticon("Settings").A11y(xent.NewA11y().Name("Settings icon")),
					xent.Fonticon("Search"),
					xent.Fonticon("Heart").Fontsize(28).Fg(0xC42B1CFF),
					xent.Fonticon("Refresh").Fontsize(28).Fg(0x0078D4FF),
					xent.Fonticon("\uE734").Fontsize(24),
					xent.Fonticon("Forward").Mirrorrtl(true),
				),
			),
		),
		common.Example(
			"Multiline wrapping, truncation, and text selection.",
			xent.Card().Gap(12).Items(xent.FlexAlignStretch).Children(
				xent.Text("Project Xent shapes DirectWrite paragraphs across scripts, wrapping cleanly inside responsive containers while preserving line metrics and baseline rhythm.").
					Fontsize(14).
					Textwrap(true),
				xent.Text("When vertical space is limited, setting max_lines to 2 with word_ellipsis truncates overflowing prose neatly at a word boundary without clipping stacked glyphs or descenders.").
					Fontsize(14).
					Textwrap(true).
					Maxlines(2).
					Trim(xent.TextTrimWordEllipsis),
				xent.Text("Selectable paragraph:\nDrag with the mouse or use Shift+Arrow keys and Ctrl+C to copy across multiple lines.").
					Fontsize(14).
					Textwrap(true).
					Selectable(true),
			),
		),
	)
}
