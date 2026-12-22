package xent

import (
	"fmt"
	"math"
	"runtime"
	"slices"
)

type eventSub struct {
	event   uint32
	pending bool
	token   uint32
	id      uint64
}

type nodeRef struct {
	kind  int
	value uint64
}

func refExisting(ctrl uint64) nodeRef {
	return nodeRef{kind: int(cXTK_REF_EXISTING), value: ctrl}
}

func refLocal(id uint32) nodeRef {
	return nodeRef{kind: int(cXTK_REF_LOCAL), value: uint64(id)}
}

func refNone() nodeRef {
	return nodeRef{kind: int(cXTK_REF_NONE), value: 0}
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
	handle     uintptr
	handlers   []elHook
	window     *windowState
	echoSrc    uint64
	echoRev    uint64
	userEvents uint64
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
		freeHandle(s.handle)
		s.handle = 0
	}
}

type rtNode struct {
	ctrl     uint64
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
	case cXTK_VALUE_F32:
		return math.Float32bits(float32(a.d)) == math.Float32bits(float32(b.d))
	case cXTK_VALUE_F64:
		return math.Float64bits(a.d) == math.Float64bits(b.d)
	case cXTK_VALUE_STRING:
		return a.s == b.s
	case cXTK_VALUE_BYTES:
		return slices.Equal(a.b, b.b)
	default:
		return a.i == b.i
	}
}

var zeroPropKinds = map[uint8]propVal{
	cXTK_VALUE_F32:      f32Value(0),
	cXTK_VALUE_F64:      f64Value(0),
	cXTK_VALUE_I32:      i32Value(0),
	cXTK_VALUE_BOOL:     boolValue(false),
	cXTK_VALUE_ENUM:     enumValue(0),
	cXTK_VALUE_COLOR:    colorValue(0),
	cXTK_VALUE_RESOURCE: resourceValue(0),
	cXTK_VALUE_STRING:   strValue(""),
	cXTK_VALUE_BYTES:    bytesValue(nil),
}

func propValReset(old propVal, propID uint32, ty uint32) propVal {
	if old.kind == cXTK_VALUE_F32 && (propID == cXTK_PROP_WIDTH || propID == cXTK_PROP_HEIGHT) {
		return f32Value(float32(math.NaN()))
	}
	if old.kind == cXTK_VALUE_BOOL && propID == cXTK_PROP_TAB_STOP {
		return boolValue(gxCatalogTabstop(ty))
	}
	if old.kind == cXTK_VALUE_BOOL && propID == cXTK_PROP_ENABLED {
		return boolValue(true)
	}
	if old.kind == cXTK_VALUE_I32 && propID == cXTK_PROP_TAB_INDEX {
		return i32Value(math.MaxInt32)
	}
	if v, ok := zeroPropKinds[old.kind]; ok {
		return v
	}
	return old
}

type runtimeCore struct {
	flux     uintptr
	host     uintptr
	scene    uintptr
	root     uint64
	tree     *rtNode
	resub    bool
	dirty    bool
	queue    []any
	arena    *arena
	rtHandle uintptr
	updateFn func(any)
	viewFn   func(*arena) uint32
}

func newRuntimeCore(flux, host uintptr, updateFn func(any), viewFn func(*arena) uint32) *runtimeCore {
	scene := gxSceneNew(host)
	if scene == 0 {
		panic("failed to create xtk scene")
	}
	rt := &runtimeCore{
		flux:     flux,
		host:     host,
		scene:    scene,
		root:     gxSceneRoot(scene),
		dirty:    true,
		arena:    newArena(),
		updateFn: updateFn,
		viewFn:   viewFn,
	}
	rt.rtHandle = newHandle(rt)
	setLiveApp(flux)
	return rt
}

func (rt *runtimeCore) wake() {
	if rt.flux != 0 {
		gxAppRedrawNow(rt.flux)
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
		freeHandle(rt.rtHandle)
		rt.rtHandle = 0
	}
	releaseNodeHandles(rt.tree)
	rt.tree = nil
	if rt.scene != 0 {
		gxSceneFree(rt.scene)
		rt.scene = 0
	}
}

