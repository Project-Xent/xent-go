package xent

import (
	"fmt"
	"math"
	"slices"
	"unsafe"
)

type Child interface {
	asEl() El
}

type erasedFn func(*gxEvent) (any, uint32, bool)

type elHook struct {
	event uint32
	fn    erasedFn
}

type modelKind uint8

const (
	modelNone modelKind = iota
	modelStrings
	modelTabs
	modelSelector
	modelNav
	modelTree
)

type elModel struct {
	kind     modelKind
	strings  []string
	tabs     []TabItem
	selector []SelectorItem
	navItems []NavItem
	navBar   uint8
	navTitle *string
	tree     []TreeNode
}

func (m *elModel) empty() elModel {
	return elModel{kind: m.kind}
}

func navModelEqual(m, o *elModel) bool {
	titleEq := (m.navTitle == nil && o.navTitle == nil) ||
		(m.navTitle != nil && o.navTitle != nil && *m.navTitle == *o.navTitle)
	return m.navBar == o.navBar && titleEq && slices.Equal(m.navItems, o.navItems)
}

func (m *elModel) equals(o *elModel) bool {
	if m == nil || o == nil {
		return m == o
	}
	if m.kind != o.kind {
		return false
	}
	switch m.kind {
	case modelStrings:
		return slices.Equal(m.strings, o.strings)
	case modelTabs:
		return slices.Equal(m.tabs, o.tabs)
	case modelSelector:
		return slices.Equal(m.selector, o.selector)
	case modelNav:
		return navModelEqual(m, o)
	case modelTree:
		return treeEqual(m.tree, o.tree)
	default:
		return true
	}
}

func treeEqual(a, b []TreeNode) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Text != b[i].Text || a[i].Icon != b[i].Icon || a[i].Expanded != b[i].Expanded ||
			a[i].Disabled != b[i].Disabled || a[i].Checked != b[i].Checked ||
			!treeEqual(a[i].Children, b[i].Children) {
			return false
		}
	}
	return true
}

type memoSpec struct {
	key    uint64
	hasRev bool
	rev    uint64
	build  uint32
}

type itemsSpec struct {
	count int
	fn    uint32
}

type groupsSpec struct {
	counts []int32
	fn     uint32
}

type elData struct {
	ty       uint32
	hasKey   bool
	key      uint64
	hasFocus bool
	focus    uint64
	props    []propEntry
	kids     []uint32
	hooks    []elHook
	items    *itemsSpec
	groups   *groupsSpec
	memo     *memoSpec
	model    *elModel
}

type itemBuildFn func(int) uint32
type memoBuildFn func() uint32

type arena struct {
	els   []elData
	items []itemBuildFn
	memos []memoBuildFn
}

func newArena() *arena {
	return &arena{
		els:   make([]elData, 0, 64),
		items: make([]itemBuildFn, 0, 8),
		memos: make([]memoBuildFn, 0, 8),
	}
}

func (a *arena) reset() {
	a.els = a.els[:0]
	a.items = a.items[:0]
	a.memos = a.memos[:0]
}

func (a *arena) push(ty uint32) uint32 {
	id := uint32(len(a.els))
	a.els = append(a.els, elData{ty: ty})
	return id
}

func (a *arena) setProp(id uint32, propID uint32, v propVal) {
	d := &a.els[id]
	for i := range d.props {
		if d.props[i].id == propID {
			d.props[i].v = v
			return
		}
	}
	d.props = append(d.props, propEntry{id: propID, v: v})
}

func (a *arena) setHook(id uint32, event uint32, fn erasedFn) {
	d := &a.els[id]
	for i := range d.hooks {
		if d.hooks[i].event == event {
			d.hooks[i].fn = fn
			return
		}
	}
	d.hooks = append(d.hooks, elHook{event: event, fn: fn})
}

func (a *arena) addKid(id uint32, kid uint32) {
	a.els[id].kids = append(a.els[id].kids, kid)
}

func (a *arena) ensureModel(id uint32, kind modelKind) *elModel {
	d := &a.els[id]
	if d.model == nil {
		d.model = &elModel{kind: kind}
	}
	return d.model
}

type buildCtx struct {
	arena *arena
	lift  func(Msg) Msg
}

var curBuild buildCtx

