package textbox

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

const readonlyLog = `Build log (read-only scrollable)
[1/4] Configure llvm-mingw C23 target
[2/4] Compile xent-core DirectWrite backend
[3/4] Verify WinUI TextBox top alignment
[4/4] Package 60fps composition assets
Done: 0 warnings, 0 errors.`

type nameMsg string
type passwordMsg string
type notesMsg string

type selTextMsg string
type selChangeMsg struct{ start, length int }
type selFiveMsg struct{}
type pasteMsg struct{}

type State struct {
	name     string
	password string
	notes    string
	selText  string
	sel      selChangeMsg
	pastes   int
	selPush  int
}

func New() *State { return &State{selText: "Hello Xent TextBox"} }

func (s *State) Update(msg xent.Msg) xent.Cmd {
	switch m := msg.(type) {
	case nameMsg:
		s.name = string(m)
	case passwordMsg:
		s.password = string(m)
	case notesMsg:
		s.notes = string(m)
	case selTextMsg:
		s.selText = string(m)
	case selChangeMsg:
		s.sel = m
	case selFiveMsg:
		s.sel = selChangeMsg{0, 5}
		s.selPush++
	case pasteMsg:
		s.pastes++
	}
	return nil
}

func (s *State) Leave() { s.selPush = 0 }

func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}

func (s *State) View() xent.Element {
	chars := utf8.RuneCountInString(s.password)
	noteChars := utf8.RuneCountInString(s.notes)
	noteLines := 0
	if s.notes != "" {
		noteLines = 1 + strings.Count(s.notes, "\n")
	}
	var focus any
	if s.selPush > 0 {
		focus = s.selPush
	}
	hello := "Waiting for input…"
	if s.name != "" {
		hello = fmt.Sprintf("Hello, %s!", s.name)
	}
	return xent.Column{Gap: 20, AlignItems: xent.AlignStretch, Children: xent.Elements{
		common.Header("TextBox", "A TextBox posts its content on every edit; the model decides what to keep."),
		common.Example(
			"A simple TextBox.",
			common.Demo(
				xent.Elements{xent.TextBox{
					Placeholder: "Enter your name", Width: 300, Text: s.name,
					OnChange: func(v string) xent.Msg { return nameMsg(v) },
				}},
				hello,
			),
		),
		common.Example(
			"A PasswordBox hides what you type.",
			common.Demo(
				xent.Elements{xent.PasswordBox{
					Placeholder: "Enter a password", Width: 300, Text: s.password,
					OnChange: func(v string) xent.Msg { return passwordMsg(v) },
				}},
				fmt.Sprintf("%d character%s", chars, plural(chars)),
			),
		),
		common.Example(
			"A multiline TextBox.",
			common.Demo(
				xent.Elements{xent.TextBox{
					Placeholder: "Enter notes (Enter inserts a newline)", Width: 380, Height: 120,
					Text: s.notes, Multiline: true,
					OnChange: func(v string) xent.Msg { return notesMsg(v) },
				}},
				fmt.Sprintf("%d character%s, %d line%s", noteChars, plural(noteChars), noteLines, plural(noteLines)),
			),
		),
		common.Example(
			"A read-only multiline TextBox.",
			common.Demo(
				xent.Elements{xent.TextBox{Width: 380, Height: 96, Text: readonlyLog, Multiline: true, ReadOnly: true}},
				"Scrollable read-only log",
			),
		),
		common.Example(
			"Controlled selection and paste notification.",
			common.Demo(
				xent.Elements{xent.Column{Gap: 8, AlignItems: xent.AlignStart, Children: xent.Elements{
					xent.TextBox{
						Placeholder: "Select or paste here", Width: 340, Text: s.selText, Focus: focus,
						SelectionStart: s.sel.start, SelectionLength: s.sel.length,
						OnChange:          func(v string) xent.Msg { return selTextMsg(v) },
						OnSelectionChange: func(start, length int) xent.Msg { return selChangeMsg{start, length} },
						OnPaste:           func(string) xent.Msg { return pasteMsg{} },
					},
					xent.Button{Text: "Select first 5", OnClick: selFiveMsg{}},
				}}},
				fmt.Sprintf("Selection: %d, %d | Pastes: %d", s.sel.start, s.sel.length, s.pastes),
			),
		),
	}}
}