func (rt *runtimeCore) dropTree(tree *rtNode) {
	if tree == nil || rt.scene == 0 {
		return
	}
	txn := gxTxnBegin(rt.scene)
	if txn == 0 {
		return
	}
	if !gxDrop(txn, tree.ctrl) {
		gxTxnAbort(txn)
		return
	}
	res, _ := gxTxnCommit(txn)
	if res == 0 {
		gxTxnAbort(txn)
	} else {
		gxResultDestroy(res)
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
	txn := gxTxnBegin(rt.scene)
	if txn == 0 {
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
	res, diag := gxTxnCommit(txn)
	if res == 0 {
		panic(fmt.Sprintf("commit failed: stage %d error %d op %d", diag[0], diag[1], diag[2]))
	}
	node := next[0]
	resolveNode(node, res)
	rt.applyFocusAfter(rec.focus, res)
	gxResultDestroy(res)
	for _, dead := range rec.graveyard {
		releaseNodeHandles(dead)
	}
	rt.tree = node
	rt.resub = false
	rt.arena.reset()
}

func (rt *runtimeCore) applyFocusAfter(target *nodeRef, res uintptr) {
	if target == nil || rt.flux == 0 {
		return
	}
	var ctrl uint64
	if target.kind == int(cXTK_REF_LOCAL) {
		ctrl = gxResultCtrl(res, uint32(target.value))
	} else {
		ctrl = target.value
	}
	gxAppSetFocus(rt.flux, ctrl)
}

func resolveNode(n *rtNode, res uintptr) {
	if n.hasLocal {
		n.ctrl = gxResultCtrl(res, n.local)
		n.hasLocal = false
	}
	for i := range n.subs {
		if n.subs[i].pending {
			n.subs[i].id = gxResultSub(res, n.subs[i].token)
			n.subs[i].pending = false
		}
	}
	for _, k := range n.kids {
		resolveNode(k, res)
	}
}

func gxFrameTrampoline(rtHandle uintptr) uintptr {
	rt, ok := getHandle(rtHandle).(*runtimeCore)
	if ok && rt != nil {
		rt.frame()
	}
	return 0
}

func gxEventTrampoline(handle uintptr, ev *gxEvent) uintptr {
	state, ok := getHandle(handle).(*nodeState)
	if !ok || state == nil {
		return uintptr(cXTK_EVENT_CONTINUE)
	}
	rt, ok := getHandle(state.rtHandle).(*runtimeCore)
	if !ok || rt == nil {
		return uintptr(cXTK_EVENT_CONTINUE)
	}
	if ev.id == cXTK_EVENT_REALIZE {
		state.window = &windowState{
			first: ev.i1,
			last:  ev.i2,
			lanes: int32(ev.u1),
		}
		state.markStale()
		rt.dirty = true
		rt.wake()
		return uintptr(cXTK_EVENT_HANDLED)
	}
	if ev.changeRev > state.echoRev {
		state.echoSrc = ev.changeSrc
		state.echoRev = ev.changeRev
	}
	if ev.cause == cXTK_EVENT_CAUSE_USER && ev.id < 64 {
		state.userEvents |= uint64(1) << ev.id
	}
	var handler erasedFn
	for _, h := range state.handlers {
		if h.event == ev.id {
			handler = h.fn
			break
		}
	}
	if handler == nil {
		return uintptr(cXTK_EVENT_CONTINUE)
	}
	msg, disp, handled := handler(ev)
	if !handled {
		return uintptr(cXTK_EVENT_CONTINUE)
	}
	rt.queue = append(rt.queue, msg)
	rt.wake()
	return uintptr(disp)
}

type reconciler struct {
	rt        *runtimeCore
	arena     *arena
	txn       uintptr
	graveyard []*rtNode
	resub     bool
	owner     *nodeState
	focus     *nodeRef
}

func (r *reconciler) propF32(id uint32, propID uint32, fallback float32) float32 {
	for _, p := range r.arena.els[id].props {
		if p.id == propID && p.v.kind == cXTK_VALUE_F32 && float32(p.v.d) > 0 {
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

func (r *reconciler) realizeItem(id uint32, rowTy uint32, itemFn itemBuildFn, rowIndex, itemIndex, span int) {
	row := r.arena.push(rowTy)
	r.arena.els[row].hasKey = true
	r.arena.els[row].key = uint64(rowIndex % span)
	kid := itemFn(itemIndex)
	r.arena.addKid(row, kid)
	r.arena.addKid(id, row)
}

func (r *reconciler) realizeHeader(id uint32, headerFn itemBuildFn, group int) {
	gxUseCtrl(cXTK_CTRL_GROUPHEADER)
	head := r.arena.push(cXTK_CTRL_GROUPHEADER)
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
		rows := int32(math.Ceil(float64(r.propF32(id, cXTK_PROP_HEIGHT, 600.0) / r.propF32(id, cXTK_PROP_ITEM_HEIGHT, 40.0))))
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
		r.realizeItem(id, cXTK_CTRL_LISTITEM, itemFn, int(i), int(a), span)
	}
}

func treeFlatCount(nodes []TreeNode) int32 {
	var total int32
	for _, n := range nodes {
		total++
		if n.Expanded && len(n.Children) > 0 {
			total += treeFlatCount(n.Children)
		}
	}
	return total
}

func (r *reconciler) realize(id uint32, win *windowState) {
	it := r.arena.els[id].items
	if it == nil {
		return
	}
	isTree := r.arena.els[id].ty == cXTK_CTRL_TREE
	var groups *groupsSpec
	var count int32
	if isTree {
		if m := r.arena.els[id].model; m != nil && m.kind == modelTree {
			count = treeFlatCount(m.tree)
		}
	} else {
		groups = r.arena.els[id].groups
		count = int32(it.count)
		if groups != nil {
			total := int32(0)
			for _, c := range groups.counts {
				total += c
			}
			count = total + int32(len(groups.counts))
			r.arena.setProp(id, cXTK_PROP_ITEM_COUNT, i32Value(total))
		}
	}
	if count <= 0 {
		r.arena.setProp(id, cXTK_PROP_REALIZED_FIRST, i32Value(0))
		return
	}
	first, last := r.computeWindow(id, win, groups, count)
	r.arena.setProp(id, cXTK_PROP_REALIZED_FIRST, i32Value(first))
	itemFn := r.arena.items[it.fn]
	span := max(1, int(last-first+1))
	rowTy := cXTK_CTRL_LISTITEM
	if isTree {
		rowTy = cXTK_CTRL_TREEITEM
	}
	gxUseCtrl(rowTy)
	if groups != nil {
		r.realizeGrouped(id, itemFn, groups, first, last, span)
		return
	}
	for i := int(first); i <= int(last); i++ {
		r.realizeItem(id, rowTy, itemFn, i, i, span)
	}
}

func (r *reconciler) wantedEvents(id uint32) ([]elHook, []uint32) {
	hooks := append([]elHook(nil), r.arena.els[id].hooks...)
	wanted := make([]uint32, 0, len(hooks)+1)
	for _, h := range hooks {
		wanted = append(wanted, h.event)
	}
	if r.arena.els[id].items != nil {
		wanted = append(wanted, cXTK_EVENT_REALIZE)
	}
	return hooks, wanted
}

func (r *reconciler) subscribe(target nodeRef, event uint32, state *nodeState) eventSub {
	tok := gxOn(r.txn, target.kind, target.value, event, state.handle)
	if tok == cXTK_LOCAL_INVALID {
		panic(fmt.Sprintf("subscribe event %d failed", event))
	}
	return eventSub{event: event, pending: true, token: tok}
}

func (r *reconciler) insert(id uint32, ty uint32, parent, before nodeRef) (uint32, []propEntry) {
	props := r.arena.els[id].props
	n := len(props)
	owned := make([]propEntry, n)
	if n == 0 {
		loc := gxCreate(r.txn, ty, parent.kind, parent.value, before.kind, before.value, 0, nil, nil, nil, nil, nil, nil, nil)
		if loc == cXTK_LOCAL_INVALID {
			panic(fmt.Sprintf("create control type %d failed", ty))
		}
		return loc, owned
	}
	ids := make([]uint32, n)
	kinds := make([]uint8, n)
	ivals := make([]int64, n)
	dvals := make([]float64, n)
	offs := make([]uint32, n)
	lens := make([]uint32, n)
	var blob []byte
	for i, p := range props {
		ids[i] = p.id
		kinds[i] = p.v.kind
		ivals[i] = p.v.i
		dvals[i] = p.v.d
		if p.v.kind == cXTK_VALUE_STRING {
			offs[i] = uint32(len(blob))
			lens[i] = uint32(len(p.v.s))
			blob = append(blob, p.v.s...)
			blob = append(blob, 0)
		} else if p.v.kind == cXTK_VALUE_BYTES {
			offs[i] = uint32(len(blob))
			lens[i] = uint32(len(p.v.b))
			blob = append(blob, p.v.b...)
		}
		owned[i] = p
	}
	loc := gxCreate(r.txn, ty, parent.kind, parent.value, before.kind, before.value, uint32(n), ids, kinds, ivals, dvals, blob, offs, lens)
	if loc == cXTK_LOCAL_INVALID {
		panic(fmt.Sprintf("create control type %d failed", ty))
	}
	return loc, owned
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
	st.handle = newHandle(st)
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
	var out [cXTK_MIRROR_MAX]uint32
	for ev := uint32(1); ev < 64; ev++ {
		if mask&(uint64(1)<<ev) == 0 {
			continue
		}
		cnt := gxCatalogMirrors(n.ty, ev, &out)
		for i := uint32(0); i < cnt; i++ {
			ids = append(ids, out[i])
		}
	}
	return ids
}

func (r *reconciler) setProp(ctrl uint64, id uint32, v propVal, src, rev uint64) {
	if !gxSet(r.txn, ctrl, id, v, src, rev) {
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
			gxOff(r.txn, s.id)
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
			gxMove(r.txn, parent.value, t.kind, t.value, nextRef.kind, nextRef.value)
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
	gxDrop(r.txn, n.ctrl)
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

func (b *strBlob) push(s string) int32 {
	off := int32(len(b.data))
	b.data = append(b.data, s...)
	b.data = append(b.data, 0)
	return off
}

func (b *strBlob) pushOpt(s string) int32 {
	if s == "" {
		return -1
	}
	return b.push(s)
}

func applyModelStrings(txn uintptr, target nodeRef, items []string) bool {
	var blob strBlob
	offs := make([]int32, len(items))
	for i, s := range items {
		offs[i] = blob.push(s)
	}
	return gxSetItems(txn, target.kind, target.value, blob.data, offs, len(items))
}

func applyModelTabs(txn uintptr, target nodeRef, tabs []TabItem) bool {
	var blob strBlob
	iconOffs := make([]int32, len(tabs))
	labelOffs := make([]int32, len(tabs))
	for i, t := range tabs {
		iconOffs[i] = blob.pushOpt(t.Icon)
		labelOffs[i] = blob.push(t.Label)
	}
	return gxSetTabs(txn, target.kind, target.value, blob.data, iconOffs, labelOffs, len(tabs))
}

func applyModelSelector(txn uintptr, target nodeRef, items []SelectorItem) bool {
	var blob strBlob
	textOffs := make([]int32, len(items))
	iconOffs := make([]int32, len(items))
	disabled := make([]uint8, len(items))
	for i, it := range items {
		textOffs[i] = blob.push(it.Text)
		iconOffs[i] = blob.pushOpt(it.Icon)
		if it.Disabled {
			disabled[i] = 1
		}
	}
	return gxSetSelItems(txn, target.kind, target.value, blob.data, textOffs, iconOffs, disabled, len(items))
}

func applyModelNav(txn uintptr, target nodeRef, m *elModel) bool {
	var blob strBlob
	kinds := make([]uint32, len(m.navItems))
	iconOffs := make([]int32, len(m.navItems))
	labelOffs := make([]int32, len(m.navItems))
	for i, it := range m.navItems {
		kinds[i] = uint32(it.Kind)
		iconOffs[i] = blob.pushOpt(it.Icon)
		labelOffs[i] = blob.pushOpt(it.Label)
	}
	titleOff := int32(-1)
	if m.navTitle != nil {
		titleOff = blob.push(*m.navTitle)
	}
	return gxSetNav(txn, target.kind, target.value, kinds, blob.data, iconOffs, labelOffs, len(m.navItems), int(m.navBar), titleOff)
}

func nodeFlags(n TreeNode) uint8 {
	var f uint8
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

func flattenTree(nodes []TreeNode, depth int32, blob *strBlob, textOffs, iconOffs, depths *[]int32, flags *[]uint8) {
	for _, n := range nodes {
		*textOffs = append(*textOffs, blob.push(n.Text))
		*iconOffs = append(*iconOffs, blob.pushOpt(n.Icon))
		*flags = append(*flags, nodeFlags(n))
		*depths = append(*depths, depth)
		flattenTree(n.Children, depth+1, blob, textOffs, iconOffs, depths, flags)
	}
}

func applyModelTree(txn uintptr, target nodeRef, nodes []TreeNode) bool {
	var blob strBlob
	var textOffs, iconOffs, depths []int32
	var flags []uint8
	flattenTree(nodes, 0, &blob, &textOffs, &iconOffs, &depths, &flags)
	return gxSetTree(txn, target.kind, target.value, len(textOffs), blob.data, textOffs, iconOffs, flags, depths)
}

func applyModel(txn uintptr, target nodeRef, m *elModel) bool {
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
	flux := gxAppCreate(title, w.Width, w.Height, int(w.Theme), toCBackdrop(w.Backdrop))
	if flux == 0 {
		return 1
	}
	host := gxAppAttachHost(flux)
	if host == 0 {
		gxAppDestroyAll(flux, 0)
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
	code := gxAppRunLoop(flux, rt.rtHandle)
	setLiveApp(0)
	rt.close()
	gxAppDestroyAll(flux, host)
	return code
}
