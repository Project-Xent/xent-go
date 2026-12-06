package xent

/*
#include "shim.h"
#include <stdlib.h>
*/
import "C"
import (
	"fmt"
	"math"
	"runtime"
	"runtime/cgo"
	"slices"
	"unsafe"
)

type eventSub struct {
	event   uint32
	pending bool
	token   uint32
	id      C.XtkSubId
}

type nodeRef struct {
	kind  int
	value uint64
}

func refExisting(ctrl C.XtkCtrl) nodeRef {
	return nodeRef{kind: C.XTK_REF_EXISTING, value: uint64(ctrl)}
}

func refLocal(id uint32) nodeRef {
	return nodeRef{kind: C.XTK_REF_LOCAL, value: uint64(id)}
}

func refNone() nodeRef {
	return nodeRef{kind: C.XTK_REF_NONE, value: 0}
}

type windowState struct {
	first int32
	last  int32
	lanes int32
}

type memoTag struct {
	key uint64
	rev uint64
}

type nodeState struct {
	rtHandle   uintptr
	handle     cgo.Handle
	handlers   []elHook
	window     *windowState
	echoSrc    uint64
	echoRev    uint64
	userEvents uint32
	stale      bool
	owner      *nodeState
}

func (s *nodeState) markStale() {
	for cur := s; cur != nil; cur = cur.owner {
		cur.stale = true
	}
}

func (s *nodeState) freeHandle() {
	if s.handle != 0 {
		s.handle.Delete()
		s.handle = 0
	}
}

type rtNode struct {
	ctrl     C.XtkCtrl
	hasLocal bool
	local    uint32
	ty       uint32
	hasKey   bool
	key      uint64
	props    []propEntry
	state    *nodeState
	subs     []eventSub
	kids     []*rtNode
	memo     *memoTag
	model    *elModel
	hasFocus bool
	focus    uint64
}

func (n *rtNode) target() nodeRef {
	if n.hasLocal {
		return refLocal(n.local)
	}
	return refExisting(n.ctrl)
}

func releaseNodeHandles(n *rtNode) {
	if n == nil {
		return
	}
	if n.state != nil {
		n.state.freeHandle()
	}
	for _, k := range n.kids {
		releaseNodeHandles(k)
	}
}

func propValEqual(a, b propVal) bool {
	if a.kind != b.kind {
		return false
	}
	switch a.kind {
	case C.XTK_VALUE_F32:
		return math.Float32bits(float32(a.d)) == math.Float32bits(float32(b.d))
	case C.XTK_VALUE_F64:
		return math.Float64bits(a.d) == math.Float64bits(b.d)
	case C.XTK_VALUE_STRING:
		return a.s == b.s
	case C.XTK_VALUE_BYTES:
		return slices.Equal(a.b, b.b)
	default:
		return a.i == b.i
	}
}

var zeroPropKinds = map[uint8]propVal{
	C.XTK_VALUE_F32:      f32Value(0),
	C.XTK_VALUE_F64:      f64Value(0),
	C.XTK_VALUE_I32:      i32Value(0),
	C.XTK_VALUE_BOOL:     boolValue(false),
	C.XTK_VALUE_ENUM:     enumValue(0),
	C.XTK_VALUE_COLOR:    colorValue(0),
	C.XTK_VALUE_RESOURCE: resourceValue(0),
	C.XTK_VALUE_STRING:   strValue(""),
	C.XTK_VALUE_BYTES:    bytesValue(nil),
}

func propValReset(old propVal, propID uint32, ty uint32) propVal {
	if old.kind == C.XTK_VALUE_F32 && (propID == C.XTK_PROP_WIDTH || propID == C.XTK_PROP_HEIGHT) {
		return f32Value(float32(math.NaN()))
	}
	if old.kind == C.XTK_VALUE_BOOL && propID == C.XTK_PROP_TAB_STOP {
		return boolValue(bool(C.gx_catalog_tabstop(C.uint32_t(ty))))
	}
	if old.kind == C.XTK_VALUE_BOOL && propID == C.XTK_PROP_ENABLED {
		return boolValue(true)
	}
	if old.kind == C.XTK_VALUE_I32 && propID == C.XTK_PROP_TAB_INDEX {
		return i32Value(math.MaxInt32)
	}
	if v, ok := zeroPropKinds[old.kind]; ok {
		return v
	}
	return old
}

type runtimeCore struct {
	flux     *C.FluxApp
	host     *C.XtkHost
	scene    *C.XtkScene
	root     C.XtkCtrl
	tree     *rtNode
	resub    bool
	dirty    bool
	queue    []any
	arena    *arena
	rtHandle cgo.Handle
	updateFn func(any)
	viewFn   func(*arena) uint32
}

