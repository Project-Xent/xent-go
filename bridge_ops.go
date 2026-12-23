package xent

import (
	"runtime"
	"unsafe"
)

func gxCreate(
	txn uintptr, ty uint32, pk int, pv uint64, bk int, bv uint64,
	count uint32, ids []uint32, kinds []uint8, ivals []int64, dvals []float64,
	blob []byte, offs []uint32, lens []uint32,
) uint32 {
	c := gxCall{op: gxOpCreate}
	c.ptr[0] = txn
	c.u32[0] = ty
	c.u32[1] = uint32(pk)
	c.u32[2] = uint32(bk)
	c.u32[3] = count
	c.i64[0] = int64(pv)
	c.i64[1] = int64(bv)
	c.ptr[1] = slicePtrU32(ids)
	c.ptr[2] = slicePtrU8(kinds)
	c.ptr[3] = slicePtrI64(ivals)
	c.ptr[4] = slicePtrF64(dvals)
	c.ptr[5] = slicePtrU8(blob)
	c.ptr[6] = slicePtrU32(offs)
	c.ptr[7] = slicePtrU32(lens)
	gxExec(&c)
	runtime.KeepAlive(ids)
	runtime.KeepAlive(kinds)
	runtime.KeepAlive(ivals)
	runtime.KeepAlive(dvals)
	runtime.KeepAlive(blob)
	runtime.KeepAlive(offs)
	runtime.KeepAlive(lens)
	return uint32(c.ret[0])
}

func gxSet(txn uintptr, ctrl uint64, id uint32, v propVal, src, rev uint64) bool {
	c := gxCall{op: gxOpSet}
	p, l := blobValPtr(v.kind, v.s, v.b)
	c.ptr[0] = txn
	c.ptr[1] = p
	c.i64[0] = int64(ctrl)
	c.i64[1] = v.i
	c.i64[2] = int64(src)
	c.i64[3] = int64(rev)
	c.f64[0] = v.d
	c.u32[0] = id
	c.u32[1] = uint32(v.kind)
	c.u32[2] = l
	gxExec(&c)
	runtime.KeepAlive(v.s)
	runtime.KeepAlive(v.b)
	return c.ret[0] != 0
}

func gxDrop(txn uintptr, ctrl uint64) bool {
	c := gxCall{op: gxOpDrop}
	c.ptr[0] = txn
	c.i64[0] = int64(ctrl)
	gxExec(&c)
	return c.ret[0] != 0
}

func gxMove(txn uintptr, parent uint64, ck int, cv uint64, bk int, bv uint64) bool {
	c := gxCall{op: gxOpMove}
	c.ptr[0] = txn
	c.u32[0] = uint32(ck)
	c.u32[1] = uint32(bk)
	c.i64[0] = int64(parent)
	c.i64[1] = int64(cv)
	c.i64[2] = int64(bv)
	gxExec(&c)
	return c.ret[0] != 0
}

func gxOn(txn uintptr, kind int, target uint64, event uint32, handle uintptr) uint32 {
	c := gxCall{op: gxOpOn}
	c.ptr[0] = txn
	c.ptr[1] = handle
	c.u32[0] = uint32(kind)
	c.u32[1] = event
	c.i64[0] = int64(target)
	gxExec(&c)
	return uint32(c.ret[0])
}

func gxSetItems(txn uintptr, kind int, target uint64, blob []byte, offs []int32, count int) bool {
	c := gxCall{op: gxOpSetItems}
	c.ptr[0] = txn
	c.ptr[1] = slicePtrU8(blob)
	c.ptr[2] = slicePtrI32(offs)
	c.u32[0] = uint32(kind)
	c.u32[1] = uint32(count)
	c.i64[0] = int64(target)
	gxExec(&c)
	runtime.KeepAlive(blob)
	runtime.KeepAlive(offs)
	return c.ret[0] != 0
}