func withBuild(a *arena, lift func(Msg) Msg, fn func()) {
	prev := curBuild
	curBuild = buildCtx{arena: a, lift: lift}
	defer func() { curBuild = prev }()
	fn()
}

func activeArena() *arena {
	if curBuild.arena == nil {
		panic("xent controls must be built inside View")
	}
	return curBuild.arena
}

func newEl(ty uint32) El {
	a := activeArena()
	return El{arena: a, id: a.push(ty)}
}

func Memo(key any, revision any, build func() Child) Child {
	return lazy(hashAny(key), true, hashAny(revision), build)
}

func Static(key any, build func() Child) Child {
	return lazy(hashAny(key), true, 0, build)
}

func Region(key any, build func() Child) Child {
	return lazy(hashAny(key), false, 0, build)
}

func lazy(key uint64, hasRev bool, rev uint64, build func() Child) Child {
	a, lift := activeArena(), curBuild.lift
	idx := uint32(len(a.memos))
	a.memos = append(a.memos, func() uint32 {
		var out uint32
		withBuild(a, lift, func() {
			out = build().asEl().id
		})
		return out
	})
	id := a.push(0)
	a.els[id].memo = &memoSpec{key: key, hasRev: hasRev, rev: rev, build: idx}
	return El{arena: a, id: id}
}

type El struct {
	arena *arena
	id    uint32
}

func (e El) asEl() El { return e }

func (e El) setBool(id uint32, v bool)       { e.arena.setProp(e.id, id, boolValue(v)) }
func (e El) setI32(id uint32, v int32)       { e.arena.setProp(e.id, id, i32Value(v)) }
func (e El) setF32(id uint32, v float32)     { e.arena.setProp(e.id, id, f32Value(v)) }
func (e El) setF64(id uint32, v float64)     { e.arena.setProp(e.id, id, f64Value(v)) }
func (e El) setEnum(id uint32, v uint32)     { e.arena.setProp(e.id, id, enumValue(v)) }
func (e El) setColor(id uint32, v uint32)    { e.arena.setProp(e.id, id, colorValue(v)) }
func (e El) setResource(id uint32, v uint64) { e.arena.setProp(e.id, id, resourceValue(v)) }
func (e El) setStr(id uint32, v string)      { e.arena.setProp(e.id, id, strValue(v)) }
func (e El) setBytes(id uint32, v []byte)    { e.arena.setProp(e.id, id, bytesValue(v)) }

func (e El) setSelRanges(id uint32, rs []SelRange) {
	raw := make([]byte, len(rs)*8)
	for i, r := range rs {
		f, l := uint32(r.First), uint32(r.Last)
		raw[i*8+0], raw[i*8+1], raw[i*8+2], raw[i*8+3] = byte(f), byte(f>>8), byte(f>>16), byte(f>>24)
		raw[i*8+4], raw[i*8+5], raw[i*8+6], raw[i*8+7] = byte(l), byte(l>>8), byte(l>>16), byte(l>>24)
	}
	e.setBytes(id, raw)
}

func (e El) setGrad(id uint32, g LinearGrad) {
	s0, s1 := g.S0, g.S1
	if s0 == 0 && s1 == 0 {
		s1 = 1
	}
	raw := make([]byte, 32)
	fs := [6]float32{g.X0, g.Y0, g.X1, g.Y1, s0, s1}
	for i, f := range fs {
		w := f32Bits(f)
		raw[i*4+0], raw[i*4+1], raw[i*4+2], raw[i*4+3] = byte(w), byte(w>>8), byte(w>>16), byte(w>>24)
	}
	for i, c := range [2]uint32{g.C0, g.C1} {
		raw[24+i*4+0], raw[24+i*4+1], raw[24+i*4+2], raw[24+i*4+3] = byte(c>>24), byte(c>>16), byte(c>>8), byte(c)
	}
	e.setBytes(id, raw)
}

func (e El) setF32s(id uint32, xs []float32) {
	raw := make([]byte, len(xs)*4)
	for i, f := range xs {
		w := f32Bits(f)
		raw[i*4+0], raw[i*4+1], raw[i*4+2], raw[i*4+3] = byte(w), byte(w>>8), byte(w>>16), byte(w>>24)
	}
	e.setBytes(id, raw)
}