func newRuntimeCore(flux *C.FluxApp, host *C.XtkHost, updateFn func(any), viewFn func(*arena) uint32) *runtimeCore {
	scene := C.gx_scene_new(host)
	if scene == nil {
		panic("failed to create xtk scene")
	}
	rt := &runtimeCore{
		flux:     flux,
		host:     host,
		scene:    scene,
		root:     C.gx_scene_root(scene),
		dirty:    true,
		arena:    newArena(),
		updateFn: updateFn,
		viewFn:   viewFn,
	}
	rt.rtHandle = cgo.NewHandle(rt)
	setLiveApp(flux)
	return rt
}

func (rt *runtimeCore) wake() {
	if rt.flux != nil {
		C.gx_app_redraw_now(rt.flux)
	}
}

func (rt *runtimeCore) drain() bool {
	if len(rt.queue) == 0 {
		return false
	}
	pending := rt.queue
	rt.queue = nil
	for _, msg := range pending {
		rt.updateFn(msg)
	}
	return true
}

func (rt *runtimeCore) close() {
	if rt.rtHandle != 0 {
		rt.rtHandle.Delete()
		rt.rtHandle = 0
	}
	releaseNodeHandles(rt.tree)
	rt.tree = nil
	if rt.scene != nil {
		C.gx_scene_free(rt.scene)
		rt.scene = nil
	}
}

func (rt *runtimeCore) dropTree(tree *rtNode) {
	if tree == nil || rt.scene == nil {
		return
	}
	txn := C.gx_txn_begin(rt.scene)
	if txn == nil {
		return
	}
	if !bool(C.gx_drop(txn, C.uint64_t(tree.ctrl))) {
		C.gx_txn_abort(txn)
		return
	}
	var diag [3]C.int32_t
	res := C.gx_txn_commit(txn, &diag[0])
	if res == nil {
		C.gx_txn_abort(txn)
	} else {
		C.gx_batchresult_destroy(res)
	}
}

func (rt *runtimeCore) frame() {
	drained := rt.drain()
	invalid := regionDirty.Swap(false)
	dirty := rt.dirty
	rt.dirty = false
	if !drained && !dirty && !invalid && rt.tree != nil {
		return
	}
	rt.arena.reset()
	top := rt.viewFn(rt.arena)
	txn := C.gx_txn_begin(rt.scene)
	if txn == nil {
		panic("xtk_txn_begin failed")
	}
	var old []*rtNode
	if rt.tree != nil {
		old = []*rtNode{rt.tree}
	}
	rec := &reconciler{
		rt:    rt,
		arena: rt.arena,
		txn:   txn,
		resub: rt.resub,
	}
	next := rec.kids(old, []uint32{top}, refExisting(rt.root))
	var diag [3]C.int32_t
	res := C.gx_txn_commit(txn, &diag[0])
	if res == nil {
		panic(fmt.Sprintf("commit failed: stage %d error %d op %d", diag[0], diag[1], diag[2]))
	}
	node := next[0]
	resolveNode(node, res)
	rt.applyFocusAfter(rec.focus, res)
	C.gx_batchresult_destroy(res)
	for _, dead := range rec.graveyard {
		releaseNodeHandles(dead)
	}
	rt.tree = node
	rt.resub = false
	rt.arena.reset()
}

func (rt *runtimeCore) applyFocusAfter(target *nodeRef, res *C.XtkBatchResult) {
	if target == nil || rt.flux == nil {
		return
	}
	var ctrl C.XtkCtrl
	if target.kind == C.XTK_REF_LOCAL {
		ctrl = C.gx_result_ctrl(res, C.uint32_t(target.value))
	} else {
		ctrl = C.XtkCtrl(target.value)
	}
	C.gx_app_setfocus(rt.flux, ctrl)
}

func resolveNode(n *rtNode, res *C.XtkBatchResult) {
	if n.hasLocal {
		n.ctrl = C.gx_result_ctrl(res, C.uint32_t(n.local))
		n.hasLocal = false
	}
	for i := range n.subs {
		if n.subs[i].pending {
			n.subs[i].id = C.gx_result_sub(res, C.uint32_t(n.subs[i].token))
			n.subs[i].pending = false
		}
	}
	for _, k := range n.kids {
		resolveNode(k, res)
	}
}

//export gxFrameTrampoline
func gxFrameTrampoline(rtHandle C.uintptr_t) {
	rt, ok := cgo.Handle(rtHandle).Value().(*runtimeCore)
	if ok && rt != nil {
		rt.frame()
	}
}