func gxSetTabs(txn uintptr, kind int, target uint64, blob []byte, iconOffs, labelOffs []int32, fixed []uint8, count int) bool {
	c := gxCall{op: gxOpSetTabs}
	c.ptr[0] = txn
	c.ptr[1] = slicePtrU8(blob)
	c.ptr[2] = slicePtrI32(iconOffs)
	c.ptr[3] = slicePtrI32(labelOffs)
	c.ptr[4] = slicePtrU8(fixed)
	c.u32[0] = uint32(kind)
	c.u32[1] = uint32(count)
	c.i64[0] = int64(target)
	gxExec(&c)
	runtime.KeepAlive(blob)
	runtime.KeepAlive(iconOffs)
	runtime.KeepAlive(labelOffs)
	runtime.KeepAlive(fixed)
	return c.ret[0] != 0
}

func gxSetSelItems(txn uintptr, kind int, target uint64, blob []byte, textOffs, iconOffs []int32, disabled []uint8, count int) bool {
	c := gxCall{op: gxOpSetSelItems}
	c.ptr[0] = txn
	c.ptr[1] = slicePtrU8(blob)
	c.ptr[2] = slicePtrI32(textOffs)
	c.ptr[3] = slicePtrI32(iconOffs)
	c.ptr[4] = slicePtrU8(disabled)
	c.u32[0] = uint32(kind)
	c.u32[1] = uint32(count)
	c.i64[0] = int64(target)
	gxExec(&c)
	runtime.KeepAlive(blob)
	runtime.KeepAlive(textOffs)
	runtime.KeepAlive(iconOffs)
	runtime.KeepAlive(disabled)
	return c.ret[0] != 0
}

func gxSetSegItems(txn uintptr, kind int, target uint64, blob []byte, textOffs, iconOffs, tipOffs []int32, disabled []uint8, count int) bool {
	c := gxCall{op: gxOpSetSegItems}
	c.ptr[0] = txn
	c.ptr[1] = slicePtrU8(blob)
	c.ptr[2] = slicePtrI32(textOffs)
	c.ptr[3] = slicePtrI32(iconOffs)
	c.ptr[4] = slicePtrI32(tipOffs)
	c.ptr[5] = slicePtrU8(disabled)
	c.u32[0] = uint32(kind)
	c.u32[1] = uint32(count)
	c.i64[0] = int64(target)
	gxExec(&c)
	runtime.KeepAlive(blob)
	runtime.KeepAlive(textOffs)
	runtime.KeepAlive(iconOffs)
	runtime.KeepAlive(tipOffs)
	runtime.KeepAlive(disabled)
	return c.ret[0] != 0
}

func gxSetNav(txn uintptr, kind int, target uint64, kinds []uint32, blob []byte, iconOffs, labelOffs []int32, flags []uint8, badges []int32, count, titlebar int, titleOff int32) bool {
	c := gxCall{op: gxOpSetNav}
	c.ptr[0] = txn
	c.ptr[1] = slicePtrU32(kinds)
	c.ptr[2] = slicePtrU8(blob)
	c.ptr[3] = slicePtrI32(iconOffs)
	c.ptr[4] = slicePtrI32(labelOffs)
	c.ptr[5] = slicePtrU8(flags)
	c.ptr[6] = slicePtrI32(badges)
	c.u32[0] = uint32(kind)
	c.u32[1] = uint32(count)
	c.u32[2] = uint32(titlebar)
	c.u32[3] = uint32(titleOff)
	c.i64[0] = int64(target)
	gxExec(&c)
	runtime.KeepAlive(kinds)
	runtime.KeepAlive(blob)
	runtime.KeepAlive(iconOffs)
	runtime.KeepAlive(labelOffs)
	runtime.KeepAlive(flags)
	runtime.KeepAlive(badges)
	return c.ret[0] != 0
}

