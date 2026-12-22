package xent

import (
	"runtime"
	"sync"
	"syscall"
	"unsafe"
)

const (
	cXTK_REF_NONE     uint32 = 0
	cXTK_REF_EXISTING uint32 = 1
	cXTK_REF_LOCAL    uint32 = 2

	cXTK_VALUE_NONE     uint8 = 0
	cXTK_VALUE_BOOL     uint8 = 1
	cXTK_VALUE_I32      uint8 = 2
	cXTK_VALUE_F32      uint8 = 3
	cXTK_VALUE_F64      uint8 = 4
	cXTK_VALUE_ENUM     uint8 = 5
	cXTK_VALUE_COLOR    uint8 = 6
	cXTK_VALUE_STRING   uint8 = 7
	cXTK_VALUE_RESOURCE uint8 = 8
	cXTK_VALUE_BYTES    uint8 = 9

	cXTK_EVENT_REALIZE          uint32 = 19
	cXTK_EVENT_CAUSE_USER       uint32 = 1
	cXTK_EVENT_CONTINUE         uint32 = 0
	cXTK_EVENT_HANDLED          uint32 = 1 << 0
	cXTK_EVENT_PREVENT_DEFAULT  uint32 = 1 << 1
	cXTK_EVENT_STOP_PROPAGATION uint32 = 1 << 2

	cXTK_KEY_MOD_NONE   uint32 = 0
	cXTK_KEY_MOD_SHIFT  uint32 = 1 << 0
	cXTK_KEY_MOD_CTRL   uint32 = 1 << 1
	cXTK_KEY_MOD_ALT    uint32 = 1 << 2
	cXTK_KEY_MOD_META   uint32 = 1 << 3
	cXTK_KEY_MOD_REPEAT uint32 = 1 << 4

	cFLUX_BACKDROP_NONE     int64 = 0
	cFLUX_BACKDROP_MICA     int64 = 1
	cFLUX_BACKDROP_MICA_ALT int64 = 2
	cFLUX_BACKDROP_ACRYLIC  int64 = 3

	cXTK_MIRROR_MAX    = 2
	cXTK_LOCAL_INVALID = uint32(0xffffffff)

	cXTK_PROP_GROUPS            uint32 = 160
	cXTK_PROP_STYLE_BG          uint32 = 204
	cXTK_PROP_STYLE_BORDER      uint32 = 205
	cXTK_PROP_STYLE_RADIUS      uint32 = 206
	cXTK_PROP_STYLE_BORDER_W    uint32 = 207
	cXTK_PROP_STYLE_OPACITY     uint32 = 208
	cXTK_PROP_STYLE_TX          uint32 = 209
	cXTK_PROP_STYLE_TY          uint32 = 210
	cXTK_PROP_STYLE_SX          uint32 = 211
	cXTK_PROP_STYLE_SY          uint32 = 212
	cXTK_PROP_STYLE_ROTATION    uint32 = 213
	cXTK_PROP_MOTION_IMPLICIT   uint32 = 214
	cXTK_PROP_MOTION_ENTER_EXIT uint32 = 215
	cXTK_PROP_CONNECTED_KEY     uint32 = 216
	cXTK_PROP_CONNECTED_CONFIG  uint32 = 217
	cXTK_PROP_CONNECTED_COORD   uint32 = 218
)

const (
	gxOpSetCallbacks uint32 = 1 + iota
	gxOpUseCtrl
	gxOpAppCreate
	gxOpAppAttachHost
	gxOpAppDestroyAll
	gxOpAppSetFocus
	gxOpAppRunLoop
	gxOpAppRedrawNow
	gxOpWake

	gxOpSceneNew
	gxOpSceneFree
	gxOpSceneRoot

	gxOpTxnBegin
	gxOpTxnCommit
	gxOpTxnAbort
	gxOpResultDestroy
	gxOpResultCtrl
	gxOpResultSub

	gxOpCreate
	gxOpSet
	gxOpDrop
	gxOpMove
	gxOpOn
	gxOpOff

	gxOpSetItems
	gxOpSetTabs
	gxOpSetSelItems
	gxOpSetNav
	gxOpSetTree

	gxOpImageRespath
	gxOpImageRespixels
	gxOpImageResupdate
	gxOpImageResfree
	gxOpAnimationsEnabled
	gxOpSetAnimations
	gxOpSystemDark
	gxOpSetBackdrop
	gxOpNavTransition
	gxOpCatalogMirrors
	gxOpCatalogTabstop

	gxOpChannelCreate
	gxOpChannelDestroy
	gxOpChannelPending
	gxOpChannelClear
	gxOpChannelSet
	gxOpChannelCommit

	gxOpDlBegin
	gxOpDlAbort
	gxOpDlFillRect
	gxOpDlStrokeRect
	gxOpDlFillRRect
	gxOpDlStrokeRRect
	gxOpDlFillRectGrad
	gxOpDlFillEllipse
	gxOpDlStrokeEllipse
	gxOpDlStrokeLine
	gxOpDlPathBegin
	gxOpDlPathMove
	gxOpDlPathLine
	gxOpDlPathQuad
	gxOpDlPathCubic
	gxOpDlPathArc
	gxOpDlPathClose
	gxOpDlFillPath
	gxOpDlFillPathGrad
	gxOpDlStrokePath
	gxOpDlStrokePathGrad
	gxOpDlPushClip
	gxOpDlPopClip
	gxOpDlPushOpacity
	gxOpDlPopOpacity
	gxOpDlFinish
	gxOpDlCopyFree
)

