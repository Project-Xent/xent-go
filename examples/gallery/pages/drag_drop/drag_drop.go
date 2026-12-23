package drag_drop

import (
	"os"
	"strings"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

var outcomes = map[xent.DropOperation]string{
	xent.DropOperationNone: "Last drag was cancelled.",
	xent.DropOperationCopy: "Last drag was copied.",
	xent.DropOperationMove: "Last drag was moved.",
	xent.DropOperationLink: "Last drag was linked.",
}

type hoverMsg bool
type filesMsg []string
type textMsg string
type doneMsg xent.DropOperation

type State struct {
	hover   bool
	files   bool
	dropped string
	hasDrop bool
	done    xent.DropOperation
}

func New() *State { return &State{} }

func (s *State) Update(msg xent.Msg) xent.Cmd {
	switch m := msg.(type) {
	case hoverMsg:
		s.hover = bool(m)
	case filesMsg:
		s.dropped = strings.Join(m, "\n")
		s.hasDrop = true
		s.files = true
	case textMsg:
		s.dropped = string(m)
		s.hasDrop = true
		s.files = false
	case doneMsg:
		s.done = xent.DropOperation(m)
	}
	return nil
}

func completed(done xent.DropOperation) string {
	if text := outcomes[done]; text != "" {
		return text
	}
	return "Drag a card into Explorer, another app, or the target above."
}

func source(label, text string, files ...string) xent.Element {
	return xent.Column{
		DragText: text, DragFiles: files,
		OnDragCompleted: func(d xent.DropOperation) xent.Msg { return doneMsg(d) },
		Children:        xent.Elements{common.Card(xent.Text{Text: label, FontSize: 14})},
	}
}

func (s *State) View() xent.Element {
	prompt := "Drag files from Explorer or text from another app onto this card."
	if s.hover {
		prompt = "Release to drop."
	}
	result := "Nothing dropped yet."
	if s.hasDrop {
		result = s.dropped
	}
	kindLabel := "Text:"
	if s.files {
		kindLabel = "Files:"
	}
	exe, _ := os.Executable()
	target := xent.Column{
		DropOperation: xent.DropOperationCopy,
		OnDragHover:   func(v bool) xent.Msg { return hoverMsg(v) },
		OnDropFiles:   func(paths []string) xent.Msg { return filesMsg(paths) },
		OnDropText:    func(t string) xent.Msg { return textMsg(t) },
		Children: xent.Elements{
			xent.Card{Gap: new(12.0), AlignItems: xent.AlignStretch, Children: xent.Elements{
				xent.Text{Text: prompt, FontSize: 14, FontWeight: xent.FontWeightSemiBold},
				xent.Text{Text: kindLabel, FontSize: 12},
				xent.Text{Text: result, FontSize: 14},
			}},
		},
	}
	return xent.Column{Gap: 20, AlignItems: xent.AlignStretch, Children: xent.Elements{
		common.Header(
			"Drag and drop",
			"OLE drag and drop: drop targets, drag sources, and the system drag image.",
		),
		common.Example("A drop target that copies files or text.", target),
		common.Example(
			"Drag sources. The file card offers this gallery's executable.",
			xent.Column{Gap: 12, AlignItems: xent.AlignStart, Children: xent.Elements{
				xent.Row{Gap: 12, Children: xent.Elements{
					source("Drag this text", "Hello from Xent"),
					source("Drag this program file", "", exe),
				}},
				xent.Text{Text: completed(s.done), FontSize: 14},
			}},
		),
	}}
}
