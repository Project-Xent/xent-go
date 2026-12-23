package autosuggest

import (
	"fmt"
	"strings"

	"github.com/Project-Xent/xent-go"
	"github.com/Project-Xent/xent-go/examples/gallery/common"
)

var cities = [...]string{
	"Amsterdam", "Athens", "Auckland", "Bangkok", "Barcelona", "Beijing", "Berlin", "Boston", "Brussels", "Budapest",
	"Cairo", "Chicago", "Dublin", "Helsinki", "Istanbul", "Jakarta", "Lisbon", "London", "Madrid", "Melbourne",
	"Mumbai", "Munich", "Nairobi", "Oslo", "Paris", "Prague", "Rome", "Seattle", "Seoul", "Shanghai", "Singapore",
	"Stockholm", "Sydney", "Tokyo", "Toronto", "Vienna", "Warsaw", "Zurich",
}

type textMsg string
type queryMsg struct {
	text string
}

type openMsg bool

type State struct {
	text      string
	query     string
	submitted bool
	open      bool
}

func New() *State {
	return &State{}
}

func (s *State) Update(msg xent.Msg) xent.Cmd {
	switch m := msg.(type) {
	case textMsg:
		s.text = string(m)
	case queryMsg:
		s.query = m.text
		s.submitted = true
	case openMsg:
		s.open = bool(m)
	}
	return nil
}

func suggestions(query string) []string {
	if query == "" {
		return nil
	}
	lowered := strings.ToLower(query)
	var out []string
	for _, c := range cities {
		if !strings.HasPrefix(strings.ToLower(c), lowered) {
			continue
		}
		out = append(out, c)
		if len(out) == 8 {
			return out
		}
	}
	return out
}

func (s *State) View() xent.Element {
	status := "Type a city name."
	if s.submitted {
		status = fmt.Sprintf("Submitted: %s", s.query)
	}
	return xent.Column{Gap: 20, AlignItems: xent.AlignStretch, Children: xent.Elements{
		common.Header(
			"AutoSuggestBox",
			"Typing posts the text; the model filters its data; the next frame's suggestions open the list. Down/Up preview, Enter or the query button submit.",
		),
		common.Example(
			"Prefix search over city names.",
			xent.Column{Gap: 12, Children: xent.Elements{
				xent.AutoSuggestBox{
					Placeholder: "Search cities...", Width: 320, Text: s.text, Items: suggestions(s.text),
					Icon: "Search", MaxSuggestionHeight: 200, Open: s.open,
					OnOpen:   func(v bool) xent.Msg { return openMsg(v) },
					OnChange: func(t string) xent.Msg { return textMsg(t) },
					OnQuery:  func(t string, _ int) xent.Msg { return queryMsg{text: t} },
				},
				xent.Text{Text: status, FontSize: 13},
				xent.Text{Text: fmt.Sprintf("List open: %t", s.open), FontSize: 13},
			}},
		),
	}}
}