//export gxEventTrampoline
func gxEventTrampoline(handle C.uintptr_t, ev *C.GxEvent) C.uint32_t {
	state, ok := cgo.Handle(handle).Value().(*nodeState)
	if !ok || state == nil {
		return C.XTK_EVENT_CONTINUE
	}
	rt, ok := cgo.Handle(state.rtHandle).Value().(*runtimeCore)
	if !ok || rt == nil {
		return C.XTK_EVENT_CONTINUE
	}
	if ev.id == C.XTK_EVENT_REALIZE {
		state.window = &windowState{
			first: int32(ev.i1),
			last:  int32(ev.i2),
			lanes: int32(ev.u1),
		}
		state.markStale()
		rt.dirty = true
		rt.wake()
		return C.XTK_EVENT_HANDLED
	}
	if ev.change_rev > C.uint64_t(state.echoRev) {
		state.echoSrc = uint64(ev.change_src)
		state.echoRev = uint64(ev.change_rev)
	}
	if ev.cause == C.XTK_EVENT_CAUSE_USER && ev.id < 32 {
		state.userEvents |= uint32(1) << uint32(ev.id)
	}
	var handler erasedFn
	for _, h := range state.handlers {
		if h.event == uint32(ev.id) {
			handler = h.fn
			break
		}
	}
	if handler == nil {
		return C.XTK_EVENT_CONTINUE
	}
	msg, disp, handled := handler(ev)
	if !handled {
		return C.XTK_EVENT_CONTINUE
	}
	rt.queue = append(rt.queue, msg)
	rt.wake()
	return C.uint32_t(disp)
}

type reconciler struct {
	rt        *runtimeCore
	arena     *arena
	txn       *C.XtkTxn
	graveyard []*rtNode
	resub     bool
	owner     *nodeState
	focus     *nodeRef
}

func (r *reconciler) propF32(id uint32, propID uint32, fallback float32) float32 {
	for _, p := range r.arena.els[id].props {
		if p.id == propID && p.v.kind == C.XTK_VALUE_F32 && float32(p.v.d) > 0 {
			return float32(p.v.d)
		}
	}
	return fallback
}

func groupRow(counts []int32, row int32) (int32, int32) {
	item := int32(0)
	for g, sz := range counts {
		if row == 0 {
			return int32(g), -1
		}
		if row <= sz {
			return int32(g), item + row - 1
		}
		row -= 1 + sz
		item += sz
	}
	return -1, row + item
}

func clampWindow(first, last, lanes, count int32) (int32, int32) {
	if last < count {
		return first, last
	}
	span := last - first
	last = count - 1
	first = last - span
	if first < 0 {
		first = 0
	}
	if lanes < 1 {
		lanes = 1
	}
	return first - first%lanes, last
}

func (r *reconciler) realizeItem(id uint32, itemFn itemBuildFn, rowIndex, itemIndex, span int) {
	row := r.arena.push(C.XTK_CTRL_LISTITEM)
	r.arena.els[row].hasKey = true
	r.arena.els[row].key = uint64(rowIndex % span)
	kid := itemFn(itemIndex)
	r.arena.addKid(row, kid)
	r.arena.addKid(id, row)
}

func (r *reconciler) realizeHeader(id uint32, headerFn itemBuildFn, group int) {
	C.gx_use_module(&C.flux_ctrl_groupheader)
	head := r.arena.push(C.XTK_CTRL_GROUPHEADER)
	r.arena.els[head].hasKey = true
	r.arena.els[head].key = (uint64(1) << 62) | uint64(group)
	kid := headerFn(group)
	r.arena.addKid(head, kid)
	r.arena.addKid(id, head)
}

func (r *reconciler) computeWindow(id uint32, win *windowState, groups *groupsSpec, count int32) (int32, int32) {
	first, last, lanes := int32(0), int32(0), int32(1)
	if win != nil {
		first, last, lanes = win.first, win.last, win.lanes
	} else {
		rows := int32(math.Ceil(float64(r.propF32(id, C.XTK_PROP_HEIGHT, 600.0) / r.propF32(id, C.XTK_PROP_ITEM_HEIGHT, 40.0))))
		last = rows + 3
	}
	if groups != nil {
		lanes = 1
	}
	first, last = clampWindow(first, last, lanes, count)
	if first < 0 {
		first = 0
	}
	return first, last
}

func (r *reconciler) realizeGrouped(id uint32, itemFn itemBuildFn, groups *groupsSpec, first, last int32, span int) {
	headerFn := r.arena.items[groups.fn]
	group, at := groupRow(groups.counts, first)
	if at >= 0 && group >= 0 {
		r.realizeHeader(id, headerFn, int(group))
	}
	for i := first; i <= last; i++ {
		g, a := groupRow(groups.counts, i)
		if a < 0 {
			r.realizeHeader(id, headerFn, int(g))
			continue
		}
		r.realizeItem(id, itemFn, int(i), int(a), span)
	}
}

