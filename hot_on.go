//go:build hot

package xent

/*
#include "shim.h"
#include <stdlib.h>
*/
import "C"
import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

//go:linkname mainMain main.main
func mainMain()

const packagePath = "github.com/Project-Xent/xent-go"

var module struct {
	loaded bool
	app    *App
	ctx    context.Context
	rt     *runtimeCore
	unhook func() bool
	ready  chan struct{}
	quit   chan struct{}
	gone   chan struct{}
}

func (a *App) run(ctx context.Context) error {
	if !module.loaded {
		return a.runHost(ctx)
	}
	if module.app != nil {
		return errors.New("xent: another App is already running")
	}
	module.app, module.ctx = a, ctx
	close(module.ready)
	<-module.quit
	runtime.Goexit()
	return nil
}

func startModule() bool {
	if module.ready == nil {
		module.ready, module.quit, module.gone = make(chan struct{}), make(chan struct{}), make(chan struct{})
		go func() {
			defer close(module.gone)
			mainMain()
		}()
		select {
		case <-module.ready:
		case <-module.gone:
			sayHot("[hot] main returned without calling App.Run; rejected\n")
		}
	}
	return module.app != nil
}

func sayHot(s string) {
	cs := C.CString(s)
	defer C.free(unsafe.Pointer(cs))
	C.gx_hot_print(cs)
}

