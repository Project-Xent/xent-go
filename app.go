// Package xent builds native Windows user interfaces from plain Go values.
//
// A program is a Model: Update changes it in response to messages, and View
// describes the window for its current state. App runs the model in a window.
package xent

import (
	"context"
	"errors"
	"fmt"
	"runtime/debug"
	"sync"
	"syscall"
)

// Msg is anything a Model reacts to. Element handlers, commands and App.Send
// all deliver messages to Update.
type Msg any

// Model is the state of a program or of one of its parts.
//
// Update and View are only ever called on the window's goroutine, so a model
// needs no locks. Update may return nil when there is nothing else to do.
type Model interface {
	Update(msg Msg) Cmd
	View() Element
}

// App describes a window and the model it shows. Model is required; the zero
// value of every other field selects a default.
type App struct {
	Title         string
	Width, Height int
	Theme         Theme
	Backdrop      Backdrop
	Model         Model

	// Init runs once, before the first frame.
	Init Cmd

	mu     sync.Mutex
	flux   uintptr
	closed bool
	inbox  []envelope
	latest map[any]*flight
	ctx    context.Context
	cancel context.CancelFunc
}

type envelope struct {
	msg  Msg
	lift func(Msg) Msg
	from *flight
}

type flight struct {
	key    any
	cancel context.CancelFunc
}

// CommitError reports that the native layer rejected a frame.
type CommitError struct {
	Stage, Code, Op int
}

func (e *CommitError) Error() string {
	return fmt.Sprintf("xent: commit failed at stage %d with error %d on operation %d", e.Stage, e.Code, e.Op)
}

type crash struct {
	value any
	stack []byte
}

func newCrash(value any) *crash { return &crash{value, debug.Stack()} }

func (c *crash) Error() string { return fmt.Sprintf("%v\n\noriginal stack:\n%s", c.value, c.stack) }

func (c *crash) Unwrap() error {
	err, _ := c.value.(error)
	return err
}

// Run opens the window and blocks until it closes. It returns nil when the user
// closes the window or a Quit command runs, and the cause of ctx when ctx ends
// first. A panic in Update or View is raised again from Run. Only one App can
// run at a time.
func (a *App) Run(ctx context.Context) error {
	if a.Model == nil {
		return errors.New("xent: App.Model is nil")
	}
	if ctx.Err() != nil {
		return context.Cause(ctx)
	}
	return a.run(ctx)
}

// Send delivers msg to Update. It may be called from any goroutine. Messages
// sent before Run wait for the window; those sent after it closes are dropped.
func (a *App) Send(msg Msg) {
	if msg != nil {
		a.post(envelope{msg: msg})
	}
}

func (a *App) post(e envelope) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.closed {
		return
	}
	a.inbox = append(a.inbox, e)
	if a.flux != 0 {
		gxWake(a.flux)
	}
}

func (a *App) requestClose() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.flux != 0 {
		gxAppClose(a.flux)
	}
}

func (a *App) open(ctx context.Context, flux uintptr) {
	a.ctx, a.cancel = context.WithCancel(ctx)
	a.latest = map[any]*flight{}
	a.mu.Lock()
	a.flux, a.closed = flux, false
	a.mu.Unlock()
}

func (a *App) shut() {
	a.cancel()
	a.mu.Lock()
	a.flux, a.closed, a.inbox = 0, true, nil
	a.mu.Unlock()
}

func (a *App) drain() bool {
	a.mu.Lock()
	pending := a.inbox
	a.inbox = nil
	a.mu.Unlock()
	updated := false
	for _, e := range pending {
		if e.from != nil {
			if a.latest[e.from.key] != e.from {
				continue
			}
			delete(a.latest, e.from.key)
		}
		if e.msg != nil && e.lift != nil {
			e.msg = e.lift(e.msg)
		}
		if e.msg == nil {
			continue
		}
		updated = true
		a.exec(a.Model.Update(e.msg), nil)
	}
	return updated
}