func (r *reconciler) realize(id uint32, win *windowState) {
	it := r.arena.els[id].items
	if it == nil {
		return
	}
	groups := r.arena.els[id].groups
	count := int32(it.count)
	if groups != nil {
		total := int32(0)
		for _, c := range groups.counts {
			total += c
		}
		count = total + int32(len(groups.counts))
		r.arena.setProp(id, C.XTK_PROP_ITEM_COUNT, i32Value(total))
	}
	first, last := r.computeWindow(id, win, groups, count)
	r.arena.setProp(id, C.XTK_PROP_REALIZED_FIRST, i32Value(first))
	itemFn := r.arena.items[it.fn]
	span := max(1, int(last-first+1))
	C.gx_use_module(&C.flux_ctrl_listitem)
	if groups != nil {
		r.realizeGrouped(id, itemFn, groups, first, last, span)
		return
	}
	for i := int(first); i <= int(last); i++ {
		r.realizeItem(id, itemFn, i, i, span)
	}
}

func (r *reconciler) wantedEvents(id uint32) ([]elHook, []uint32) {
	hooks := append([]elHook(nil), r.arena.els[id].hooks...)
	wanted := make([]uint32, 0, len(hooks)+1)
	for _, h := range hooks {
		wanted = append(wanted, h.event)
	}
	if r.arena.els[id].items != nil {
		wanted = append(wanted, C.XTK_EVENT_REALIZE)
	}
	return hooks, wanted
}

func (r *reconciler) subscribe(target nodeRef, event uint32, state *nodeState) eventSub {
	tok := C.gx_on(r.txn, C.int(target.kind), C.uint64_t(target.value), C.uint32_t(event), C.uintptr_t(state.handle))
	if tok == C.XTK_LOCAL_INVALID {
		panic(fmt.Sprintf("subscribe event %d failed", event))
	}
	return eventSub{event: event, pending: true, token: uint32(tok)}
}

func (r *reconciler) insert(id uint32, ty uint32, parent, before nodeRef) (uint32, []propEntry) {
	props := r.arena.els[id].props
	n := len(props)
	owned := make([]propEntry, n)
	if n == 0 {
		loc := C.gx_create(r.txn, C.uint32_t(ty), C.int(parent.kind), C.uint64_t(parent.value), C.int(before.kind), C.uint64_t(before.value), 0, nil, nil, nil, nil, nil, nil, nil)
		if loc == C.XTK_LOCAL_INVALID {
			panic(fmt.Sprintf("create control type %d failed", ty))
		}
		return uint32(loc), owned
	}
	ids := make([]C.uint32_t, n)
	kinds := make([]C.uint8_t, n)
	ivals := make([]C.int64_t, n)
	dvals := make([]C.double, n)
	offs := make([]C.uint32_t, n)
	lens := make([]C.uint32_t, n)
	var blob []byte
	for i, p := range props {
		ids[i] = C.uint32_t(p.id)
		kinds[i] = C.uint8_t(p.v.kind)
		ivals[i] = C.int64_t(p.v.i)
		dvals[i] = C.double(p.v.d)
		if p.v.kind == C.XTK_VALUE_STRING {
			offs[i] = C.uint32_t(len(blob))
			lens[i] = C.uint32_t(len(p.v.s))
			blob = append(blob, p.v.s...)
			blob = append(blob, 0)
		} else if p.v.kind == C.XTK_VALUE_BYTES {
			offs[i] = C.uint32_t(len(blob))
			lens[i] = C.uint32_t(len(p.v.b))
			blob = append(blob, p.v.b...)
		}
		owned[i] = p
	}
	var blobPtr *C.char
	if len(blob) > 0 {
		blobPtr = (*C.char)(unsafe.Pointer(&blob[0]))
	}
	loc := C.gx_create(
		r.txn, C.uint32_t(ty),
		C.int(parent.kind), C.uint64_t(parent.value),
		C.int(before.kind), C.uint64_t(before.value),
		C.uint32_t(n), &ids[0], &kinds[0], &ivals[0], &dvals[0],
		blobPtr, &offs[0], &lens[0],
	)
	if loc == C.XTK_LOCAL_INVALID {
		panic(fmt.Sprintf("create control type %d failed", ty))
	}
	return uint32(loc), owned
}