func gxSetTree(txn uintptr, kind int, target uint64, count int, blob []byte, textOffs, iconOffs []int32, flags []uint8, depths []int32) bool {
	c := gxCall{op: gxOpSetTree}
	c.ptr[0] = txn
	c.ptr[1] = slicePtrU8(blob)
	c.ptr[2] = slicePtrI32(textOffs)
	c.ptr[3] = slicePtrI32(iconOffs)
	c.ptr[4] = slicePtrU8(flags)
	c.ptr[5] = slicePtrI32(depths)
	c.u32[0] = uint32(kind)
	c.u32[1] = uint32(count)
	c.i64[0] = int64(target)
	gxExec(&c)
	runtime.KeepAlive(blob)
	runtime.KeepAlive(textOffs)
	runtime.KeepAlive(iconOffs)
	runtime.KeepAlive(flags)
	runtime.KeepAlive(depths)
	return c.ret[0] != 0
}

func gxImageRespath(path string) uint64 {
	buf, ptr := cstrBytes(path)
	c := gxCall{op: gxOpImageRespath}
	c.ptr[0] = ptr
	gxExec(&c)
	runtime.KeepAlive(buf)
	return c.ret[0]
}

func gxImageRespixels(pixels []byte, w, h, stride uint32, format int32) uint64 {
	c := gxCall{op: gxOpImageRespixels}
	c.ptr[0] = slicePtrU8(pixels)
	c.u32[0] = w
	c.u32[1] = h
	c.u32[2] = stride
	c.i64[0] = int64(format)
	gxExec(&c)
	runtime.KeepAlive(pixels)
	return c.ret[0]
}

func gxImageResupdate(res uint64, pixels []byte, w, h, stride uint32, format int32) bool {
	c := gxCall{op: gxOpImageResupdate}
	c.ptr[0] = slicePtrU8(pixels)
	c.u32[0] = w
	c.u32[1] = h
	c.u32[2] = stride
	c.i64[0] = int64(res)
	c.i64[1] = int64(format)
	gxExec(&c)
	runtime.KeepAlive(pixels)
	return c.ret[0] != 0
}

func gxImageResfree(res uint64) {
	c := gxCall{op: gxOpImageResfree}
	c.i64[0] = int64(res)
	gxExec(&c)
}

func gxAnimationsEnabled() bool {
	c := gxCall{op: gxOpAnimationsEnabled}
	gxExec(&c)
	return c.ret[0] != 0
}

func gxSetAnimations(mode int) {
	c := gxCall{op: gxOpSetAnimations}
	c.i64[0] = int64(mode)
	gxExec(&c)
}

func gxSystemDark() bool {
	c := gxCall{op: gxOpSystemDark}
	gxExec(&c)
	return c.ret[0] != 0
}

func gxSetBackdrop(app uintptr, backdrop int64) bool {
	c := gxCall{op: gxOpSetBackdrop}
	c.ptr[0] = app
	c.i64[0] = backdrop
	gxExecPin(&c)
	return c.ret[0] != 0
}

func gxNavTransition(prev, next, mode int) int {
	c := gxCall{op: gxOpNavTransition}
	c.i64[0] = int64(prev)
	c.i64[1] = int64(next)
	c.i64[2] = int64(mode)
	gxExec(&c)
	return int(int64(c.ret[0]))
}

func gxCatalogMirrors(ty, ev uint32, out *[cXTK_MIRROR_MAX]uint32) uint32 {
	c := gxCall{op: gxOpCatalogMirrors}
	c.u32[0] = ty
	c.u32[1] = ev
	c.ptr[0] = uintptr(unsafe.Pointer(&out[0]))
	gxExec(&c)
	runtime.KeepAlive(out)
	return uint32(c.ret[0])
}

func gxCatalogTabstop(ty uint32) bool {
	c := gxCall{op: gxOpCatalogTabstop}
	c.u32[0] = ty
	gxExec(&c)
	return c.ret[0] != 0
}

