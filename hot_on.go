//go:build hot

package xent

/*
#include "shim.h"
#include <stdlib.h>
*/
import "C"
import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/cgo"
	"strings"
	"unsafe"
)

type hotHooks struct {
	newModel  func() any
	updateFn  func(any, any)
	viewFn    func(any, *arena) uint32
	preflight func(any) bool
}

type Runner struct {
	win    Window
	pkgDir string
}

var (
	registeredHot *hotHooks
	activeHotRT   *runtimeCore
	activeModel   any
)

func newNodeStateHandle(st *nodeState) cgo.Handle {
	return cgo.NewHandle(st)
}

func toXtkCtrl(v uint64) C.XtkCtrl {
	return C.XtkCtrl(v)
}

func runHotPreflight[A App](model any) (ok bool) {
	ok = true
	defer func() {
		if r := recover(); r != nil {
			sayHot(fmt.Sprintf("[hot] View panic rejected: %v\n", r))
			ok = false
		}
	}()
	var c Child
	withBuild(newArena(), nil, func() {
		c = model.(A).View()
	})
	if c == nil {
		sayHot("[hot] View returned nil; rejected\n")
		return false
	}
	return true
}

func Hot[A App](win Window, pkgDir string, init func() A) *Runner {
	registeredHot = &hotHooks{
		newModel:  func() any { return init() },
		updateFn:  func(model any, raw any) { model.(A).Update(raw) },
		viewFn:    func(model any, a *arena) uint32 { return callHotView[A](model, a) },
		preflight: runHotPreflight[A],
	}
	return &Runner{win: win, pkgDir: pkgDir}
}

func callHotView[A App](model any, a *arena) uint32 {
	var c Child
	withBuild(a, nil, func() {
		c = model.(A).View()
	})
	if c == nil {
		panic("View returned nil")
	}
	return c.asEl().id
}

func sayHot(s string) {
	cs := C.CString(s)
	defer C.free(unsafe.Pointer(cs))
	C.gx_hot_print(cs)
}

func findModRoot() string {
	dir, err := os.Getwd()
	if err != nil {
		return "."
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "."
		}
		dir = parent
	}
}

func ensureDevPath(modRoot string) {
	devDir := filepath.Clean(filepath.Join(modRoot, "..", "fluxent", "build", "mingw", "x86_64", "release"))
	cur := os.Getenv("PATH")
	if !strings.Contains(strings.ToLower(cur), strings.ToLower(devDir)) {
		os.Setenv("PATH", devDir+string(os.PathListSeparator)+cur)
	}
}

func (r *Runner) Run() int {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	modRoot := findModRoot()
	ensureDevPath(modRoot)
	exePath, err := os.Executable()
	if err != nil {
		exePath = filepath.Join(modRoot, "app.exe")
	}
	dllPath := filepath.Join(filepath.Dir(exePath), "xent_hot_view.dll")
	pkg := r.pkgDir
	if !strings.HasPrefix(pkg, ".") {
		pkg = "./" + filepath.ToSlash(pkg)
	}
	buildArgs := []string{"build", "-tags", "hot", "-buildmode=c-shared", "-o", dllPath, pkg}
	cmd := exec.Command("go", buildArgs...)
	cmd.Dir = modRoot
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "[hot] initial build failed: %v\n", err)
		return 1
	}

	buildCmd := fmt.Sprintf("go build -tags hot -buildmode=c-shared -o %q %s", dllPath, pkg)
	watchDir := filepath.Clean(filepath.Join(modRoot, r.pkgDir))
	w := normalizeWindow(r.win)
	title := utf16Ptr(w.Title)
	modW := utf16Ptr(dllPath)
	buildW := utf16Ptr(buildCmd)
	watchW := utf16Ptr(watchDir)
	dirW := utf16Ptr(modRoot)

	return int(C.gx_hot_run(
		(*C.uint16_t)(unsafe.Pointer(&title[0])),
		C.int(w.Width),
		C.int(w.Height),
		C.int(w.Theme),
		toCBackdrop(w.Backdrop),
		(*C.uint16_t)(unsafe.Pointer(&modW[0])),
		(*C.uint16_t)(unsafe.Pointer(&buildW[0])),
		(*C.uint16_t)(unsafe.Pointer(&watchW[0])),
		(*C.uint16_t)(unsafe.Pointer(&dirW[0])),
	))
}

func unsubNode(txn *C.XtkTxn, n *rtNode) {
	if n == nil {
		return
	}
	for _, s := range n.subs {
		if !s.pending {
			C.gx_off(txn, s.id)
		}
	}
	for _, k := range n.kids {
		unsubNode(txn, k)
	}
}