func (r *reconciler) create(id uint32, parent, before nodeRef, memo *memoTag) *rtNode {
	r.realize(id, nil)
	d := &r.arena.els[id]
	ty, hasKey, key, hasFocus, focus := d.ty, d.hasKey, d.key, d.hasFocus, d.focus
	model := d.model
	d.model = nil
	loc, props := r.insert(id, ty, parent, before)
	me := refLocal(loc)
	if model != nil {
		if !applyModel(r.txn, me, model) {
			panic(fmt.Sprintf("apply model failed for control type %d", ty))
		}
	}
	if hasFocus {
		cp := me
		r.focus = &cp
	}
	hooks, wanted := r.wantedEvents(id)
	st := &nodeState{
		rtHandle: uintptr(r.rt.rtHandle),
		handlers: hooks,
		owner:    r.owner,
	}
	st.handle = cgo.NewHandle(st)
	subs := make([]eventSub, len(wanted))
	for i, ev := range wanted {
		subs[i] = r.subscribe(me, ev, st)
	}
	saved := r.owner
	if memo != nil {
		r.owner = st
	}
	kidIDs := append([]uint32(nil), r.arena.els[id].kids...)
	kids := make([]*rtNode, 0, len(kidIDs))
	none := refNone()
	for _, k := range kidIDs {
		n, _ := r.place(nil, k, me, none)
		kids = append(kids, n)
	}
	r.owner = saved
	return &rtNode{
		hasLocal: true,
		local:    loc,
		ty:       ty,
		hasKey:   hasKey,
		key:      key,
		props:    props,
		state:    st,
		subs:     subs,
		kids:     kids,
		memo:     memo,
		model:    model,
		hasFocus: hasFocus,
		focus:    focus,
	}
}

func forcedMirrors(n *rtNode) []uint32 {
	mask := n.state.userEvents
	n.state.userEvents = 0
	if mask == 0 {
		return nil
	}
	var ids []uint32
	var out [C.XTK_MIRROR_MAX]C.uint32_t
	for ev := uint32(1); ev < 32; ev++ {
		if mask&(uint32(1)<<ev) == 0 {
			continue
		}
		cnt := C.gx_catalog_mirrors(C.uint32_t(n.ty), C.uint32_t(ev), &out[0])
		for i := uint32(0); i < uint32(cnt); i++ {
			ids = append(ids, uint32(out[i]))
		}
	}
	return ids
}

func (r *reconciler) setProp(ctrl C.XtkCtrl, id uint32, v propVal, src, rev uint64) {
	var ptr *C.char
	var l uint32
	if v.kind == C.XTK_VALUE_STRING && len(v.s) > 0 {
		ptr = (*C.char)(unsafe.Pointer(unsafe.StringData(v.s)))
		l = uint32(len(v.s))
	} else if v.kind == C.XTK_VALUE_BYTES && len(v.b) > 0 {
		ptr = (*C.char)(unsafe.Pointer(&v.b[0]))
		l = uint32(len(v.b))
	}
	ok := C.gx_set(r.txn, C.uint64_t(ctrl), C.uint32_t(id), C.int(v.kind), C.int64_t(v.i), C.double(v.d), ptr, C.uint32_t(l), C.uint64_t(src), C.uint64_t(rev))
	if !bool(ok) {
		panic(fmt.Sprintf("set prop %d failed", id))
	}
}

func hasSamePropVal(props []propEntry, p propEntry) bool {
	for _, old := range props {
		if old.id == p.id && propValEqual(old.v, p.v) {
			return true
		}
	}
	return false
}

func hasPropID(props []propEntry, id uint32) bool {
	for _, p := range props {
		if p.id == id {
			return true
		}
	}
	return false
}

func (r *reconciler) diffProps(n *rtNode, id uint32) bool {
	forced := forcedMirrors(n)
	nextProps := r.arena.els[id].props
	changed := false
	for _, p := range nextProps {
		same := hasSamePropVal(n.props, p)
		changed = changed || !same
		if !same || slices.Contains(forced, p.id) {
			r.setProp(n.ctrl, p.id, p.v, n.state.echoSrc, n.state.echoRev)
		}
	}
	for _, old := range n.props {
		if !hasPropID(nextProps, old.id) {
			r.setProp(n.ctrl, old.id, propValReset(old.v, old.id, n.ty), 0, 0)
			changed = true
		}
	}
	return changed || len(nextProps) != len(n.props)
}

func (r *reconciler) diffSubs(n *rtNode, wanted []uint32) {
	kept := n.subs[:0]
	for _, s := range n.subs {
		keep := !r.resub && slices.Contains(wanted, s.event)
		if !keep && !s.pending {
			C.gx_off(r.txn, s.id)
		}
		if keep {
			kept = append(kept, s)
		}
	}
	n.subs = kept
	for _, ev := range wanted {
		has := false
		for _, s := range n.subs {
			if s.event == ev {
				has = true
				break
			}
		}
		if !has {
			n.subs = append(n.subs, r.subscribe(refExisting(n.ctrl), ev, n.state))
		}
	}
}

