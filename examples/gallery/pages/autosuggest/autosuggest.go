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

type State struct {
	text      string
	query     string
	submitted bool
}

func New() *State {
	return &State{}
}

func (s *State) Update(msg xent.Msg) {
	switch m := msg.(type) {
	case textMsg:
		s.text = string(m)
	case queryMsg:
		s.query = m.text
		s.submitted = true
	}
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

func (s *State) View() xent.Child {
	status := "Type a city name."
	if s.submitted {
		status = fmt.Sprintf("Submitted: %s", s.query)
	}
	return xent.Column().Gap(20).Items(xent.FlexAlignStretch).Children(
		common.Header(
			"AutoSuggestBox",
			"Typing posts the text; the model filters its data; the next frame's suggestions open the list. Down/Up preview, Enter or the query button submit.",
		),
		common.Example(
			"Prefix search over city names.",
			xent.Column().Gap(12).Children(
				xent.Suggest("Search cities...").
					W(320).
					Text(s.text).
					Items(suggestions(s.text)).
					Icon("Search").
					OnChange(func(t string) xent.Msg { return textMsg(t) }).
					OnQuery(func(t string, _ int) xent.Msg { return queryMsg{text: t} }),
				xent.Text(status).Fontsize(13),
			),
		),
	)
}
