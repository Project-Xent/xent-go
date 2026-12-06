package xent

/* #include "shim.h" */
import "C"
import (
	"fmt"
	"math"
	"slices"
)

type Child interface {
	asEl() El
}

type erasedFn func(*C.GxEvent) (any, uint32, bool)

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

func (e El) on(event uint32, f func(*C.GxEvent) Msg) {
	lift := curBuild.lift
	e.arena.setHook(e.id, event, func(ev *C.GxEvent) (any, uint32, bool) {
		return dispatchMsg(f(ev), lift, C.XTK_EVENT_HANDLED)
	})
}

func (e El) onValue(event uint32, msg Msg) {
	e.on(event, func(*C.GxEvent) Msg { return msg })
}

func (e El) onBool(event uint32, f func(bool) Msg) {
	e.on(event, func(ev *C.GxEvent) Msg { return f(bool(ev.b)) })
}

func (e El) onI32(event uint32, f func(int) Msg) {
	e.on(event, func(ev *C.GxEvent) Msg { return f(int(ev.i1)) })
}

func (e El) onF32(event uint32, f func(float32) Msg) {
	e.on(event, func(ev *C.GxEvent) Msg { return f(float32(ev.f1)) })
}

func (e El) onF64(event uint32, f func(float64) Msg) {
	e.on(event, func(ev *C.GxEvent) Msg { return f(float64(ev.d1)) })
}

func (e El) onStr(event uint32, f func(string) Msg) {
	e.on(event, func(ev *C.GxEvent) Msg { return f(C.GoStringN(ev.str, C.int(ev.str_len))) })
}

func (e El) onQuery(event uint32, f func(string, int) Msg) {
	e.on(event, func(ev *C.GxEvent) Msg { return f(C.GoStringN(ev.str, C.int(ev.str_len)), int(ev.i1)) })
}

func (e El) onRating(event uint32, f func(float64, int) Msg) {
	e.on(event, func(ev *C.GxEvent) Msg { return f(float64(ev.d1), int(ev.i1)) })
}

func (e El) onIndexBool(event uint32, f func(int, bool) Msg) {
	e.on(event, func(ev *C.GxEvent) Msg { return f(int(ev.i1), bool(ev.b)) })
}

func (e El) onRange(event uint32, f func(float32, float32) Msg) {
	e.on(event, func(ev *C.GxEvent) Msg { return f(float32(ev.f1), float32(ev.f2)) })
}

func (e El) onScroll(event uint32, f func(ScrollPos) Msg) {
	e.on(event, func(ev *C.GxEvent) Msg {
		return f(ScrollPos{X: float32(ev.f1), Y: float32(ev.f2), MaxX: float32(ev.f3), MaxY: float32(ev.f4)})
	})
}

func (e El) onMove(event uint32, f func(int, int) Msg) {
	e.on(event, func(ev *C.GxEvent) Msg { return f(int(ev.i1), int(ev.i2)) })
}

func (e El) onKey(event uint32, f func(KeyEvent) Msg) {
	lift := curBuild.lift
	disp := uint32(C.XTK_EVENT_HANDLED | C.XTK_EVENT_PREVENT_DEFAULT | C.XTK_EVENT_STOP_PROPAGATION)
	e.arena.setHook(e.id, event, func(ev *C.GxEvent) (any, uint32, bool) {
		return dispatchMsg(f(keyEventFromRaw(uint32(ev.u1), uint32(ev.u2))), lift, disp)
	})
}

func (e El) items(count int, fn func(int) Child) {
	if count < 0 {
		count = 0
	}
	e.setI32(C.XTK_PROP_ITEM_COUNT, int32(count))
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
	e.setBytes(C.XTK_PROP_GROUPS, raw)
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