type gxSelRange struct {
	first int32
	last  int32
}

type gxEvent struct {
	id          uint32
	cause       uint32
	changeSrc   uint64
	changeRev   uint64
	payloadKind uint32
	b           uint8
	_           [3]byte
	i1          int32
	i2          int32
	f1          float32
	f2          float32
	f3          float32
	f4          float32
	d1          float64
	u1          uint32
	u2          uint32
	str         *byte
	strLen      uint32
	_           uint32
	ranges      *gxSelRange
	rangesCount uint32
	_           uint32
}

type gxCall struct {
	op  uint32
	u32 [4]uint32
	_   uint32
	i64 [4]int64
	f64 [4]float64
	f32 [12]float32
	ptr [8]uintptr
	ret [2]uint64
}

func init() {
	if unsafe.Sizeof(gxEvent{}) != 104 || unsafe.Sizeof(gxCall{}) != 216 {
		panic("xent ABI layout mismatch")
	}
}

var (
	gxCbOnce  sync.Once
	gxFrameCb uintptr
	gxEventCb uintptr
)

func gxEnsureCallbacks() {
	gxCbOnce.Do(func() {
		gxFrameCb = syscall.NewCallback(gxFrameTrampoline)
		gxEventCb = syscall.NewCallback(gxEventTrampoline)
		c := gxCall{op: gxOpSetCallbacks}
		c.ptr[0] = gxFrameCb
		c.ptr[1] = gxEventCb
		gxRawCall(&c)
	})
}

func gxExec(c *gxCall) {
	gxRawCall(c)
	runtime.KeepAlive(c)
}

func gxExecPin(c *gxCall) {
	p := new(gxCall)
	*p = *c
	var pin runtime.Pinner
	pin.Pin(p)
	defer pin.Unpin()
	gxRawCall(p)
	*c = *p
}

func gxStringN(ptr *byte, n uint32) string {
	if ptr == nil || n == 0 {
		return ""
	}
	return string(unsafe.Slice(ptr, n))
}

func cstrBytes(s string) ([]byte, uintptr) {
	buf := make([]byte, len(s)+1)
	copy(buf, s)
	return buf, uintptr(unsafe.Pointer(&buf[0]))
}

func slicePtrU8(b []byte) uintptr {
	if len(b) == 0 {
		return 0
	}
	return uintptr(unsafe.Pointer(&b[0]))
}

func slicePtrI32(b []int32) uintptr {
	if len(b) == 0 {
		return 0
	}
	return uintptr(unsafe.Pointer(&b[0]))
}

func slicePtrU32(b []uint32) uintptr {
	if len(b) == 0 {
		return 0
	}
	return uintptr(unsafe.Pointer(&b[0]))
}

func slicePtrI64(b []int64) uintptr {
	if len(b) == 0 {
		return 0
	}
	return uintptr(unsafe.Pointer(&b[0]))
}

func slicePtrF64(b []float64) uintptr {
	if len(b) == 0 {
		return 0
	}
	return uintptr(unsafe.Pointer(&b[0]))
}

func slicePtrF32(b []float32) uintptr {
	if len(b) == 0 {
		return 0
	}
	return uintptr(unsafe.Pointer(&b[0]))
}

