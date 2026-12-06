package drag_drop

import (
	"os"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

var lines = [...]string{
	"Last drag was cancelled.",
	"Last drag was copied.",
	"Last drag was moved.",
	"Last drag was linked.",
}

type hoverMsg bool
type filesMsg string
type textMsg string
type doneMsg int

type State struct {
	hover   bool
	files   bool
	dropped string
	hasDrop bool
	done    int
}

func New() *State {
	return &State{done: -1}
}

func (s *State) Update(msg xent.Msg) {
	switch m := msg.(type) {
	case hoverMsg:
		s.hover = bool(m)
	case filesMsg:
		s.dropped = string(m)
		s.hasDrop = true
		s.files = true
	case textMsg:
		s.dropped = string(m)
		s.hasDrop = true
		s.files = false
	case doneMsg:
		s.done = int(m)
	}
}

func completed(done int) string {
	if done >= 0 && done < len(lines) {
		return lines[done]
	}
	return "Drag a card into Explorer, another app, or the target above."
}

func source(label, text, files string) xent.Child {
	return xent.Column().
		Dragtext(text).
		Dragfiles(files).
		OnDragcompleted(func(d int) xent.Msg { return doneMsg(d) }).
		Child(common.Card(xent.Text(label).Fontsize(14)))
}

func (s *State) View() xent.Child {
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
	target := xent.Column().
		Drop(xent.DropOperationCopy).
		OnDraghover(func(v bool) xent.Msg { return hoverMsg(v) }).
		OnDropfiles(func(t string) xent.Msg { return filesMsg(t) }).
		OnDroptext(func(t string) xent.Msg { return textMsg(t) }).
		Child(xent.Card().Gap(12).Items(xent.FlexAlignStretch).Children(
			xent.Text(prompt).Fontsize(14).Fontweight(xent.FontWeightSemiBold),
			xent.Text(kindLabel).Fontsize(12),
			xent.Text(result).Fontsize(14),
		))
	return xent.Column().Gap(20).Items(xent.FlexAlignStretch).Children(
		common.Header(
			"Drag and drop",
			"OLE drag and drop: drop targets, drag sources, and the system drag image.",
		),
		common.Example("A drop target that copies files or text.", target),
		common.Example(
			"Drag sources. The file card offers this gallery's executable.",
			xent.Column().Gap(12).Items(xent.FlexAlignStart).Children(
				xent.Row().Gap(12).Children(
					source("Drag this text", "Hello from Xent", ""),
					source("Drag this program file", "", exe),
				),
				xent.Text(completed(s.done)).Fontsize(14),
			),
		),
	)
}
