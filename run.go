//go:build !hot

package xent

import (
	"context"
	"errors"
	"runtime"
	"sync/atomic"
)

var running atomic.Bool

func (a *App) run(ctx context.Context) error {
	if !running.CompareAndSwap(false, true) {
		return errors.New("xent: another App is already running")
	}
	defer running.Store(false)
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	title, width, height := a.windowConfig()
	flux := gxAppCreate(title, width, height, int(a.Theme), a.Backdrop.native())
	if flux == 0 {
		return errors.New("xent: cannot create the window")
	}
	host := gxAppAttachHost(flux)
	if host == 0 {
		gxAppDestroyAll(flux, 0)
		return errors.New("xent: cannot attach the control host to the window")
	}
	defer gxAppDestroyAll(flux, host)

	rt, err := newRuntimeCore(a, flux, host)
	if err != nil {
		return err
	}
	defer rt.close()
	a.open(ctx, flux)
	defer a.shut()
	stop := context.AfterFunc(ctx, a.requestClose)
	defer stop()
	a.exec(a.Init, nil)

	gxAppRunLoop(flux, rt.rtHandle)
	switch {
	case rt.crash != nil:
		panic(rt.crash)
	case rt.err != nil:
		return rt.err
	case ctx.Err() != nil:
		return context.Cause(ctx)
	}
	return nil
}

func (rt *runtimeCore) stopped() { rt.app.requestClose() }
