package xent_test

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/Project-Xent/xent-go"
)

type add int

type Counter struct{ N int }

func (c *Counter) Update(msg xent.Msg) xent.Cmd {
	switch msg := msg.(type) {
	case add:
		c.N += int(msg)
	}
	return nil
}

func (c *Counter) View() xent.Element {
	return xent.Column{Gap: 8, Padding: xent.All(24), Children: xent.Elements{
		xent.Text{Text: fmt.Sprintf("Count: %d", c.N)},
		xent.Button{Text: "Add one", OnClick: add(1)},
	}}
}

func Example() {
	app := &xent.App{Title: "Counter", Model: &Counter{}}
	if err := app.Run(context.Background()); err != nil {
		log.Fatal(err)
	}
}

func ExampleApp_Send() {
	app := &xent.App{Model: &Counter{}}
	go func() {
		for range time.Tick(time.Second) {
			app.Send(add(1))
		}
	}()
	if err := app.Run(context.Background()); err != nil {
		log.Fatal(err)
	}
}

type fetched struct {
	status string
	err    error
}

func ExampleDo() {
	fetch := func(url string) xent.Cmd {
		return xent.Do(func(ctx context.Context) xent.Msg {
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
			if err != nil {
				return fetched{err: err}
			}
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				return fetched{err: err}
			}
			defer resp.Body.Close()
			return fetched{status: resp.Status}
		})
	}
	app := &xent.App{Model: &Counter{}, Init: fetch("https://example.com")}
	if err := app.Run(context.Background()); err != nil {
		log.Fatal(err)
	}
}

type (
	queryChanged string
	results      []string
)

type Search struct {
	query string
	found []string
}

func (s *Search) Update(msg xent.Msg) xent.Cmd {
	switch msg := msg.(type) {
	case queryChanged:
		s.query = string(msg)
		return xent.Latest("search", func(ctx context.Context) xent.Msg {
			select {
			case <-time.After(300 * time.Millisecond):
				return results{"first match for " + string(msg)}
			case <-ctx.Done():
				return nil
			}
		})
	case results:
		s.found = msg
	}
	return nil
}

func (s *Search) View() xent.Element {
	return xent.Column{Children: xent.Elements{
		xent.TextBox{Text: s.query, OnChange: func(text string) xent.Msg { return queryChanged(text) }},
		xent.Text{Text: fmt.Sprint(s.found)},
	}}
}

// Each keystroke cancels the search the previous one started.
func ExampleLatest() {
	app := &xent.App{Model: &Search{}}
	if err := app.Run(context.Background()); err != nil {
		log.Fatal(err)
	}
}

type side struct {
	right bool
	msg   xent.Msg
}

type Pair struct{ left, right Counter }

func (p *Pair) lift(right bool) func(xent.Msg) xent.Msg {
	return func(msg xent.Msg) xent.Msg { return side{right, msg} }
}

func (p *Pair) Update(msg xent.Msg) xent.Cmd {
	m, ok := msg.(side)
	if !ok {
		return nil
	}
	child := &p.left
	if m.right {
		child = &p.right
	}
	return xent.MapCmd(child.Update(m.msg), p.lift(m.right))
}

func (p *Pair) View() xent.Element {
	return xent.Row{Gap: 24, Children: xent.Elements{
		xent.Map(p.left.View(), p.lift(false)),
		xent.Map(p.right.View(), p.lift(true)),
	}}
}

// Two counters live in one model; Map and MapCmd say which one a message is for.
func ExampleMap() {
	app := &xent.App{Model: &Pair{}}
	if err := app.Run(context.Background()); err != nil {
		log.Fatal(err)
	}
}

type selected int

type People struct {
	names   []string
	current int
}

func (p *People) Update(msg xent.Msg) xent.Cmd {
	if i, ok := msg.(selected); ok {
		p.current = int(i)
	}
	return nil
}

func (p *People) View() xent.Element {
	return xent.ListView{
		Grow:          1,
		Count:         len(p.names),
		ItemHeight:    40,
		SelectedIndex: p.current,
		OnSelect:      func(i int) xent.Msg { return selected(i) },
		Item:          func(i int) xent.Element { return xent.Text{Text: p.names[i]} },
	}
}

// Item is only called for the rows on screen.
func ExampleListView() {
	app := &xent.App{Model: &People{names: []string{"Ada", "Grace", "Alan"}}}
	if err := app.Run(context.Background()); err != nil {
		log.Fatal(err)
	}
}

// The chart is only rebuilt when the number of points changes.
func ExampleMemo() {
	points := []float64{3, 1, 4, 1, 5}
	_ = xent.Memo{
		Deps: len(points),
		Build: func() xent.Element {
			bars := make(xent.Elements, len(points))
			for i, v := range points {
				bars[i] = xent.ProgressBar{Key: i, Max: 5, Value: v}
			}
			return xent.Column{Gap: 4, Children: bars}
		},
	}
}