//export xent_go_hot_entry
func xent_go_hot_entry() *C.GxHotMod {
	return C.gx_hot_mod_table()
}

//export gxGoHotDrain
func gxGoHotDrain() {
	if activeHotRT != nil {
		activeHotRT.drain()
	}
}

//export gxGoHotExport
func gxGoHotExport(h *C.GxHotHost) {
	if activeModel == nil || h == nil {
		return
	}
	raw, err := encodeModelBytes(activeModel)
	if err != nil {
		C.gx_buf_free(&h.model_data, &h.model_len)
		return
	}
	var p unsafe.Pointer
	if len(raw) > 0 {
		p = unsafe.Pointer(&raw[0])
	}
	C.gx_buf_replace(&h.model_data, &h.model_len, p, C.size_t(len(raw)))
}

//export gxGoHotPreflight
func gxGoHotPreflight(modelData unsafe.Pointer, modelLen C.size_t) C.bool {
	if registeredHot == nil {
		return C.bool(false)
	}
	m := registeredHot.newModel()
	if modelData != nil && modelLen > 0 {
		raw := C.GoBytes(modelData, C.int(modelLen))
		if _, err := decodeModelBytes(m, raw); err != nil {
			sayHot(fmt.Sprintf("[hot] Model decode error: %v\n", err))
			return C.bool(false)
		}
	}
	return C.bool(registeredHot.preflight(m))
}

func restoreHotModel(m any, h *C.GxHotHost) {
	if h.model_data == nil || h.model_len == 0 {
		return
	}
	raw := C.GoBytes(h.model_data, C.int(h.model_len))
	reset, err := decodeModelBytes(m, raw)
	if err != nil {
		sayHot(fmt.Sprintf("[hot] Model migration error: %v\n", err))
		return
	}
	if report := formatResetReport(reset); report != "" {
		sayHot(report)
	}
}

func restoreHotTree(rt *runtimeCore, h *C.GxHotHost, keep bool) {
	if !keep || h.tree_data == nil || h.tree_len == 0 {
		return
	}
	treeBytes := C.GoBytes(h.tree_data, C.int(h.tree_len))
	tree, err := decodeTreeBytes(treeBytes, rt)
	if err == nil && tree != nil {
		rt.tree = tree
		rt.resub = true
	}
}

func stashHotTree(rt *runtimeCore, h *C.GxHotHost, tree *rtNode) {
	if txn := C.gx_txn_begin(rt.scene); txn != nil {
		unsubNode(txn, tree)
		var diag [3]C.int32_t
		if res := C.gx_txn_commit(txn, &diag[0]); res != nil {
			C.gx_batchresult_destroy(res)
		} else {
			C.gx_txn_abort(txn)
		}
	}
	if raw, err := encodeTreeBytes(tree); err == nil && len(raw) > 0 {
		C.gx_buf_replace(&h.tree_data, &h.tree_len, unsafe.Pointer(&raw[0]), C.size_t(len(raw)))
	}
}

//export gxGoHotAttach
func gxGoHotAttach(h *C.GxHotHost, keep C.bool) {
	if registeredHot == nil || h == nil {
		return
	}
	m := registeredHot.newModel()
	restoreHotModel(m, h)
	activeModel = m
	rt := newRuntimeCore(
		h.flux,
		h.host,
		func(raw any) { registeredHot.updateFn(activeModel, raw) },
		func(a *arena) uint32 { return registeredHot.viewFn(activeModel, a) },
	)
	restoreHotTree(rt, h, bool(keep))
	C.gx_buf_free(&h.tree_data, &h.tree_len)
	activeHotRT = rt
	if bool(h.running) {
		rt.frame()
	} else {
		rt.wake()
	}
}

//export gxGoHotDetach
func gxGoHotDetach(h *C.GxHotHost, keep C.bool) {
	if activeHotRT == nil {
		return
	}
	rt := activeHotRT
	activeHotRT = nil
	liveAppPtrLockClear()
	rt.drain()
	tree := rt.tree
	if bool(keep) && tree != nil {
		stashHotTree(rt, h, tree)
	} else if tree != nil {
		rt.dropTree(tree)
	}
	rt.close()
	activeModel = nil
}

//export gxGoHotFrame
func gxGoHotFrame() {
	if activeHotRT != nil {
		activeHotRT.frame()
	}
}

func liveAppPtrLockClear() {
	setLiveApp(nil)
}
