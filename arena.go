package xent

import (
	"fmt"
	"slices"
)

type propVal struct {
	kind uint8
	i    int64
	d    float64
	s    string
	b    []byte
}

type propEntry struct {
	id uint32
	v  propVal
}

func boolValue(v bool) propVal {
	if v {
		return propVal{kind: cXTK_VALUE_BOOL, i: 1}
	}
	return propVal{kind: cXTK_VALUE_BOOL}
}

func i32Value(v int32) propVal       { return propVal{kind: cXTK_VALUE_I32, i: int64(v)} }
func f32Value(v float32) propVal     { return propVal{kind: cXTK_VALUE_F32, d: float64(v)} }
func f64Value(v float64) propVal     { return propVal{kind: cXTK_VALUE_F64, d: v} }
func enumValue(v uint32) propVal     { return propVal{kind: cXTK_VALUE_ENUM, i: int64(v)} }
func colorValue(v uint32) propVal    { return propVal{kind: cXTK_VALUE_COLOR, i: int64(v)} }
func resourceValue(v uint64) propVal { return propVal{kind: cXTK_VALUE_RESOURCE, i: int64(v)} }
func strValue(v string) propVal      { return propVal{kind: cXTK_VALUE_STRING, s: v} }
func bytesValue(v []byte) propVal    { return propVal{kind: cXTK_VALUE_BYTES, b: v} }

type elHook struct {
	event       uint32
	disposition uint32
	fn          func(*gxEvent) Msg
}

type modelKind uint8

const (
	modelNone modelKind = iota
	modelStrings
	modelTabs
	modelSelector
	modelNav
	modelTree
	modelSegmented
)

type elModel struct {
	kind      modelKind
	strings   []string
	tabs      []TabItem
	selector  []SelectorItem
	segmented []SegmentedItem
	navItems  []NavItem
	navBar    uint8
	navTitle  string
	tree      []TreeNode
}

func (m *elModel) clone() *elModel {
	if m == nil {
		return nil
	}
	out := *m
	out.strings = slices.Clone(m.strings)
	out.tabs = slices.Clone(m.tabs)
	out.selector = slices.Clone(m.selector)
	out.segmented = slices.Clone(m.segmented)
	out.navItems = slices.Clone(m.navItems)
	for i, it := range out.navItems {
		if it.Badge != nil {
			badge := *it.Badge
			out.navItems[i].Badge = &badge
		}
	}
	out.tree = cloneTree(m.tree)
	return &out
}

func cloneTree(nodes []TreeNode) []TreeNode {
	out := slices.Clone(nodes)
	for i := range out {
		out[i].Children = cloneTree(out[i].Children)
	}
	return out
}

func (m *elModel) equals(o *elModel) bool {
	if m == nil || o == nil {
		return m == o
	}
	return m.kind == o.kind && m.navBar == o.navBar && m.navTitle == o.navTitle &&
		slices.Equal(m.strings, o.strings) &&
		slices.Equal(m.tabs, o.tabs) &&
		slices.Equal(m.selector, o.selector) &&
		slices.Equal(m.segmented, o.segmented) &&
		slices.EqualFunc(m.navItems, o.navItems, navEqual) &&
		slices.EqualFunc(m.tree, o.tree, treeEqual)
}

func navEqual(a, b NavItem) bool {
	if a.Badge != nil && b.Badge != nil {
		if *a.Badge != *b.Badge {
			return false
		}
		a.Badge, b.Badge = nil, nil
	}
	return a == b
}

func treeEqual(a, b TreeNode) bool {
	return a.Text == b.Text && a.Icon == b.Icon && a.Expanded == b.Expanded && a.Disabled == b.Disabled &&
		a.Checked == b.Checked && a.HasUnrealizedChildren == b.HasUnrealizedChildren &&
		slices.EqualFunc(a.Children, b.Children, treeEqual)
}

type memoTag struct {
	key  uint64
	deps any
}

type memoSpec struct {
	tag   memoTag
	keyed bool
	build func() uint32
}

type rowsSpec struct {
	count  int
	item   func(int) uint32
	groups []int32
	header func(int) uint32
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
	rows     *rowsSpec
	memo     *memoSpec
	model    *elModel
}

type arena struct {
	els []elData
}

func newArena() *arena { return &arena{els: make([]elData, 0, 256)} }

func (a *arena) reset() {
	clear(a.els)
	a.els = a.els[:0]
}

func (a *arena) push(ty uint32) uint32 {
	a.els = append(a.els, elData{ty: ty})
	return uint32(len(a.els) - 1)
}

func (a *arena) setKey(id uint32, key uint64) {
	a.els[id].hasKey = true
	a.els[id].key = key
}

func (a *arena) setProp(id, propID uint32, v propVal) {
	d := &a.els[id]
	for i := range d.props {
		if d.props[i].id == propID {
			d.props[i].v = v
			return
		}
	}
	d.props = append(d.props, propEntry{propID, v})
}

func (a *arena) setHook(id uint32, h elHook) { a.els[id].hooks = append(a.els[id].hooks, h) }

func (a *arena) addKid(id, kid uint32) { a.els[id].kids = append(a.els[id].kids, kid) }

const (
	fnvBasis = uint64(14695981039346656037)
	fnvPrime = 1099511628211
)

func fnvBytes(h uint64, s string) uint64 {
	for i := 0; i < len(s); i++ {
		h = (h ^ uint64(s[i])) * fnvPrime
	}
	return h
}

func hashAny(v any) uint64 {
	switch v := v.(type) {
	case string:
		return fnvBytes(fnvBasis, v)
	case int:
		h := fnvBasis
		for i := range 8 {
			h = (h ^ (uint64(v) >> (i * 8) & 0xff)) * fnvPrime
		}
		return h
	default:
		return fnvBytes(fnvBasis, fmt.Sprintf("%T:%v", v, v))
	}
}