func (r *reconciler) diffModel(n *rtNode, id uint32) {
	model := r.arena.els[id].model
	r.arena.els[id].model = nil
	if model.equals(n.model) {
		return
	}
	next := model
	if next == nil && n.model != nil {
		e := n.model.empty()
		next = &e
	}
	if next != nil {
		if !applyModel(r.txn, refExisting(n.ctrl), next) {
			panic(fmt.Sprintf("apply model failed for control type %d", n.ty))
		}
	}
	n.model = model
}

func (r *reconciler) update(n *rtNode, id uint32, memo *memoTag) *rtNode {
	r.realize(id, n.state.window)
	if memo != nil {
		n.state.stale = false
	}
	if r.diffProps(n, id) {
		n.props = append([]propEntry(nil), r.arena.els[id].props...)
	}
	r.diffModel(n, id)
	d := &r.arena.els[id]
	if d.hasFocus && (!n.hasFocus || d.focus != n.focus) {
		ref := refExisting(n.ctrl)
		r.focus = &ref
	}
	hooks, wanted := r.wantedEvents(id)
	n.state.handlers = hooks
	r.diffSubs(n, wanted)
	saved := r.owner
	if memo != nil {
		r.owner = n.state
	}
	oldKids := n.kids
	n.kids = r.kids(oldKids, d.kids, refExisting(n.ctrl))
	r.owner = saved
	n.hasKey = d.hasKey
	n.key = d.key
	n.hasFocus = d.hasFocus
	n.focus = d.focus
	n.memo = memo
	return n
}

type matchKey struct {
	isMemo bool
	key    uint64
	ty     uint32
}

func indexOldNodes(old []*rtNode) (map[matchKey]int, []int) {
	keyed := make(map[matchKey]int)
	var unkeyed []int
	for i, n := range old {
		if n.memo != nil {
			keyed[matchKey{isMemo: true, key: n.memo.key}] = i
		} else if n.hasKey {
			keyed[matchKey{key: n.key, ty: n.ty}] = i
		} else {
			unkeyed = append(unkeyed, i)
		}
	}
	return keyed, unkeyed
}

func (r *reconciler) matchNode(d *elData, old []*rtNode, keyed map[matchKey]int, unkeyed []int, ui *int) int {
	if d.memo != nil {
		return takeMatchedKey(keyed, matchKey{isMemo: true, key: d.memo.key})
	}
	if d.hasKey {
		return takeMatchedKey(keyed, matchKey{key: d.key, ty: d.ty})
	}
	if *ui >= len(unkeyed) {
		return -1
	}
	idx := unkeyed[*ui]
	if old[idx].ty != d.ty {
		return -1
	}
	*ui++
	return idx
}

func takeMatchedKey(keyed map[matchKey]int, mk matchKey) int {
	idx, ok := keyed[mk]
	if !ok {
		return -1
	}
	delete(keyed, mk)
	return idx
}

func (r *reconciler) matches(old []*rtNode, next []uint32) []int {
	keyed, unkeyed := indexOldNodes(old)
	ui := 0
	out := make([]int, len(next))
	for i, id := range next {
		out[i] = r.matchNode(&r.arena.els[id], old, keyed, unkeyed, &ui)
	}
	return out
}

func (r *reconciler) adopt(prev *rtNode, id uint32, parent, before nodeRef, memo *memoTag) (*rtNode, bool) {
	ty := r.arena.els[id].ty
	if prev != nil && prev.ty == ty {
		return r.update(prev, id, memo), true
	}
	if prev != nil {
		r.discard(prev)
	}
	return r.create(id, parent, before, memo), false
}

func (r *reconciler) unwrapMemo(id uint32) uint32 {
	for r.arena.els[id].memo != nil {
		idx := r.arena.els[id].memo.build
		fn := r.arena.memos[idx]
		if fn == nil {
			break
		}
		r.arena.memos[idx] = nil
		id = fn()
	}
	return id
}

func (r *reconciler) place(prev *rtNode, id uint32, parent, before nodeRef) (*rtNode, bool) {
	ms := r.arena.els[id].memo
	if ms == nil {
		return r.adopt(prev, id, parent, before, nil)
	}
	rev := ms.rev
	if !ms.hasRev {
		rev = regionRev(ms.key)
	}
	tag := &memoTag{key: ms.key, rev: rev}
	if prev != nil && prev.memo != nil && prev.memo.key == tag.key && prev.memo.rev == tag.rev && !prev.state.stale && !r.resub {
		return prev, true
	}
	built := r.unwrapMemo(id)
	return r.adopt(prev, built, parent, before, tag)
}

