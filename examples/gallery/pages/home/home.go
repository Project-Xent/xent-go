package home

import (
	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

func tile(icon, title, body string) xent.Child {
	return xent.Card().Grow(1).Children(
		xent.Iconbutton().Style(xent.ButtonStyleSubtle).Icon(icon).Enabled(false).A11y(xent.NewA11y().Name(title)),
		xent.Text(title).Fontsize(16).Fontweight(xent.FontWeightSemiBold),
		xent.Text(body).Fontsize(13),
	)
}

func View() xent.Child {
	return xent.Column().Gap(20).Items(xent.FlexAlignStretch).Children(
		common.Header(
			"FluXent Gallery",
			"WinUI 3-style controls driven from Go — every page is a view function over one model.",
		),
		xent.Infobar("Welcome").
			Message("Pick a control in the navigation pane; everything you see is reconciled per frame.").
			Severity(xent.InfoBarSeveritySuccess),
		xent.Row().Gap(12).Items(xent.FlexAlignStretch).Fill(true).Children(
			tile("Send", "Elm loop", "Controls post messages; Update evolves the model; View rebuilds."),
			tile("Sync", "Keyed diff", "The reconciler diffs the element tree and patches retained controls."),
			tile("Edit", "Builders", "Package-level constructors and typed builders checked at compile time."),
		),
	)
}