func (e El) setPoints(id uint32, pts []Point) {
	raw := make([]byte, len(pts)*8)
	for i, p := range pts {
		wx, wy := f32Bits(p.X), f32Bits(p.Y)
		raw[i*8+0], raw[i*8+1], raw[i*8+2], raw[i*8+3] = byte(wx), byte(wx>>8), byte(wx>>16), byte(wx>>24)
		raw[i*8+4], raw[i*8+5], raw[i*8+6], raw[i*8+7] = byte(wy), byte(wy>>8), byte(wy>>16), byte(wy>>24)
	}
	e.setBytes(id, raw)
}

func (e El) key(k uint64) {
	e.arena.els[e.id].hasKey = true
	e.arena.els[e.id].key = k
}

func (e El) focus(token uint64) {
	e.arena.els[e.id].hasFocus = true
	e.arena.els[e.id].focus = token
}

func (e El) kid(id uint32) { e.arena.addKid(e.id, id) }

func (e El) attach(kids ...Child) {
	for _, k := range kids {
		if k != nil {
			e.arena.addKid(e.id, k.asEl().id)
		}
	}
}

func (e El) ContextMenu(items ...Child) El {
	fly := newEl(cXTK_CTRL_MENUFLY)
	fly.attach(items...)
	e.kid(fly.id)
	return e
}

func ContextMenu(target Child, items ...Child) El {
	if target == nil {
		return El{}
	}
	return target.asEl().ContextMenu(items...)
}

func (e El) a11y(a A11y) {
	for _, f := range a.fields {
		e.arena.setProp(e.id, f.id, f.v)
	}
}

func dispatchMsg(msg Msg, lift func(Msg) Msg, disp uint32) (any, uint32, bool) {
	if msg == nil {
		return nil, 0, false
	}
	if lift != nil {
		msg = lift(msg)
		if msg == nil {
			return nil, 0, false
		}
	}
	return msg, disp, true
}

func (e El) on(event uint32, f func(*gxEvent) Msg) {
	lift := curBuild.lift
	e.arena.setHook(e.id, event, func(ev *gxEvent) (any, uint32, bool) {
		return dispatchMsg(f(ev), lift, cXTK_EVENT_HANDLED)
	})
}

func (e El) onValue(event uint32, msg Msg) {
	e.on(event, func(*gxEvent) Msg { return msg })
}

func (e El) onBool(event uint32, f func(bool) Msg) {
	e.on(event, func(ev *gxEvent) Msg { return f(ev.b != 0) })
}

func (e El) onI32(event uint32, f func(int) Msg) {
	e.on(event, func(ev *gxEvent) Msg { return f(int(ev.i1)) })
}

func (e El) onF32(event uint32, f func(float32) Msg) {
	e.on(event, func(ev *gxEvent) Msg { return f(ev.f1) })
}

func (e El) onF64(event uint32, f func(float64) Msg) {
	e.on(event, func(ev *gxEvent) Msg { return f(ev.d1) })
}

func (e El) onStr(event uint32, f func(string) Msg) {
	e.on(event, func(ev *gxEvent) Msg { return f(gxStringN(ev.str, ev.strLen)) })
}

func (e El) onQuery(event uint32, f func(string, int) Msg) {
	e.on(event, func(ev *gxEvent) Msg { return f(gxStringN(ev.str, ev.strLen), int(ev.i1)) })
}

func (e El) onRating(event uint32, f func(float64, int) Msg) {
	e.on(event, func(ev *gxEvent) Msg { return f(ev.d1, int(ev.i1)) })
}

func (e El) onIndexBool(event uint32, f func(int, bool) Msg) {
	e.on(event, func(ev *gxEvent) Msg { return f(int(ev.i1), ev.b != 0) })
}

func (e El) onRange(event uint32, f func(float32, float32) Msg) {
	e.on(event, func(ev *gxEvent) Msg { return f(ev.f1, ev.f2) })
}

func (e El) onRanges(event uint32, f func([]SelRange, int) Msg) {
	e.on(event, func(ev *gxEvent) Msg {
		n := int(ev.rangesCount)
		var out []SelRange
		if ev.ranges != nil && n > 0 {
			out = make([]SelRange, n)
			raw := unsafe.Slice(ev.ranges, n)
			for i := 0; i < n; i++ {
				out[i] = SelRange{First: raw[i].first, Last: raw[i].last}
			}
		}
		return f(out, int(ev.i1))
	})
}

