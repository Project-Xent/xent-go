//go:build hot

package xent

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"reflect"
	"strings"
	"unsafe"
)

type hotKind uint8

const (
	hkInvalid hotKind = iota
	hkBool
	hkInt
	hkUint
	hkFloat
	hkString
	hkStruct
	hkArray
	hkSlice
	hkMap
	hkPtr
)

type hotField struct {
	Name string
	Val  hotVal
}

type hotKV struct {
	K hotVal
	V hotVal
}

type hotVal struct {
	Kind    hotKind
	B       bool
	I       int64
	U       uint64
	F       float64
	S       string
	Fields  []hotField
	Items   []hotVal
	Entries []hotKV
}

type wireProp struct {
	ID   uint32
	Kind uint8
	I    int64
	D    float64
	S    string
	B    []byte
}

type wireModel struct {
	Kind     modelKind
	Strings  []string
	Tabs     []TabItem
	Selector []SelectorItem
	NavItems []NavItem
	NavBar   uint8
	HasTitle bool
	NavTitle string
	Tree     []TreeNode
}

type wireNode struct {
	Ctrl     uint64
	Ty       uint32
	HasKey   bool
	Key      uint64
	Props    []wireProp
	HasWin   bool
	WinFirst int32
	WinLast  int32
	WinLanes int32
	HasMemo  bool
	MemoKey  uint64
	MemoRev  uint64
	Model    *wireModel
	HasFocus bool
	Focus    uint64
	Kids     []*wireNode
}

func exposeValue(v reflect.Value) reflect.Value {
	if v.CanInterface() {
		return v
	}
	if v.CanAddr() {
		return reflect.NewAt(v.Type(), unsafe.Pointer(v.UnsafeAddr())).Elem()
	}
	return v
}

func encodeStruct(v reflect.Value) hotVal {
	t := v.Type()
	fields := make([]hotField, 0, t.NumField())
	for i := 0; i < t.NumField(); i++ {
		sf := t.Field(i)
		if sf.Type.Kind() == reflect.Func || sf.Type.Kind() == reflect.Chan {
			continue
		}
		fields = append(fields, hotField{Name: sf.Name, Val: encodeModelValue(v.Field(i))})
	}
	return hotVal{Kind: hkStruct, Fields: fields}
}

func encodeSeq(v reflect.Value, kind hotKind) hotVal {
	if kind == hkSlice && v.IsNil() {
		return hotVal{Kind: hkSlice}
	}
	items := make([]hotVal, v.Len())
	for i := 0; i < v.Len(); i++ {
		items[i] = encodeModelValue(v.Index(i))
	}
	return hotVal{Kind: kind, Items: items}
}

func encodeMap(v reflect.Value) hotVal {
	if v.IsNil() {
		return hotVal{Kind: hkMap}
	}
	entries := make([]hotKV, 0, v.Len())
	iter := v.MapRange()
	for iter.Next() {
		entries = append(entries, hotKV{K: encodeModelValue(iter.Key()), V: encodeModelValue(iter.Value())})
	}
	return hotVal{Kind: hkMap, Entries: entries}
}

func encodePtr(v reflect.Value) hotVal {
	if v.IsNil() {
		return hotVal{Kind: hkPtr}
	}
	return hotVal{Kind: hkPtr, Items: []hotVal{encodeModelValue(v.Elem())}}
}

func encodeComposite(v reflect.Value) hotVal {
	switch v.Kind() {
	case reflect.Pointer:
		return encodePtr(v)
	case reflect.Struct:
		return encodeStruct(v)
	case reflect.Array:
		return encodeSeq(v, hkArray)
	case reflect.Slice:
		return encodeSeq(v, hkSlice)
	case reflect.Map:
		return encodeMap(v)
	default:
		return hotVal{Kind: hkInvalid}
	}
}