func gxChannelCreate(scene uintptr) uintptr {
	c := gxCall{op: gxOpChannelCreate}
	c.ptr[0] = scene
	gxExec(&c)
	return uintptr(c.ret[0])
}

func gxChannelDestroy(ch uintptr) {
	c := gxCall{op: gxOpChannelDestroy}
	c.ptr[0] = ch
	gxExec(&c)
}

func gxChannelPending(ch uintptr) uint32 {
	c := gxCall{op: gxOpChannelPending}
	c.ptr[0] = ch
	gxExec(&c)
	return uint32(c.ret[0])
}

func gxChannelClear(ch uintptr) {
	c := gxCall{op: gxOpChannelClear}
	c.ptr[0] = ch
	gxExec(&c)
}

func gxChannelSet(ch uintptr, target uint64, id uint32, v propVal) bool {
	c := gxCall{op: gxOpChannelSet}
	p, l := blobValPtr(v.kind, v.s, v.b)
	c.ptr[0] = ch
	c.ptr[1] = p
	c.i64[0] = int64(target)
	c.i64[1] = v.i
	c.f64[0] = v.d
	c.u32[0] = id
	c.u32[1] = uint32(v.kind)
	c.u32[2] = l
	gxExec(&c)
	runtime.KeepAlive(v.s)
	runtime.KeepAlive(v.b)
	return c.ret[0] != 0
}

func gxChannelCommit(ch uintptr) (bool, [3]int32) {
	c := gxCall{op: gxOpChannelCommit}
	c.ptr[0] = ch
	gxExecPin(&c)
	diag := [3]int32{int32(c.u32[0]), int32(c.u32[1]), int32(c.u32[2])}
	return c.ret[0] != 0, diag
}

func gxDlBegin() uintptr {
	c := gxCall{op: gxOpDlBegin}
	gxExec(&c)
	return uintptr(c.ret[0])
}

func gxDlSimple(op uint32, b uintptr) {
	c := gxCall{op: op}
	c.ptr[0] = b
	gxExec(&c)
}

func gxDlRectOp(op uint32, b uintptr, x, y, w, h, f4, f5, f6 float32, c0 uint32, i0 int64) {
	c := gxCall{op: op}
	c.ptr[0] = b
	c.f32[0] = x
	c.f32[1] = y
	c.f32[2] = w
	c.f32[3] = h
	c.f32[4] = f4
	c.f32[5] = f5
	c.f32[6] = f6
	c.u32[0] = c0
	c.i64[0] = i0
	gxExec(&c)
}

func gxDlFillRectGrad(b uintptr, x, y, w, h, x0, y0, x1, y1, s0, s1 float32, c0, c1 uint32) {
	c := gxCall{op: gxOpDlFillRectGrad}
	c.ptr[0] = b
	c.f32[0] = x
	c.f32[1] = y
	c.f32[2] = w
	c.f32[3] = h
	c.f32[4] = x0
	c.f32[5] = y0
	c.f32[6] = x1
	c.f32[7] = y1
	c.f32[8] = s0
	c.f32[9] = s1
	c.u32[0] = c0
	c.u32[1] = c1
	gxExec(&c)
}

func gxDlPathBegin(b uintptr) uint32 {
	c := gxCall{op: gxOpDlPathBegin}
	c.ptr[0] = b
	gxExec(&c)
	return uint32(c.ret[0])
}

func gxDlPathMove(b uintptr, x, y float32) {
	gxDlRectOp(gxOpDlPathMove, b, x, y, 0, 0, 0, 0, 0, 0, 0)
}

func gxDlPathLine(b uintptr, x, y float32) {
	gxDlRectOp(gxOpDlPathLine, b, x, y, 0, 0, 0, 0, 0, 0, 0)
}

func gxDlPathQuad(b uintptr, cx, cy, x, y float32) {
	gxDlRectOp(gxOpDlPathQuad, b, cx, cy, x, y, 0, 0, 0, 0, 0)
}