func (e El) onScroll(event uint32, f func(ScrollPos) Msg) {
	e.on(event, func(ev *gxEvent) Msg {
		return f(ScrollPos{X: ev.f1, Y: ev.f2, MaxX: ev.f3, MaxY: ev.f4})
	})
}

func (e El) onMove(event uint32, f func(int, int) Msg) {
	e.on(event, func(ev *gxEvent) Msg { return f(int(ev.i1), int(ev.i2)) })
}

func (e El) onKey(event uint32, f func(KeyEvent) Msg) {
	lift := curBuild.lift
	disp := cXTK_EVENT_HANDLED | cXTK_EVENT_PREVENT_DEFAULT | cXTK_EVENT_STOP_PROPAGATION
	e.arena.setHook(e.id, event, func(ev *gxEvent) (any, uint32, bool) {
		return dispatchMsg(f(keyEventFromRaw(ev.u1, ev.u2)), lift, disp)
	})
}

func (e El) items(count int, fn func(int) Child) {
	if count < 0 {
		count = 0
	}
	if e.arena.els[e.id].ty != cXTK_CTRL_TREE {
		e.setI32(cXTK_PROP_ITEM_COUNT, int32(count))
	}
	a, lift := e.arena, curBuild.lift
	idx := uint32(len(a.items))
	a.items = append(a.items, func(i int) uint32 {
		var out uint32
		withBuild(a, lift, func() {
			out = fn(i).asEl().id
		})
		return out
	})
	a.els[e.id].items = &itemsSpec{count: count, fn: idx}
}

func (e El) groups(counts []int, header func(int) Child) {
	c32 := make([]int32, len(counts))
	raw := make([]byte, 0, len(counts)*4)
	for i, n := range counts {
		if n < 0 {
			n = 0
		}
		c32[i] = int32(n)
		v := uint32(c32[i])
		raw = append(raw, byte(v), byte(v>>8), byte(v>>16), byte(v>>24))
	}
	e.setBytes(cXTK_PROP_GROUPS, raw)
	a, lift := e.arena, curBuild.lift
	idx := uint32(len(a.items))
	a.items = append(a.items, func(g int) uint32 {
		var out uint32
		withBuild(a, lift, func() {
			out = header(g).asEl().id
		})
		return out
	})
	a.els[e.id].groups = &groupsSpec{counts: c32, fn: idx}
}

func (e El) setModelStrings(items []string) {
	m := e.arena.ensureModel(e.id, modelStrings)
	m.kind = modelStrings
	m.strings = append([]string(nil), items...)
}

func (e El) setModelTabs(items []TabItem) {
	m := e.arena.ensureModel(e.id, modelTabs)
	m.kind = modelTabs
	m.tabs = append([]TabItem(nil), items...)
}

func (e El) setModelSelector(items []SelectorItem) {
	m := e.arena.ensureModel(e.id, modelSelector)
	m.kind = modelSelector
	m.selector = append([]SelectorItem(nil), items...)
}

func (e El) setModelNavItems(items []NavItem) {
	m := e.arena.ensureModel(e.id, modelNav)
	m.kind = modelNav
	m.navItems = append([]NavItem(nil), items...)
}

func (e El) setModelNavTitlebar(v NavTitleBar) {
	m := e.arena.ensureModel(e.id, modelNav)
	m.kind = modelNav
	m.navBar = uint8(v)
}

func (e El) setModelNavTitle(title string) {
	m := e.arena.ensureModel(e.id, modelNav)
	m.kind = modelNav
	t := title
	m.navTitle = &t
}

func (e El) setModelTree(items []TreeNode) {
	m := e.arena.ensureModel(e.id, modelTree)
	m.kind = modelTree
	m.tree = cloneTreeNodes(items)
}

func cloneTreeNodes(nodes []TreeNode) []TreeNode {
	if len(nodes) == 0 {
		return nil
	}
	out := make([]TreeNode, len(nodes))
	for i, n := range nodes {
		out[i] = n
		out[i].Children = cloneTreeNodes(n.Children)
	}
	return out
}

type StrokeStyle struct {
	Width      float32
	MiterLimit float32
	DashOffset float32
	StartCap   LineCap
	EndCap     LineCap
	DashCap    LineCap
	Join       LineJoin
	Dashes     []float32
}

type Dl struct {
	raw uintptr
}

func NewDl() *Dl {
	return &Dl{raw: gxDlBegin()}
}