func encodeModelValue(v reflect.Value) hotVal {
	if !v.IsValid() {
		return hotVal{Kind: hkInvalid}
	}
	v = exposeValue(v)
	switch v.Kind() {
	case reflect.Bool:
		return hotVal{Kind: hkBool, B: v.Bool()}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return hotVal{Kind: hkInt, I: v.Int()}
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return hotVal{Kind: hkUint, U: v.Uint()}
	case reflect.Float32, reflect.Float64:
		return hotVal{Kind: hkFloat, F: v.Float()}
	case reflect.String:
		return hotVal{Kind: hkString, S: v.String()}
	default:
		return encodeComposite(v)
	}
}

func recordReset(reset *[]string, label string) bool {
	*reset = append(*reset, label)
	return false
}

func decodeNumScalar(dst reflect.Value, src hotVal, path string, reset *[]string) bool {
	if dst.Kind() == reflect.Float32 || dst.Kind() == reflect.Float64 {
		if src.Kind != hkFloat || dst.OverflowFloat(src.F) {
			return recordReset(reset, pathOrModel(path))
		}
		dst.SetFloat(src.F)
		return true
	}
	if dst.Kind() <= reflect.Int64 {
		if src.Kind != hkInt || dst.OverflowInt(src.I) {
			return recordReset(reset, pathOrModel(path))
		}
		dst.SetInt(src.I)
		return true
	}
	if src.Kind != hkUint || dst.OverflowUint(src.U) {
		return recordReset(reset, pathOrModel(path))
	}
	dst.SetUint(src.U)
	return true
}

func decodeScalar(dst reflect.Value, src hotVal, path string, reset *[]string) bool {
	if dst.Kind() == reflect.Bool {
		if src.Kind != hkBool {
			return recordReset(reset, pathOrModel(path))
		}
		dst.SetBool(src.B)
		return true
	}
	if dst.Kind() == reflect.String {
		if src.Kind != hkString {
			return recordReset(reset, pathOrModel(path))
		}
		dst.SetString(src.S)
		return true
	}
	return decodeNumScalar(dst, src, path, reset)
}

func decodePtr(dst reflect.Value, src hotVal, path string, reset *[]string) bool {
	if src.Kind != hkPtr {
		return recordReset(reset, pathOrModel(path))
	}
	if len(src.Items) == 0 {
		dst.Set(reflect.Zero(dst.Type()))
		return true
	}
	if dst.IsNil() {
		dst.Set(reflect.New(dst.Type().Elem()))
	}
	return decodeModelValue(dst.Elem(), src.Items[0], path, reset)
}

func fieldPath(path, name string) string {
	if path == "" {
		return name
	}
	return path + "." + name
}

func decodeStruct(dst reflect.Value, src hotVal, path string, reset *[]string) bool {
	if src.Kind != hkStruct {
		return recordReset(reset, pathOrModel(path))
	}
	oldMap := make(map[string]hotVal, len(src.Fields))
	for _, f := range src.Fields {
		oldMap[f.Name] = f.Val
	}
	t := dst.Type()
	for i := 0; i < t.NumField(); i++ {
		sf := t.Field(i)
		if sf.Type.Kind() == reflect.Func || sf.Type.Kind() == reflect.Chan {
			continue
		}
		fp := fieldPath(path, sf.Name)
		ov, ok := oldMap[sf.Name]
		if !ok {
			*reset = append(*reset, fp+" (new)")
			continue
		}
		decodeModelValue(dst.Field(i), ov, fp, reset)
	}
	return true
}

func decodeArray(dst reflect.Value, src hotVal, path string, reset *[]string) bool {
	if src.Kind != hkArray || len(src.Items) != dst.Len() {
		return recordReset(reset, pathOrModel(path))
	}
	for i := 0; i < dst.Len(); i++ {
		decodeModelValue(dst.Index(i), src.Items[i], fmt.Sprintf("%s[%d]", path, i), reset)
	}
	return true
}

