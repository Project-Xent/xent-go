package typography

import (
	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

type rampItem struct {
	label  string
	size   float64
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

func (s *State) Update(msg xent.Msg) xent.Cmd {
	return nil
}

func rampRow(r rampItem) xent.Element {
	weight := xent.FontWeightRegular
	if r.strong {
		weight = xent.FontWeightSemiBold
	}
	return xent.Text{Text: r.label, FontSize: r.size, FontWeight: weight}
}

func (s *State) View() xent.Element {
	rampKids := make(xent.Elements, len(ramp))
	for i, r := range ramp {
		rampKids[i] = rampRow(r)
	}
	return xent.Column{Gap: 20, AlignItems: xent.AlignStretch, Children: xent.Elements{
		common.Header("Typography", "The WinUI 3 type ramp, explicit font_family, and FontIcon."),
		xent.Card{
			Gap:      new(10.0),
			Children: rampKids,
		},
		common.Example(
			"Text with explicit font_family.",
			xent.Card{Gap: new(8.0), Children: xent.Elements{
				xent.Text{Text: "Cascadia Code — Monospace sample", FontFamily: "Cascadia Code", FontSize: 16},
				xent.Text{Text: "Consolas — Fallback monospace sample", FontFamily: "Consolas", FontSize: 16},
				xent.Text{Text: "Georgia — Serif editorial sample", FontFamily: "Georgia", FontSize: 16},
			}},
		),
		common.Example(
			"FontIcon glyphs, sizes, colors, and RTL mirroring.",
			common.Card(
				xent.Row{Gap: 16, AlignItems: xent.AlignCenter, Wrap: true, Children: xent.Elements{
					xent.FontIcon{Glyph: "Home"},
					xent.FontIcon{Glyph: "Settings", A11y: &xent.A11y{Name: "Settings icon"}},
					xent.FontIcon{Glyph: "Search"},
					xent.FontIcon{Glyph: "Heart", FontSize: 28, Foreground: 0xC42B1CFF},
					xent.FontIcon{Glyph: "Refresh", FontSize: 28, Foreground: 0x0078D4FF},
					xent.FontIcon{Glyph: "\uE734", FontSize: 24},
					xent.FontIcon{Glyph: "Forward", MirrorRTL: true},
				}},
			),
		),
		common.Example(
			"Multiline wrapping, truncation, and text selection.",
			xent.Card{Gap: new(12.0), AlignItems: xent.AlignStretch, Children: xent.Elements{
				xent.Text{
					Text:     "Project Xent shapes DirectWrite paragraphs across scripts, wrapping cleanly inside responsive containers while preserving line metrics and baseline rhythm.",
					FontSize: 14,
				},
				xent.Text{
					Text:     "When vertical space is limited, setting max_lines to 2 with word_ellipsis truncates overflowing prose neatly at a word boundary without clipping stacked glyphs or descenders.",
					FontSize: 14, MaxLines: 2, Trimming: xent.TextTrimmingWordEllipsis,
				},
				xent.Text{
					Text:     "Selectable paragraph:\nDrag with the mouse or use Shift+Arrow keys and Ctrl+C to copy across multiple lines.",
					FontSize: 14, Selectable: true,
				},
			}},
		),
		common.Example(
			"Font style and decorations.",
			xent.Card{Gap: new(8.0), Children: xent.Elements{
				xent.Text{
					Text: "Italic underlined sample", FontSize: 16, FontStyle: xent.FontStyleItalic,
					Decorations: xent.TextDecorationsUnderline,
				},
				xent.Text{Text: "Strikethrough sample", FontSize: 16, Decorations: xent.TextDecorationsStrikethrough},
			}},
		),
	}}
}