func (d *Dl) Abort() {
	if d.raw != 0 {
		gxDlSimple(gxOpDlAbort, d.raw)
		d.raw = 0
	}
}

func (d *Dl) FillRect(x, y, w, h float32, color uint32) *Dl {
	if d.raw != 0 {
		gxDlRectOp(gxOpDlFillRect, d.raw, x, y, w, h, 0, 0, 0, color, 0)
	}
	return d
}

func (d *Dl) StrokeRect(x, y, w, h float32, color uint32, width float32) *Dl {
	if d.raw != 0 {
		gxDlRectOp(gxOpDlStrokeRect, d.raw, x, y, w, h, width, 0, 0, color, 0)
	}
	return d
}

func (d *Dl) FillRRect(x, y, w, h, rx, ry float32, color uint32) *Dl {
	if d.raw != 0 {
		gxDlRectOp(gxOpDlFillRRect, d.raw, x, y, w, h, rx, ry, 0, color, 0)
	}
	return d
}

func (d *Dl) StrokeRRect(x, y, w, h, rx, ry float32, color uint32, width float32) *Dl {
	if d.raw != 0 {
		gxDlRectOp(gxOpDlStrokeRRect, d.raw, x, y, w, h, rx, ry, width, color, 0)
	}
	return d
}

func (d *Dl) FillRectGrad(x, y, w, h float32, g LinearGrad) *Dl {
	if d.raw != 0 {
		s0, s1 := g.S0, g.S1
		if s0 == 0 && s1 == 0 {
			s1 = 1
		}
		gxDlFillRectGrad(d.raw, x, y, w, h, g.X0, g.Y0, g.X1, g.Y1, s0, s1, g.C0, g.C1)
	}
	return d
}

func (d *Dl) FillEllipse(x, y, w, h float32, color uint32) *Dl {
	if d.raw != 0 {
		gxDlRectOp(gxOpDlFillEllipse, d.raw, x, y, w, h, 0, 0, 0, color, 0)
	}
	return d
}

func (d *Dl) StrokeEllipse(x, y, w, h float32, color uint32, width float32, cap LineCap) *Dl {
	if d.raw != 0 {
		gxDlRectOp(gxOpDlStrokeEllipse, d.raw, x, y, w, h, width, 0, 0, color, int64(cap))
	}
	return d
}

func (d *Dl) StrokeLine(x0, y0, x1, y1 float32, color uint32, width float32, cap LineCap) *Dl {
	if d.raw != 0 {
		gxDlRectOp(gxOpDlStrokeLine, d.raw, x0, y0, x1, y1, width, 0, 0, color, int64(cap))
	}
	return d
}

func (d *Dl) PathBegin() uint32 {
	if d.raw == 0 {
		return 0
	}
	return gxDlPathBegin(d.raw)
}

func (d *Dl) PathMove(x, y float32) *Dl {
	if d.raw != 0 {
		gxDlPathMove(d.raw, x, y)
	}
	return d
}

func (d *Dl) PathLine(x, y float32) *Dl {
	if d.raw != 0 {
		gxDlPathLine(d.raw, x, y)
	}
	return d
}

func (d *Dl) PathQuad(cx, cy, x, y float32) *Dl {
	if d.raw != 0 {
		gxDlPathQuad(d.raw, cx, cy, x, y)
	}
	return d
}

func (d *Dl) PathCubic(c1x, c1y, c2x, c2y, x, y float32) *Dl {
	if d.raw != 0 {
		gxDlPathCubic(d.raw, c1x, c1y, c2x, c2y, x, y)
	}
	return d
}

func (d *Dl) PathArc(rx, ry, rotDeg float32, largeArc, sweepCW bool, x, y float32) *Dl {
	if d.raw != 0 {
		gxDlPathArc(d.raw, rx, ry, rotDeg, largeArc, sweepCW, x, y)
	}
	return d
}

func (d *Dl) PathClose() *Dl {
	if d.raw != 0 {
		gxDlSimple(gxOpDlPathClose, d.raw)
	}
	return d
}

func (d *Dl) FillPath(pathIdx uint32, rule FillRule, color uint32) *Dl {
	if d.raw != 0 {
		gxDlFillPath(d.raw, pathIdx, rule, color)
	}
	return d
}