func (r *reconciler) kids(old []*rtNode, next []uint32, parent nodeRef) []*rtNode {
	assign := r.matches(old, next)
	stay := stays(assign)
	out := make([]*rtNode, len(next))
	nextRef := refNone()
	for i := len(next) - 1; i >= 0; i-- {
		var prev *rtNode
		if oi := assign[i]; oi >= 0 {
			prev = old[oi]
			old[oi] = nil
		}
		n, reused := r.place(prev, next[i], parent, nextRef)
		if reused && !stay[i] {
			t := n.target()
			C.gx_move(r.txn, C.uint64_t(parent.value), C.int(t.kind), C.uint64_t(t.value), C.int(nextRef.kind), C.uint64_t(nextRef.value))
		}
		nextRef = n.target()
		out[i] = n
	}
	for _, leftover := range old {
		if leftover != nil {
			r.discard(leftover)
		}
	}
	return out
}

func (r *reconciler) discard(n *rtNode) {
	C.gx_drop(r.txn, C.uint64_t(n.ctrl))
	r.graveyard = append(r.graveyard, n)
}

func tailPos(tails, seq []int, v int) int {
	lo, hi := 0, len(tails)
	for lo < hi {
		mid := (lo + hi) / 2
		if seq[tails[mid]] < v {
			lo = mid + 1
			continue
		}
		hi = mid
	}
	return lo
}

func increasing(seq []int) []bool {
	tails := make([]int, 0, len(seq))
	prev := make([]int, len(seq))
	for i := range prev {
		prev[i] = -1
	}
	for i, v := range seq {
		lo := tailPos(tails, seq, v)
		if lo > 0 {
			prev[i] = tails[lo-1]
		}
		if lo == len(tails) {
			tails = append(tails, i)
		} else {
			tails[lo] = i
		}
	}
	keep := make([]bool, len(seq))
	cur := -1
	if len(tails) > 0 {
		cur = tails[len(tails)-1]
	}
	for cur >= 0 {
		keep[cur] = true
		cur = prev[cur]
	}
	return keep
}

func stays(assign []int) []bool {
	matched := make([]int, 0, len(assign))
	seq := make([]int, 0, len(assign))
	for i, v := range assign {
		if v >= 0 {
			matched = append(matched, i)
			seq = append(seq, v)
		}
	}
	out := make([]bool, len(assign))
	for k, keep := range increasing(seq) {
		out[matched[k]] = keep
	}
	return out
}

type strBlob struct {
	data []byte
}

func (b *strBlob) push(s string) C.int32_t {
	off := C.int32_t(len(b.data))
	b.data = append(b.data, s...)
	b.data = append(b.data, 0)
	return off
}

func (b *strBlob) pushOpt(s string) C.int32_t {
	if s == "" {
		return -1
	}
	return b.push(s)
}

func (b *strBlob) ptr() *C.char {
	if len(b.data) == 0 {
		return nil
	}
	return (*C.char)(unsafe.Pointer(&b.data[0]))
}

func applyModelStrings(txn *C.XtkTxn, target nodeRef, items []string) bool {
	var blob strBlob
	offs := make([]C.int32_t, len(items))
	for i, s := range items {
		offs[i] = blob.push(s)
	}
	var offPtr *C.int32_t
	if len(offs) > 0 {
		offPtr = &offs[0]
	}
	return bool(C.gx_setitems(txn, C.int(target.kind), C.uint64_t(target.value), blob.ptr(), offPtr, C.int(len(items))))
}

func applyModelTabs(txn *C.XtkTxn, target nodeRef, tabs []TabItem) bool {
	var blob strBlob
	iconOffs := make([]C.int32_t, len(tabs))
	labelOffs := make([]C.int32_t, len(tabs))
	for i, t := range tabs {
		iconOffs[i] = blob.pushOpt(t.Icon)
		labelOffs[i] = blob.push(t.Label)
	}
	var ip, lp *C.int32_t
	if len(tabs) > 0 {
		ip, lp = &iconOffs[0], &labelOffs[0]
	}
	return bool(C.gx_settabs(txn, C.int(target.kind), C.uint64_t(target.value), blob.ptr(), ip, lp, C.int(len(tabs))))
}

func applyModelSelector(txn *C.XtkTxn, target nodeRef, items []SelectorItem) bool {
	var blob strBlob
	textOffs := make([]C.int32_t, len(items))
	iconOffs := make([]C.int32_t, len(items))
	disabled := make([]C.uint8_t, len(items))
	for i, it := range items {
		textOffs[i] = blob.push(it.Text)
		iconOffs[i] = blob.pushOpt(it.Icon)
		if it.Disabled {
			disabled[i] = 1
		}
	}
	var tp, ip *C.int32_t
	var dp *C.uint8_t
	if len(items) > 0 {
		tp, ip, dp = &textOffs[0], &iconOffs[0], &disabled[0]
	}
	return bool(C.gx_setselitems(txn, C.int(target.kind), C.uint64_t(target.value), blob.ptr(), tp, ip, dp, C.int(len(items))))
}

