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

type State struct {
	name     string
	password string
	notes    string
}

func New() *State { return &State{} }

func (s *State) Update(msg xent.Msg) {
	switch m := msg.(type) {
	case nameMsg:
		s.name = string(m)
	case passwordMsg:
		s.password = string(m)
	case notesMsg:
		s.notes = string(m)
	}
}

func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}

func (s *State) View() xent.Child {
	chars := utf8.RuneCountInString(s.password)
	noteChars := utf8.RuneCountInString(s.notes)
	noteLines := 0
	if s.notes != "" {
		noteLines = 1 + strings.Count(s.notes, "\n")
	}
	hello := "Waiting for input…"
	if s.name != "" {
		hello = fmt.Sprintf("Hello, %s!", s.name)
	}
	return xent.Column().Gap(20).Items(xent.FlexAlignStretch).Children(
		common.Header("TextBox", "A TextBox posts its content on every edit; the model decides what to keep."),
		common.Example(
			"A simple TextBox.",
			common.Demo(
				[]xent.Child{xent.Textbox("Enter your name").W(300).Text(s.name).OnChange(func(v string) xent.Msg { return nameMsg(v) })},
				hello,
			),
		),
		common.Example(
			"A PasswordBox hides what you type.",
			common.Demo(
				[]xent.Child{xent.Password("Enter a password").W(300).Text(s.password).OnChange(func(v string) xent.Msg { return passwordMsg(v) })},
				fmt.Sprintf("%d character%s", chars, plural(chars)),
			),
		),
		common.Example(
			"A multiline TextBox.",
			common.Demo(
				[]xent.Child{xent.Textbox("Enter notes (Enter inserts a newline)").W(380).H(120).Text(s.notes).Multiline(true).OnChange(func(v string) xent.Msg { return notesMsg(v) })},
				fmt.Sprintf("%d character%s, %d line%s", noteChars, plural(noteChars), noteLines, plural(noteLines)),
			),
		),
		common.Example(
			"A read-only multiline TextBox.",
			common.Demo(
				[]xent.Child{xent.Textbox("").W(380).H(96).Text(readonlyLog).Multiline(true).Readonly(true)},
				"Scrollable read-only log",
			),
		),
	)
}