func (a *App) exec(cmd Cmd, lift func(Msg) Msg) {
	if cmd != nil {
		cmd.exec(a, lift)
	}
}

func (a *App) windowConfig() ([]uint16, int, int) {
	title, width, height := a.Title, a.Width, a.Height
	if title == "" {
		title = "Xent"
	}
	if width <= 0 {
		width = 960
	}
	if height <= 0 {
		height = 640
	}
	text, err := syscall.UTF16FromString(title)
	if err != nil {
		text = []uint16{0}
	}
	return text, width, height
}

// Cmd is work requested by Update: something to run in the background, or an
// action on the window. The nil Cmd does nothing.
type Cmd interface {
	exec(a *App, lift func(Msg) Msg)
}

type (
	doCmd     func(ctx context.Context) Msg
	cancelCmd struct{ key any }
	batchCmd  []Cmd
	quitCmd   struct{}
	latestCmd struct {
		key any
		f   func(ctx context.Context) Msg
	}
	mapCmd struct {
		cmd  Cmd
		lift func(Msg) Msg
	}
	backdropCmd Backdrop
)

// Do runs f on a new goroutine and delivers its result to Update, unless the
// result is nil. ctx is cancelled when the window closes. f must not touch the
// model; copy the values it needs before calling Do.
func Do(f func(ctx context.Context) Msg) Cmd { return doCmd(f) }

// Latest is like Do, but starting it cancels the previous Latest with the same
// key and drops that one's result, even if it has already arrived. Keys are
// shared by the whole App.
func Latest(key any, f func(ctx context.Context) Msg) Cmd { return latestCmd{key, f} }

// Cancel cancels the running Latest with the given key, if there is one.
func Cancel(key any) Cmd { return cancelCmd{key} }

// Batch starts several commands in order. It does not wait for one to finish
// before starting the next.
func Batch(cmds ...Cmd) Cmd { return batchCmd(cmds) }

// Quit closes the window.
func Quit() Cmd { return quitCmd{} }

// SetBackdrop changes the material behind the window.
func SetBackdrop(b Backdrop) Cmd { return backdropCmd(b) }

// MapCmd converts the messages of type M produced by cmd with f, as Map does
// for an Element.
func MapCmd[M any](cmd Cmd, f func(M) Msg) Cmd {
	if cmd == nil {
		return nil
	}
	return mapCmd{cmd, liftOf("xent.MapCmd", f)}
}

func (f doCmd) exec(a *App, lift func(Msg) Msg) {
	ctx := a.ctx
	go func() {
		if msg := f(ctx); msg != nil {
			a.post(envelope{msg: msg, lift: lift})
		}
	}()
}

func (c latestCmd) exec(a *App, lift func(Msg) Msg) {
	cancelCmd{c.key}.exec(a, nil)
	ctx, cancel := context.WithCancel(a.ctx)
	fl := &flight{c.key, cancel}
	a.latest[c.key] = fl
	go func() {
		defer cancel()
		a.post(envelope{msg: c.f(ctx), lift: lift, from: fl})
	}()
}

func (c cancelCmd) exec(a *App, _ func(Msg) Msg) {
	if fl := a.latest[c.key]; fl != nil {
		fl.cancel()
		delete(a.latest, c.key)
	}
}

func (c batchCmd) exec(a *App, lift func(Msg) Msg) {
	for _, cmd := range c {
		a.exec(cmd, lift)
	}
}

func (quitCmd) exec(a *App, _ func(Msg) Msg) { a.requestClose() }

func (c backdropCmd) exec(a *App, _ func(Msg) Msg) { gxSetBackdrop(a.flux, Backdrop(c).native()) }

func (c mapCmd) exec(a *App, outer func(Msg) Msg) {
	lift := c.lift
	if outer != nil {
		lift = func(msg Msg) Msg {
			if msg = c.lift(msg); msg == nil {
				return nil
			}
			return outer(msg)
		}
	}
	c.cmd.exec(a, lift)
}