func decodeSlice(dst reflect.Value, src hotVal, path string, reset *[]string) bool {
	if src.Kind != hkSlice {
		return recordReset(reset, pathOrModel(path))
	}
	if src.Items == nil {
		dst.Set(reflect.Zero(dst.Type()))
		return true
	}
	sl := reflect.MakeSlice(dst.Type(), len(src.Items), len(src.Items))
	for i, item := range src.Items {
		decodeModelValue(sl.Index(i), item, fmt.Sprintf("%s[%d]", path, i), reset)
	}
	dst.Set(sl)
	return true
}

func decodeMap(dst reflect.Value, src hotVal, path string, reset *[]string) bool {
	if src.Kind != hkMap {
		return recordReset(reset, pathOrModel(path))
	}
	if src.Entries == nil {
		dst.Set(reflect.Zero(dst.Type()))
		return true
	}
	m := reflect.MakeMapWithSize(dst.Type(), len(src.Entries))
	for _, kv := range src.Entries {
		k := reflect.New(dst.Type().Key()).Elem()
		v := reflect.New(dst.Type().Elem()).Elem()
		if decodeModelValue(k, kv.K, path, reset) && decodeModelValue(v, kv.V, path, reset) {
			m.SetMapIndex(k, v)
		}
	}
	dst.Set(m)
	return true
}

func decodeComposite(dst reflect.Value, src hotVal, path string, reset *[]string) bool {
	switch dst.Kind() {
	case reflect.Pointer:
		return decodePtr(dst, src, path, reset)
	case reflect.Struct:
		return decodeStruct(dst, src, path, reset)
	case reflect.Array:
		return decodeArray(dst, src, path, reset)
	case reflect.Slice:
		return decodeSlice(dst, src, path, reset)
	case reflect.Map:
		return decodeMap(dst, src, path, reset)
	default:
		return false
	}
}

func decodeModelValue(dst reflect.Value, src hotVal, path string, reset *[]string) bool {
	if !dst.IsValid() || src.Kind == hkInvalid {
		return false
	}
	dst = exposeValue(dst)
	if !dst.CanSet() {
		return false
	}
	if dst.Kind() <= reflect.Float64 || dst.Kind() == reflect.String {
		return decodeScalar(dst, src, path, reset)
	}
	return decodeComposite(dst, src, path, reset)
}

func pathOrModel(p string) string {
	if p == "" {
		return "Model"
	}
	return p
}

