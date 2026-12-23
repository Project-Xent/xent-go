package menus

import (
	"fmt"
	"strings"
	"time"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

var choices = [10]string{
	"(nothing yet)",
	"Send email",
	"Open calendar",
	"Print",
	"File > New",
	"File > Open...",
	"File > Exit",
	"Edit > Undo",
	"Edit > Redo",
	"Help > About",
}

type menuMsg int
type dropMsg int
type repeatMsg struct{}

type wrapMsg bool
type zoomMsg int
type flyoutMsg bool
type flyoutEventMsg struct{}

type State struct {
	choice       int
	dropChoice   int
	repeats      int
	wrap         bool
	zoom         int
	flyoutOpen   bool
	flyoutEvents int
}

func New() *State { return &State{} }

func (s *State) Update(msg xent.Msg) xent.Cmd {
	switch m := msg.(type) {
	case menuMsg:
		s.choice = int(m)
	case dropMsg:
		s.dropChoice = int(m)
	case repeatMsg:
		s.repeats++
	case wrapMsg:
		s.wrap = bool(m)
	case zoomMsg:
		s.zoom = int(m)
	case flyoutMsg:
		s.flyoutOpen = bool(m)
		if s.flyoutOpen {
			s.flyoutEvents++
		}
	case flyoutEventMsg:
		s.flyoutEvents++
	}
	return nil
}

func item(i int, icon, accel string) xent.MenuItem {
	label := choices[i]
	if _, rest, ok := strings.Cut(label, " > "); ok {
		label = rest
	}
	return xent.MenuItem{Text: label, Icon: icon, Accelerator: accel, OnClick: menuMsg(i)}
}

func (s *State) viewMenu() xent.Menu {
	menu := xent.Menu{
		xent.MenuItem{
			Text: "Word Wrap", Accelerator: "Alt+Z", Kind: xent.MenuItemKindToggle, Checked: s.wrap,
			OnClick: wrapMsg(!s.wrap),
		},
		xent.MenuSeparator{},
	}
	for i := range 3 {
		menu = append(menu, xent.MenuItem{
			Text: fmt.Sprintf("%d%%", 100+i*25), Kind: xent.MenuItemKindRadio, Group: "zoom", Checked: s.zoom == i,
			OnClick: zoomMsg(i),
		})
	}
	return menu
}

func (s *State) View() xent.Element {
	plural := "s"
	if s.repeats == 1 {
		plural = ""
	}
	wrap := "Off"
	if s.wrap {
		wrap = "On"
	}
	open := "no"
	if s.flyoutOpen {
		open = "yes"
	}
	return xent.Column{Gap: 20, AlignItems: xent.AlignStretch, Children: xent.Elements{
		common.Header(
			"Menus & links",
			"MenuBar and DropDownButton open flyout menus; RepeatButton fires while held; HyperlinkButton opens a URL.",
		),
		common.Example(
			"A MenuBar with File / Edit / Help menus.",
			xent.Card{Gap: new(12.0), AlignItems: xent.AlignStretch, Children: xent.Elements{
				xent.MenuBar{Items: []xent.MenuBarItem{
					{Text: "File", Items: xent.Menu{
						item(4, "", "Ctrl+N"), item(5, "", "Ctrl+O"), xent.MenuSeparator{}, item(6, "", ""),
					}},
					{Text: "Edit", Items: xent.Menu{item(7, "Undo", "Ctrl+Z"), item(8, "Redo", "Ctrl+Y")}},
					{Text: "View", Items: s.viewMenu()},
					{Text: "Help", Items: xent.Menu{item(9, "", "")}},
				}},
				xent.Text{
					Text:     fmt.Sprintf("Last choice: %s | Wrap: %s | Zoom: %d%%", choices[s.choice], wrap, 100+s.zoom*25),
					FontSize: 13,
				},
			}},
		),
		common.Example(
			"A DropDownButton with a menu.",
			common.Demo(
				xent.Elements{
					xent.DropDownButton{
						Text: "Actions",
						Menu: xent.Menu{
							xent.MenuItem{Text: choices[1], Icon: "Mail", OnClick: dropMsg(1)},
							xent.MenuItem{Text: choices[2], Icon: "Forward", OnClick: dropMsg(2)},
							xent.MenuSeparator{},
							xent.MenuItem{Text: choices[3], Icon: "Print", OnClick: dropMsg(3)},
						},
					},
				},
				"Last choice: "+choices[s.dropChoice],
			),
		),
		common.Example(
			"A custom Flyout with LightDismissOverlayMode and lifecycle events.",
			common.Demo(
				xent.Elements{
					xent.Button{Text: "Open Flyout", Flyout: &xent.Flyout{
						Open: s.flyoutOpen, Placement: xent.FlyoutPlacementRight, OverlayMode: xent.LightDismissOverlayOn,
						OnOpening: flyoutEventMsg{}, OnOpened: flyoutMsg(true),
						OnClosing: flyoutEventMsg{}, OnClosed: flyoutMsg(false),
						Content: xent.Elements{
							xent.Text{Text: "Arbitrary controls inside a Flyout.", FontSize: 13},
							xent.Button{Text: "Dismiss", OnClick: flyoutMsg(false)},
						},
					}},
				},
				fmt.Sprintf("Flyout open: %s | Events: %d", open, s.flyoutEvents),
			),
		),
		common.Example(
			"A RepeatButton keeps firing while pressed.",
			common.Demo(
				xent.Elements{xent.Row{Gap: 8, AlignItems: xent.AlignCenter, Children: xent.Elements{
					xent.RepeatButton{Text: "Click and hold", OnClick: repeatMsg{}},
					xent.RepeatButton{
						Text: "Slow repeat", RepeatDelay: 800 * time.Millisecond, RepeatInterval: 300 * time.Millisecond,
						OnClick: repeatMsg{},
					},
				}}},
				fmt.Sprintf("Fired %d time%s", s.repeats, plural),
			),
		),
		common.Example(
			"A HyperlinkButton opens the project page.",
			common.Card(xent.HyperlinkButton{Text: "FluXent on GitHub", URL: "https://github.com/Project-Xent"}),
		),
	}}
}