func gxDlPathCubic(b uintptr, c1x, c1y, c2x, c2y, x, y float32) {
	gxDlRectOp(gxOpDlPathCubic, b, c1x, c1y, c2x, c2y, x, y, 0, 0, 0)
}

func gxDlPathArc(b uintptr, rx, ry, rot float32, largeArc, sweepCW bool, x, y float32) {
	c := gxCall{op: gxOpDlPathArc}
	c.ptr[0] = b
	c.f32[0] = rx
	c.f32[1] = ry
	c.f32[2] = rot
	c.f32[3] = x
	c.f32[4] = y
	if largeArc {
		c.u32[0] = 1
	}
	if sweepCW {
		c.u32[1] = 1
	}
	gxExec(&c)
}

func gxDlFillPath(b uintptr, pid, rule, color uint32) {
	c := gxCall{op: gxOpDlFillPath}
	c.ptr[0] = b
	c.u32[0] = pid
	c.u32[1] = color
	c.i64[0] = int64(rule)
	gxExec(&c)
}

func gxDlFillPathGrad(b uintptr, pid, rule uint32, x0, y0, x1, y1, s0, s1 float32, c0, c1 uint32) {
	c := gxCall{op: gxOpDlFillPathGrad}
	c.ptr[0] = b
	c.u32[0] = pid
	c.u32[1] = c0
	c.u32[2] = c1
	c.i64[0] = int64(rule)
	c.f32[0] = x0
	c.f32[1] = y0
	c.f32[2] = x1
	c.f32[3] = y1
	c.f32[4] = s0
	c.f32[5] = s1
	gxExec(&c)
}

func gxDlStrokePath(b uintptr, pid uint32, w, miter, doff float32, scap, ecap, dcap, join int, dashes []float32, color uint32) {
	c := gxCall{op: gxOpDlStrokePath}
	c.ptr[0] = b
	c.ptr[1] = slicePtrF32(dashes)
	c.u32[0] = pid
	c.u32[1] = uint32(len(dashes))
	c.u32[2] = color
	c.f32[0] = w
	c.f32[1] = miter
	c.f32[2] = doff
	c.i64[0] = int64(scap)
	c.i64[1] = int64(ecap)
	c.i64[2] = int64(dcap)
	c.i64[3] = int64(join)
	gxExec(&c)
	runtime.KeepAlive(dashes)
}

func gxDlStrokePathGrad(b uintptr, pid uint32, w, miter, doff float32, scap, ecap, dcap, join int, dashes []float32, x0, y0, x1, y1, s0, s1 float32, c0, c1 uint32) {
	c := gxCall{op: gxOpDlStrokePathGrad}
	c.ptr[0] = b
	c.ptr[1] = slicePtrF32(dashes)
	c.u32[0] = pid
	c.u32[1] = uint32(len(dashes))
	c.u32[2] = c0
	c.u32[3] = c1
	c.f32[0] = w
	c.f32[1] = miter
	c.f32[2] = doff
	c.f32[3] = x0
	c.f32[4] = y0
	c.f32[5] = x1
	c.f32[6] = y1
	c.f32[7] = s0
	c.f32[8] = s1
	c.i64[0] = int64(scap)
	c.i64[1] = int64(ecap)
	c.i64[2] = int64(dcap)
	c.i64[3] = int64(join)
	gxExec(&c)
	runtime.KeepAlive(dashes)
}

func gxDlFinish(b uintptr) []byte {
	c := gxCall{op: gxOpDlFinish}
	c.ptr[0] = b
	gxExec(&c)
	dl := c.ret[0]
	n := uint32(c.ret[1])
	if dl == 0 {
		return nil
	}
	out := make([]byte, int(n))
	cp := gxCall{op: gxOpDlCopyFree}
	cp.i64[0] = int64(dl)
	cp.ptr[0] = slicePtrU8(out)
	cp.u32[0] = n
	gxExec(&cp)
	runtime.KeepAlive(out)
	return out
}
