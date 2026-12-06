package settings

import (
	"fmt"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

func section(title, body string, extra xent.Child) xent.Child {
	return common.Card(
		xent.Text(title).Fontsize(16).Fontweight(xent.FontWeightSemiBold),
		xent.Text(body).Fontsize(13),
		extra,
	)
}

func View(rtl, topNav bool, onRtl, onTopNav func(bool) xent.Msg) xent.Child {
	theme := "Light"
	if xent.SystemDark() {
		theme = "Dark"
	}
	return xent.Column().Gap(20).Items(xent.FlexAlignStretch).Children(
		common.Header("Settings", "About this gallery and its environment."),
		section("App theme", fmt.Sprintf("Following the system theme: %s (set at startup).", theme), nil),
		section(
			"Layout direction",
			"Mirrors the whole window, as an Arabic or Hebrew UI would.",
			xent.Checkbox("Right to left").Checked(rtl).OnChange(onRtl),
		),
		section(
			"Navigation style",
			"Moves the navigation pane to the top of the window.",
			xent.Checkbox("Top navigation").Checked(topNav).OnChange(onTopNav),
		),
		section(
			"About",
			"FluXent Gallery — xent-go, the Go binding over retained controls.",
			xent.Link("Source code").Url("https://github.com/Project-Xent"),
		),
	)
}
