package settings

import (
	"fmt"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

func section(title, body string, extra xent.Element) xent.Element {
	return common.Card(
		xent.Text{Text: title, FontSize: 16, FontWeight: xent.FontWeightSemiBold},
		xent.Text{Text: body, FontSize: 13},
		extra,
	)
}

func View(rtl, topNav bool, onRtl, onTopNav func(bool) xent.Msg) xent.Element {
	theme := "Light"
	if xent.SystemDark() {
		theme = "Dark"
	}
	return xent.Column{Gap: 20, AlignItems: xent.AlignStretch, Children: xent.Elements{
		common.Header("Settings", "About this gallery and its environment."),
		section("App theme", fmt.Sprintf("Following the system theme: %s (set at startup).", theme), nil),
		section(
			"Layout direction",
			"Mirrors the whole window, as an Arabic or Hebrew UI would.",
			xent.CheckBox{Text: "Right to left", Checked: rtl, OnChange: onRtl},
		),
		section(
			"Navigation style",
			"Moves the navigation pane to the top of the window.",
			xent.CheckBox{Text: "Top navigation", Checked: topNav, OnChange: onTopNav},
		),
		section(
			"About",
			"FluXent Gallery — xent-go, the Go binding over retained controls.",
			xent.HyperlinkButton{Text: "Source code", URL: "https://github.com/Project-Xent"},
		),
	}}
}
