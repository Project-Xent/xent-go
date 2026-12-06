package person_picture

import (
	"fmt"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

type badgeMsg int
type groupMsg bool

type State struct {
	badge int
	group bool
}

func New() *State { return &State{} }

func (s *State) Update(msg xent.Msg) {
	switch m := msg.(type) {
	case badgeMsg:
		s.badge = max(0, s.badge+int(m))
	case groupMsg:
		s.group = bool(m)
	}
}

func labeled(caption string, avatar xent.Child) xent.Child {
	return xent.Column().Gap(8).Items(xent.FlexAlignCenter).Children(
		avatar,
		xent.Text(caption).Fontsize(12),
	)
}

func (s *State) View() xent.Child {
	return xent.Column().Gap(20).Items(xent.FlexAlignStretch).Children(
		common.Header(
			"PersonPicture",
			"A circular avatar that shows a profile photo, initials derived from a display name, or a placeholder glyph — with an optional badge.",
		),
		common.Example(
			"Content modes.",
			xent.Row().Gap(24).Items(xent.FlexAlignStart).Wrap(xent.FlexWrapWrap).Children(
				labeled("Display name", xent.Avatar().Text("John Smith")),
				labeled("Initials", xent.Avatar().Initials("AB")),
				labeled("Placeholder", xent.Avatar()),
				labeled("Group", xent.Avatar().Group(true)),
			),
		),
		common.Example(
			"Badges.",
			xent.Row().Gap(24).Items(xent.FlexAlignStart).Wrap(xent.FlexWrapWrap).Children(
				labeled("Number", xent.Avatar().Text("Ada Lovelace").Badgevalue(4).Badgetext("messages")),
				labeled("Overflow", xent.Avatar().Text("Grace Hopper").Badgevalue(128)),
				labeled("Glyph", xent.Avatar().Text("Alan Turing").Badgeglyph("Mail")),
				labeled(
					"Image",
					xent.Avatar().
						Text("Katherine Johnson").
						Badgeimage(common.Wallpaper()).
						Badgetext("landscape photo"),
				),
			),
		),
		common.Example(
			"Live badge + group toggle.",
			xent.Card().Gap(16).Items(xent.FlexAlignCenter).Children(
				xent.Avatar().W(96).H(96).Text("Fluxent User").Badgevalue(s.badge).Group(s.group),
				xent.Row().Gap(12).Items(xent.FlexAlignCenter).Wrap(xent.FlexWrapWrap).Children(
					xent.Button("Badge -").OnInvoke(badgeMsg(-1)),
					xent.Text(fmt.Sprintf("Badge: %d", s.badge)).Fontsize(13),
					xent.Button("Badge +").OnInvoke(badgeMsg(1)),
				),
				xent.Checkbox("Group mode").Checked(s.group).OnChange(func(b bool) xent.Msg { return groupMsg(b) }),
			),
		),
	)
}