func applyModelNav(txn *C.XtkTxn, target nodeRef, m *elModel) bool {
	var blob strBlob
	kinds := make([]C.uint32_t, len(m.navItems))
	iconOffs := make([]C.int32_t, len(m.navItems))
	labelOffs := make([]C.int32_t, len(m.navItems))
	for i, it := range m.navItems {
		kinds[i] = C.uint32_t(it.Kind)
		iconOffs[i] = blob.pushOpt(it.Icon)
		labelOffs[i] = blob.pushOpt(it.Label)
	}
	titleOff := C.int32_t(-1)
	if m.navTitle != nil {
		titleOff = blob.push(*m.navTitle)
	}
	var kp *C.uint32_t
	var ip, lp *C.int32_t
	if len(m.navItems) > 0 {
		kp, ip, lp = &kinds[0], &iconOffs[0], &labelOffs[0]
	}
	return bool(C.gx_setnav(txn, C.int(target.kind), C.uint64_t(target.value), kp, blob.ptr(), ip, lp, C.int(len(m.navItems)), C.int(m.navBar), titleOff))
}

func nodeFlags(n TreeNode) C.uint8_t {
	var f C.uint8_t
	if n.Expanded {
		f |= 1
	}
	if n.Disabled {
		f |= 2
	}
	if n.Checked {
		f |= 4
	}
	return f
}

func flattenTree(nodes []TreeNode, depth int32, blob *strBlob, textOffs, iconOffs, depths *[]C.int32_t, flags *[]C.uint8_t) {
	for _, n := range nodes {
		*textOffs = append(*textOffs, blob.push(n.Text))
		*iconOffs = append(*iconOffs, blob.pushOpt(n.Icon))
		*flags = append(*flags, nodeFlags(n))
		*depths = append(*depths, C.int32_t(depth))
		flattenTree(n.Children, depth+1, blob, textOffs, iconOffs, depths, flags)
	}
}

func applyModelTree(txn *C.XtkTxn, target nodeRef, nodes []TreeNode) bool {
	var blob strBlob
	var textOffs, iconOffs, depths []C.int32_t
	var flags []C.uint8_t
	flattenTree(nodes, 0, &blob, &textOffs, &iconOffs, &depths, &flags)
	var tp, ip, dp *C.int32_t
	var fp *C.uint8_t
	if len(textOffs) > 0 {
		tp, ip, fp, dp = &textOffs[0], &iconOffs[0], &flags[0], &depths[0]
	}
	return bool(C.gx_settree(txn, C.int(target.kind), C.uint64_t(target.value), C.int(len(textOffs)), blob.ptr(), tp, ip, fp, dp))
}

func applyModel(txn *C.XtkTxn, target nodeRef, m *elModel) bool {
	switch m.kind {
	case modelStrings:
		return applyModelStrings(txn, target, m.strings)
	case modelTabs:
		return applyModelTabs(txn, target, m.tabs)
	case modelSelector:
		return applyModelSelector(txn, target, m.selector)
	case modelNav:
		return applyModelNav(txn, target, m)
	case modelTree:
		return applyModelTree(txn, target, m.tree)
	default:
		return true
	}
}

func utf16Ptr(s string) []uint16 {
	runes := []rune(s)
	out := make([]uint16, 0, len(runes)+1)
	for _, r := range runes {
		if r <= 0xffff {
			out = append(out, uint16(r))
		} else {
			r -= 0x10000
			out = append(out, 0xd800+uint16(r>>10), 0xdc00+uint16(r&0x3ff))
		}
	}
	return append(out, 0)
}

func runStatic(win Window, app App) int {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	w := normalizeWindow(win)
	title := utf16Ptr(w.Title)
	flux := C.gx_app_create((*C.uint16_t)(unsafe.Pointer(&title[0])), C.int(w.Width), C.int(w.Height), C.int(w.Theme), toCBackdrop(w.Backdrop))
	if flux == nil {
		return 1
	}
	host := C.gx_app_attachhost(flux)
	if host == nil {
		C.gx_app_destroy_all(flux, nil)
		return 1
	}
	rt := newRuntimeCore(
		flux,
		host,
		func(raw any) {
			app.Update(raw)
		},
		func(a *arena) uint32 {
			var c Child
			withBuild(a, nil, func() {
				c = app.View()
			})
			if c == nil {
				panic("View returned nil")
			}
			return c.asEl().id
		},
	)
	code := int(C.gx_app_run_loop(flux, C.uintptr_t(rt.rtHandle)))
	setLiveApp(nil)
	rt.close()
	C.gx_app_destroy_all(flux, host)
	return code
}
