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

func (s *State) Update(msg xent.Msg) xent.Cmd {
	switch m := msg.(type) {
	case badgeMsg:
		s.badge = max(0, s.badge+int(m))
	case groupMsg:
		s.group = bool(m)
	}
	return nil
}

func labeled(caption string, avatar xent.Element) xent.Element {
	return xent.Column{Gap: 8, AlignItems: xent.AlignCenter, Children: xent.Elements{
		avatar,
		xent.Text{Text: caption, FontSize: 12},
	}}
}

func (s *State) View() xent.Element {
	return xent.Column{Gap: 20, AlignItems: xent.AlignStretch, Children: xent.Elements{
		common.Header(
			"PersonPicture",
			"A circular avatar that shows a profile photo, initials derived from a display name, or a placeholder glyph — with an optional badge.",
		),
		common.Example(
			"Content modes.",
			xent.Row{Gap: 24, AlignItems: xent.AlignStart, Wrap: true, Children: xent.Elements{
				labeled("Display name", xent.PersonPicture{Text: "John Smith"}),
				labeled("Initials", xent.PersonPicture{Initials: "AB"}),
				labeled("Placeholder", xent.PersonPicture{}),
				labeled("Group", xent.PersonPicture{Group: true}),
			}},
		),
		common.Example(
			"Badges.",
			xent.Row{Gap: 24, AlignItems: xent.AlignStart, Wrap: true, Children: xent.Elements{
				labeled("Number", xent.PersonPicture{Text: "Ada Lovelace", BadgeValue: 4, BadgeText: "messages"}),
				labeled("Overflow", xent.PersonPicture{Text: "Grace Hopper", BadgeValue: 128}),
				labeled("Glyph", xent.PersonPicture{Text: "Alan Turing", BadgeGlyph: "Mail"}),
				labeled(
					"Image",
					xent.PersonPicture{
						Text: "Katherine Johnson", BadgeImageSource: common.Wallpaper(),
						BadgeText: "landscape photo",
					},
				),
			}},
		),
		common.Example(
			"Live badge + group toggle.",
			xent.Card{Gap: new(16.0), AlignItems: xent.AlignCenter, Children: xent.Elements{
				xent.PersonPicture{Width: 96, Height: 96, Text: "FluXent User", BadgeValue: s.badge, Group: s.group},
				xent.Row{Gap: 12, AlignItems: xent.AlignCenter, Wrap: true, Children: xent.Elements{
					xent.Button{Text: "Badge -", OnClick: badgeMsg(-1)},
					xent.Text{Text: fmt.Sprintf("Badge: %d", s.badge), FontSize: 13},
					xent.Button{Text: "Badge +", OnClick: badgeMsg(1)},
				}},
				xent.CheckBox{Text: "Group mode", Checked: s.group, OnChange: func(b bool) xent.Msg { return groupMsg(b) }},
			}},
		),
	}}
}