func encodeModelBytes(model any) ([]byte, error) {
	v := reflect.ValueOf(model)
	for v.Kind() == reflect.Pointer {
		if v.IsNil() {
			break
		}
		v = v.Elem()
	}
	hv := encodeModelValue(v)
	var buf bytes.Buffer
	if err := gob.NewEncoder(&buf).Encode(hv); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func decodeModelBytes(model any, raw []byte) ([]string, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	var hv hotVal
	if err := gob.NewDecoder(bytes.NewReader(raw)).Decode(&hv); err != nil {
		return nil, err
	}
	v := reflect.ValueOf(model)
	for v.Kind() == reflect.Pointer {
		v = v.Elem()
	}
	var reset []string
	decodeModelValue(v, hv, "", &reset)
	return reset, nil
}

func formatResetReport(reset []string) string {
	if len(reset) == 0 {
		return ""
	}
	return "[hot] Model fields reset to initial values: " + strings.Join(reset, ", ") + "\n"
}

func serializeTree(n *rtNode) *wireNode {
	if n == nil {
		return nil
	}
	wn := &wireNode{
		Ctrl:     uint64(n.ctrl),
		Ty:       n.ty,
		HasKey:   n.hasKey,
		Key:      n.key,
		HasFocus: n.hasFocus,
		Focus:    n.focus,
	}
	if len(n.props) > 0 {
		wn.Props = make([]wireProp, len(n.props))
		for i, p := range n.props {
			wn.Props[i] = wireProp{ID: p.id, Kind: p.v.kind, I: p.v.i, D: p.v.d, S: p.v.s, B: p.v.b}
		}
	}
	if n.state != nil && n.state.window != nil {
		wn.HasWin = true
		wn.WinFirst = n.state.window.first
		wn.WinLast = n.state.window.last
		wn.WinLanes = n.state.window.lanes
	}
	if n.memo != nil {
		wn.HasMemo = true
		wn.MemoKey = n.memo.key
		wn.MemoRev = n.memo.rev
	}
	if n.model != nil {
		wm := &wireModel{
			Kind:     n.model.kind,
			Strings:  n.model.strings,
			Tabs:     n.model.tabs,
			Selector: n.model.selector,
			NavItems: n.model.navItems,
			NavBar:   n.model.navBar,
			Tree:     n.model.tree,
		}
		if n.model.navTitle != nil {
			wm.HasTitle = true
			wm.NavTitle = *n.model.navTitle
		}
		wn.Model = wm
	}
	if len(n.kids) > 0 {
		wn.Kids = make([]*wireNode, len(n.kids))
		for i, k := range n.kids {
			wn.Kids[i] = serializeTree(k)
		}
	}
	return wn
}

func deserializeProps(in []wireProp) []propEntry {
	if len(in) == 0 {
		return nil
	}
	out := make([]propEntry, len(in))
	for i, p := range in {
		out[i] = propEntry{id: p.ID, v: propVal{kind: p.Kind, i: p.I, d: p.D, s: p.S, b: p.B}}
	}
	return out
}

func deserializeModel(wm *wireModel) *elModel {
	if wm == nil {
		return nil
	}
	m := &elModel{
		kind:     wm.Kind,
		strings:  wm.Strings,
		tabs:     wm.Tabs,
		selector: wm.Selector,
		navItems: wm.NavItems,
		navBar:   wm.NavBar,
		tree:     wm.Tree,
	}
	if wm.HasTitle {
		t := wm.NavTitle
		m.navTitle = &t
	}
	return m
}

func deserializeTree(wn *wireNode, rt *runtimeCore, owner *nodeState) *rtNode {
	if wn == nil {
		return nil
	}
	st := &nodeState{rtHandle: uintptr(rt.rtHandle), stale: true, owner: owner}
	st.handle = newNodeStateHandle(st)
	if wn.HasWin {
		st.window = &windowState{first: wn.WinFirst, last: wn.WinLast, lanes: wn.WinLanes}
	}
	n := &rtNode{
		ctrl:     toXtkCtrl(wn.Ctrl),
		ty:       wn.Ty,
		hasKey:   wn.HasKey,
		key:      wn.Key,
		props:    deserializeProps(wn.Props),
		state:    st,
		model:    deserializeModel(wn.Model),
		hasFocus: wn.HasFocus,
		focus:    wn.Focus,
	}
	childOwner := owner
	if wn.HasMemo {
		n.memo = &memoTag{key: wn.MemoKey, rev: wn.MemoRev}
		childOwner = st
	}
	n.kids = deserializeKids(wn.Kids, rt, childOwner)
	return n
}

func deserializeKids(wk []*wireNode, rt *runtimeCore, owner *nodeState) []*rtNode {
	if len(wk) == 0 {
		return nil
	}
	out := make([]*rtNode, len(wk))
	for i, k := range wk {
		out[i] = deserializeTree(k, rt, owner)
	}
	return out
}

func encodeTreeBytes(n *rtNode) ([]byte, error) {
	if n == nil {
		return nil, nil
	}
	var buf bytes.Buffer
	if err := gob.NewEncoder(&buf).Encode(serializeTree(n)); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func decodeTreeBytes(raw []byte, rt *runtimeCore) (*rtNode, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	var wn wireNode
	if err := gob.NewDecoder(bytes.NewReader(raw)).Decode(&wn); err != nil {
		return nil, err
	}
	return deserializeTree(&wn, rt, nil), nil
}