func blobValPtr(kind uint8, s string, b []byte) (uintptr, uint32) {
	if kind == cXTK_VALUE_STRING && len(s) > 0 {
		return uintptr(unsafe.Pointer(unsafe.StringData(s))), uint32(len(s))
	}
	if kind == cXTK_VALUE_BYTES && len(b) > 0 {
		return uintptr(unsafe.Pointer(&b[0])), uint32(len(b))
	}
	return 0, 0
}

func gxUseCtrl(ctrlType uint32) {
	c := gxCall{op: gxOpUseCtrl}
	c.u32[0] = ctrlType
	gxExec(&c)
}

func gxAppCreate(title []uint16, w, h, theme int, backdrop int64) uintptr {
	gxEnsureCallbacks()
	var pin runtime.Pinner
	pin.Pin(&title[0])
	defer pin.Unpin()
	c := gxCall{op: gxOpAppCreate}
	c.ptr[0] = uintptr(unsafe.Pointer(&title[0]))
	c.i64[0] = int64(w)
	c.i64[1] = int64(h)
	c.i64[2] = int64(theme)
	c.i64[3] = backdrop
	gxExecPin(&c)
	return uintptr(c.ret[0])
}

func gxAppAttachHost(app uintptr) uintptr {
	c := gxCall{op: gxOpAppAttachHost}
	c.ptr[0] = app
	gxExecPin(&c)
	return uintptr(c.ret[0])
}

func gxAppDestroyAll(app, host uintptr) {
	c := gxCall{op: gxOpAppDestroyAll}
	c.ptr[0] = app
	c.ptr[1] = host
	gxExecPin(&c)
}

func gxAppSetFocus(app uintptr, ctrl uint64) {
	c := gxCall{op: gxOpAppSetFocus}
	c.ptr[0] = app
	c.i64[0] = int64(ctrl)
	gxExecPin(&c)
}

func gxAppRunLoop(app, rtHandle uintptr) int {
	gxEnsureCallbacks()
	c := gxCall{op: gxOpAppRunLoop}
	c.ptr[0] = app
	c.ptr[1] = rtHandle
	gxExecPin(&c)
	return int(int64(c.ret[0]))
}

func gxAppRedrawNow(app uintptr) {
	c := gxCall{op: gxOpAppRedrawNow}
	c.ptr[0] = app
	gxExecPin(&c)
}

func gxWake(app uintptr) bool {
	c := gxCall{op: gxOpWake}
	c.ptr[0] = app
	gxExecPin(&c)
	return c.ret[0] != 0
}

func gxSceneNew(host uintptr) uintptr {
	c := gxCall{op: gxOpSceneNew}
	c.ptr[0] = host
	gxExec(&c)
	return uintptr(c.ret[0])
}

func gxSceneFree(scene uintptr) {
	c := gxCall{op: gxOpSceneFree}
	c.ptr[0] = scene
	gxExec(&c)
}

func gxSceneRoot(scene uintptr) uint64 {
	c := gxCall{op: gxOpSceneRoot}
	c.ptr[0] = scene
	gxExec(&c)
	return c.ret[0]
}

func gxTxnBegin(scene uintptr) uintptr {
	c := gxCall{op: gxOpTxnBegin}
	c.ptr[0] = scene
	gxExec(&c)
	return uintptr(c.ret[0])
}

func gxTxnCommit(txn uintptr) (uintptr, [3]int32) {
	c := gxCall{op: gxOpTxnCommit}
	c.ptr[0] = txn
	gxExecPin(&c)
	diag := [3]int32{int32(c.u32[0]), int32(c.u32[1]), int32(c.u32[2])}
	return uintptr(c.ret[0]), diag
}

func gxTxnAbort(txn uintptr) {
	c := gxCall{op: gxOpTxnAbort}
	c.ptr[0] = txn
	gxExec(&c)
}

func gxResultDestroy(res uintptr) {
	c := gxCall{op: gxOpResultDestroy}
	c.ptr[0] = res
	gxExec(&c)
}

func gxResultCtrl(res uintptr, local uint32) uint64 {
	c := gxCall{op: gxOpResultCtrl}
	c.ptr[0] = res
	c.u32[0] = local
	gxExec(&c)
	return c.ret[0]
}

func gxResultSub(res uintptr, token uint32) uint64 {
	c := gxCall{op: gxOpResultSub}
	c.ptr[0] = res
	c.u32[0] = token
	gxExec(&c)
	return c.ret[0]
}

func gxOff(txn uintptr, sub uint64) bool {
	c := gxCall{op: gxOpOff}
	c.ptr[0] = txn
	c.i64[0] = int64(sub)
	gxExec(&c)
	return c.ret[0] != 0
}