func goList(args ...string) (string, error) {
	out, err := exec.Command("go", append([]string{"list"}, args...)...).Output()
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			err = errors.New(strings.TrimSpace(string(exit.Stderr)))
		}
		return "", fmt.Errorf("xent: go list: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}

func prependPath(dir string) {
	os.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func (a *App) runHost(ctx context.Context) error {
	info, ok := debug.ReadBuildInfo()
	if !ok || info.Path == "command-line-arguments" {
		return errors.New("xent: hot reload needs a package path: use go run -tags hot ./path/to/package, not go run -tags hot main.go")
	}
	root, err := goList("-m", "-f", "{{.Dir}}", info.Main.Path)
	if err != nil {
		return err
	}
	self, err := goList("-tags", "hot", "-f", "{{.Dir}}", packagePath)
	if err != nil {
		return err
	}
	prependPath(filepath.Join(self, "..", "fluxent", "build", "mingw", "x86_64", "release"))
	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("xent: %w", err)
	}
	dll := filepath.Join(filepath.Dir(exe), "xent_hot_view.dll")
	build := exec.CommandContext(ctx, "go", "build", "-tags", "hot", "-buildmode=c-shared", "-o", dll, info.Path)
	build.Dir, build.Stdout, build.Stderr = root, os.Stdout, os.Stderr
	if err := build.Run(); err != nil {
		return fmt.Errorf("xent: building the hot module: %w", err)
	}

	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	stop := context.AfterFunc(ctx, func() { C.gx_hot_close() })
	defer stop()
	title, width, height := a.windowConfig()
	var texts [4]*C.uint16_t
	for i, s := range [4]string{
		dll, fmt.Sprintf("go build -tags hot -buildmode=c-shared -o %q %s", dll, info.Path), root, root,
	} {
		text, err := syscall.UTF16FromString(s)
		if err != nil {
			return fmt.Errorf("xent: %w", err)
		}
		texts[i] = (*C.uint16_t)(unsafe.Pointer(&text[0]))
	}
	code := C.gx_hot_run(
		(*C.uint16_t)(unsafe.Pointer(&title[0])), C.int(width), C.int(height), C.int(a.Theme), C.int(a.Backdrop.native()),
		texts[0], texts[1], texts[2], texts[3],
	)
	if ctx.Err() != nil {
		return context.Cause(ctx)
	}
	if code != 0 {
		return fmt.Errorf("xent: hot host exited with code %d", int(code))
	}
	return nil
}

func (rt *runtimeCore) stopped() {
	if rt.crash != nil {
		sayHot(fmt.Sprintf("[hot] panic: %v\n[hot] the window is paused until the next reload\n", rt.crash))
		return
	}
	sayHot(fmt.Sprintf("[hot] %v\n[hot] the window is paused until the next reload\n", rt.err))
}

func previewModel(m Model) (ok bool) {
	defer func() {
		if v := recover(); v != nil {
			sayHot(fmt.Sprintf("[hot] View panicked; rejected: %v\n", newCrash(v)))
			ok = false
		}
	}()
	b := &builder{arena: newArena()}
	b.one(m.View())
	return true
}

func unsubNode(txn uintptr, n *rtNode) {
	if n == nil {
		return
	}
	for _, s := range n.subs {
		if !s.pending {
			gxOff(txn, s.id)
		}
	}
	for _, k := range n.kids {
		unsubNode(txn, k)
	}
}

func restoreHotModel(m Model, data unsafe.Pointer, n C.size_t) bool {
	if data == nil || n == 0 {
		return true
	}
	reset, err := decodeModelBytes(m, C.GoBytes(data, C.int(n)))
	if err != nil {
		sayHot(fmt.Sprintf("[hot] Model decode error: %v\n", err))
		return false
	}
	if report := formatResetReport(reset); report != "" {
		sayHot(report)
	}
	return true
}

func restoreHotTree(rt *runtimeCore, h *C.GxHotHost, keep bool) {
	if !keep || h.tree_data == nil || h.tree_len == 0 {
		return
	}
	tree, err := decodeTreeBytes(C.GoBytes(h.tree_data, C.int(h.tree_len)), rt)
	if err == nil && tree != nil {
		rt.tree = tree
		rt.resub = true
	}
}

func stashHotTree(rt *runtimeCore, h *C.GxHotHost) {
	if txn := gxTxnBegin(rt.scene); txn != 0 {
		unsubNode(txn, rt.tree)
		if res, _ := gxTxnCommit(txn); res != 0 {
			gxResultDestroy(res)
		}
	}
	if raw, err := encodeTreeBytes(rt.tree); err == nil && len(raw) > 0 {
		C.gx_buf_replace(&h.tree_data, &h.tree_len, unsafe.Pointer(&raw[0]), C.size_t(len(raw)))
	}
}

//export xent_go_hot_entry
func xent_go_hot_entry() *C.GxHotMod {
	module.loaded = true
	return C.gx_hot_mod_table()
}

//export gxGoHotDrain
func gxGoHotDrain() {
	if rt := module.rt; rt != nil && !rt.failed() {
		defer rt.guard()
		rt.app.drain()
	}
}

//export gxGoHotExport
func gxGoHotExport(h *C.GxHotHost) {
	if module.app == nil || h == nil {
		return
	}
	raw, err := encodeModelBytes(module.app.Model)
	if err != nil || len(raw) == 0 {
		C.gx_buf_free(&h.model_data, &h.model_len)
		return
	}
	C.gx_buf_replace(&h.model_data, &h.model_len, unsafe.Pointer(&raw[0]), C.size_t(len(raw)))
}

//export gxGoHotPreflight
func gxGoHotPreflight(modelData unsafe.Pointer, modelLen C.size_t) C.bool {
	return C.bool(startModule() && restoreHotModel(module.app.Model, modelData, modelLen) && previewModel(module.app.Model))
}

//export gxGoHotAttach
func gxGoHotAttach(h *C.GxHotHost, keep C.bool) {
	if h == nil || !startModule() {
		return
	}
	app, flux := module.app, uintptr(unsafe.Pointer(h.flux))
	rt, err := newRuntimeCore(app, flux, uintptr(unsafe.Pointer(h.host)))
	if err != nil {
		sayHot(fmt.Sprintf("[hot] %v\n", err))
		return
	}
	app.open(module.ctx, flux)
	module.unhook = context.AfterFunc(module.ctx, app.requestClose)
	restoreHotTree(rt, h, bool(keep))
	C.gx_buf_free(&h.tree_data, &h.tree_len)
	module.rt = rt
	func() {
		defer rt.guard()
		app.exec(app.Init, nil)
	}()
	if bool(h.running) {
		rt.frame()
	} else {
		rt.wake()
	}
}

//export gxGoHotDetach
func gxGoHotDetach(h *C.GxHotHost, keep C.bool) {
	rt := module.rt
	if rt == nil {
		return
	}
	module.rt = nil
	module.unhook()
	rt.app.shut()
	if rt.tree != nil {
		if bool(keep) && !rt.failed() {
			stashHotTree(rt, h)
		} else {
			rt.dropTree(rt.tree)
		}
	}
	rt.close()
	close(module.quit)
	select {
	case <-module.gone:
	case <-time.After(time.Second):
	}
}

//export gxGoHotFrame
func gxGoHotFrame() {
	if module.rt != nil {
		module.rt.frame()
	}
}