func (d *Dl) FillPathGrad(pathIdx uint32, rule FillRule, g LinearGrad) *Dl {
	if d.raw != 0 {
		s0, s1 := g.S0, g.S1
		if s0 == 0 && s1 == 0 {
			s1 = 1
		}
		gxDlFillPathGrad(d.raw, pathIdx, rule, g.X0, g.Y0, g.X1, g.Y1, s0, s1, g.C0, g.C1)
	}
	return d
}

func (d *Dl) StrokePath(pathIdx uint32, st StrokeStyle, color uint32) *Dl {
	if d.raw != 0 {
		w := st.Width
		if w == 0 {
			w = 1
		}
		m := st.MiterLimit
		if m == 0 {
			m = 10
		}
		gxDlStrokePath(d.raw, pathIdx, w, m, st.DashOffset, int(st.StartCap), int(st.EndCap), int(st.DashCap), int(st.Join), st.Dashes, color)
	}
	return d
}

func (d *Dl) StrokePathGrad(pathIdx uint32, st StrokeStyle, g LinearGrad) *Dl {
	if d.raw != 0 {
		w := st.Width
		if w == 0 {
			w = 1
		}
		m := st.MiterLimit
		if m == 0 {
			m = 10
		}
		s0, s1 := g.S0, g.S1
		if s0 == 0 && s1 == 0 {
			s1 = 1
		}
		gxDlStrokePathGrad(d.raw, pathIdx, w, m, st.DashOffset, int(st.StartCap), int(st.EndCap), int(st.DashCap), int(st.Join), st.Dashes, g.X0, g.Y0, g.X1, g.Y1, s0, s1, g.C0, g.C1)
	}
	return d
}

func (d *Dl) PushClip(x, y, w, h float32) *Dl {
	if d.raw != 0 {
		gxDlRectOp(gxOpDlPushClip, d.raw, x, y, w, h, 0, 0, 0, 0, 0)
	}
	return d
}

func (d *Dl) PopClip() *Dl {
	if d.raw != 0 {
		gxDlSimple(gxOpDlPopClip, d.raw)
	}
	return d
}

func (d *Dl) PushOpacity(opacity float32) *Dl {
	if d.raw != 0 {
		gxDlRectOp(gxOpDlPushOpacity, d.raw, opacity, 0, 0, 0, 0, 0, 0, 0, 0)
	}
	return d
}

func (d *Dl) PopOpacity() *Dl {
	if d.raw != 0 {
		gxDlSimple(gxOpDlPopOpacity, d.raw)
	}
	return d
}

func (d *Dl) Finish() []byte {
	if d.raw == 0 {
		return nil
	}
	b := d.raw
	d.raw = 0
	return gxDlFinish(b)
}

func fnvBytes(h uint64, s string) uint64 {
	for i := 0; i < len(s); i++ {
		h ^= uint64(s[i])
		h *= 1099511628211
	}
	return h
}

func fnvU64(h uint64, v uint64) uint64 {
	for i := 0; i < 8; i++ {
		h ^= (v >> (i * 8)) & 0xff
		h *= 1099511628211
	}
	return h
}

func hashScalarInt(v any) (uint64, bool) {
	switch x := v.(type) {
	case int:
		return uint64(x), true
	case int32:
		return uint64(x), true
	case int64:
		return uint64(x), true
	case uint:
		return uint64(x), true
	case uint32:
		return uint64(x), true
	case uint64:
		return x, true
	default:
		return 0, false
	}
}

func hashAny(v any) uint64 {
	const basis = uint64(14695981039346656037)
	if u, ok := hashScalarInt(v); ok {
		return fnvU64(basis, u)
	}
	if s, ok := v.(string); ok {
		return fnvBytes(basis, s)
	}
	if b, ok := v.(bool); ok {
		if b {
			return fnvU64(basis, 1)
		}
		return fnvU64(basis, 0)
	}
	return fnvBytes(basis, fmt.Sprintf("%T:%v", v, v))
}

func f32Bits(v float32) uint32 { return math.Float32bits(v) }

func encodeWords(words ...uint32) []byte {
	out := make([]byte, len(words)*4)
	for i, w := range words {
		out[i*4+0] = byte(w)
		out[i*4+1] = byte(w >> 8)
		out[i*4+2] = byte(w >> 16)
		out[i*4+3] = byte(w >> 24)
	}
	return out
}
