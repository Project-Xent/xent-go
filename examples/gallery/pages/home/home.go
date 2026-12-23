package home

import (
	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

func tile(icon, title, body string) xent.Element {
	return xent.Card{Grow: 1, Children: xent.Elements{
		xent.Button{Style: xent.ButtonStyleSubtle, Icon: icon, Disabled: true, A11y: &xent.A11y{Name: title}},
		xent.Text{Text: title, FontSize: 16, FontWeight: xent.FontWeightSemiBold},
		xent.Text{Text: body, FontSize: 13},
	}}
}

func View() xent.Element {
	return xent.Column{Gap: 20, AlignItems: xent.AlignStretch, Children: xent.Elements{
		common.Header(
			"FluXent Gallery",
			"WinUI 3-style controls driven from Go — every page is a view function over one model.",
		),
		xent.InfoBar{
			Text:     "Welcome",
			Message:  "Pick a control in the navigation pane; everything you see is reconciled per frame.",
			Severity: xent.InfoBarSeveritySuccess,
		},
		xent.Row{Gap: 12, AlignItems: xent.AlignStretch, Fill: true, Children: xent.Elements{
			tile("Send", "Elm loop", "Controls post messages; Update evolves the model; View rebuilds."),
			tile("Sync", "Keyed diff", "The reconciler diffs the element tree and patches retained controls."),
			tile("Edit", "Builders", "Package-level constructors and typed builders checked at compile time."),
		}},
	}}
}
