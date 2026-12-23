package xent

import (
	"fmt"
	"math"
	"reflect"
	"strings"
	"time"
)

// Element is a piece of UI. Elements are plain values: build them anywhere,
// keep them in variables, and return them from View.
//
// In every control a zero field means "not set" and leaves the control's own
// default in place. Setting an event handler makes the property it reports
// controlled: the model's value is applied after every update, even when it is
// zero, so an edit that Update rejects is reverted.
type Element interface {
	element(b *builder) uint32
}

// Elements is a list of siblings. It is an Element itself, and nested lists are
// flattened into their parent. Nil entries are skipped.
type Elements []Element

func (e Elements) element(b *builder) uint32 {
	return b.one(Column{Children: e})
}

// Memo reuses the subtree from the previous frame while Deps compares equal
// with ==, so Deps must cover everything Build reads. Without Deps, Build runs
// only once.
type Memo struct {
	Key, Deps any
	Build     func() Element
}

func (m Memo) element(b *builder) uint32 {
	if m.Deps != nil && !reflect.TypeOf(m.Deps).Comparable() {
		panic(fmt.Sprintf("xent: Memo.Deps of type %T is not comparable", m.Deps))
	}
	id := b.arena.push(0)
	b.arena.els[id].memo = &memoSpec{
		tag:   memoTag{key: hashAny(m.Key), deps: m.Deps},
		keyed: m.Key != nil,
		build: func() uint32 { return b.one(m.Build()) },
	}
	return id
}

type mapped struct {
	el   Element
	lift func(Msg) Msg
}

func (m mapped) element(b *builder) uint32 { return b.with(m.lift).one(m.el) }

// Map converts the messages of type M sent by el with f before they reach
// Update. It panics if el sends a message of another type.
func Map[M any](el Element, f func(M) Msg) Element {
	if el == nil {
		return nil
	}
	return mapped{el, liftOf("xent.Map", f)}
}

func liftOf[M any](who string, f func(M) Msg) func(Msg) Msg {
	return func(msg Msg) Msg {
		m, ok := msg.(M)
		if !ok {
			panic(fmt.Sprintf("%s: got message of type %T, want %v", who, msg, reflect.TypeFor[M]()))
		}
		return f(m)
	}
}

type builder struct {
	arena *arena
	lift  func(Msg) Msg
}

func (b *builder) with(lift func(Msg) Msg) *builder {
	outer := b.lift
	return &builder{b.arena, func(msg Msg) Msg {
		msg = lift(msg)
		if msg == nil || outer == nil {
			return msg
		}
		return outer(msg)
	}}
}

func (b *builder) one(el Element) uint32 {
	if el == nil {
		el = Column{}
	}
	return el.element(b)
}

func (b *builder) attach(parent uint32, el Element) {
	switch el := el.(type) {
	case nil:
	case Elements:
		for _, e := range el {
			b.attach(parent, e)
		}
	case mapped:
		b.with(el.lift).attach(parent, el.el)
	default:
		kid := el.element(b)
		if m := b.arena.els[kid].memo; m != nil && !m.keyed {
			m.tag.key = hashAny(len(b.arena.els[parent].kids))
		}
		b.arena.addKid(parent, kid)
	}
}

func (b *builder) open(ty uint32, key, focus any) uint32 {
	useCtrl(ty)
	id := b.arena.push(ty)
	if key != nil {
		b.arena.setKey(id, hashAny(key))
	}
	if focus != nil {
		b.arena.els[id].hasFocus = true
		b.arena.els[id].focus = hashAny(focus)
	}
	return id
}

var usedCtrls = map[uint32]bool{}

func useCtrl(ty uint32) {
	if !usedCtrls[ty] {
		usedCtrls[ty] = true
		gxUseCtrl(ty)
	}
}

func (b *builder) setBool(id, prop uint32, v bool)   { b.arena.setProp(id, prop, boolValue(v)) }
func (b *builder) setInt(id, prop uint32, v int)     { b.arena.setProp(id, prop, i32Value(clampI32(v))) }
func (b *builder) setF32(id, prop uint32, v float64) { b.arena.setProp(id, prop, f32Value(float32(v))) }
func (b *builder) setF64(id, prop uint32, v float64) { b.arena.setProp(id, prop, f64Value(v)) }
func (b *builder) setEnum(id, prop, v uint32)        { b.arena.setProp(id, prop, enumValue(v)) }
func (b *builder) setColor(id, prop uint32, v Color) {
	b.arena.setProp(id, prop, colorValue(uint32(v)))
}
func (b *builder) setStr(id, prop uint32, v string) { b.arena.setProp(id, prop, strValue(v)) }
func (b *builder) setBytes(id, prop uint32, v []byte) {
	b.arena.setProp(id, prop, bytesValue(v))
}

func (b *builder) setSelRanges(id, prop uint32, ranges []SelRange) {
	words := make([]uint32, 0, len(ranges)*2)
	for _, r := range ranges {
		words = append(words, uint32(clampI32(r.First)), uint32(clampI32(r.Last)))
	}
	b.setBytes(id, prop, encodeWords(words...))
}

func clampI32(v int) int32 { return int32(min(max(v, math.MinInt32), math.MaxInt32)) }

func (b *builder) bool(id, prop uint32, v bool) {
	if v {
		b.setBool(id, prop, true)
	}
}

func (b *builder) unset(id, prop uint32, v bool) {
	if v {
		b.setBool(id, prop, false)
	}
}

func (b *builder) int(id, prop uint32, v int) {
	if v != 0 {
		b.setInt(id, prop, v)
	}
}

func (b *builder) f32(id, prop uint32, v float64) {
	if v != 0 {
		b.setF32(id, prop, v)
	}
}

func (b *builder) f64(id, prop uint32, v float64) {
	if v != 0 {
		b.setF64(id, prop, v)
	}
}

func (b *builder) enum(id, prop, v uint32) {
	if v != 0 {
		b.setEnum(id, prop, v-1)
	}
}

func (b *builder) enumOr(id, prop, v, unset uint32) {
	if v != 0 {
		unset = v - 1
	}
	b.setEnum(id, prop, unset)
}

func (b *builder) color(id, prop uint32, v Color) {
	if v != 0 {
		b.setColor(id, prop, v)
	}
}

func (b *builder) str(id, prop uint32, v string) {
	if v != "" {
		b.setStr(id, prop, v)
	}
}

func (b *builder) image(id, prop uint32, src ImageSource) {
	if src != nil {
		b.arena.setProp(id, prop, resourceValue(src.resource()))
	}
}

func (b *builder) date(id, prop uint32, d Date) { b.int(id, prop, d.code()) }

func (b *builder) time(id, prop uint32, t *TimeOfDay) {
	if t != nil {
		b.setInt(id, prop, t.code())
	}
}

func (b *builder) weekday(id, prop uint32, d *time.Weekday) {
	if d != nil {
		b.setInt(id, prop, int(*d)+1)
	}
}

func (b *builder) millis(id, prop uint32, d time.Duration) {
	b.int(id, prop, int(d.Milliseconds()))
}

func (b *builder) files(id, prop uint32, paths []string) {
	b.str(id, prop, strings.Join(paths, "\n"))
}

func (b *builder) decorations(id, prop uint32, d TextDecorations) { b.int(id, prop, int(d)) }

func (b *builder) insets(id, left uint32, v Insets) {
	if v != (Insets{}) {
		b.setInsets(id, left, v)
	}
}

func (b *builder) setInsets(id, left uint32, v Insets) {
	for i, side := range [4]float64{v.Left, v.Top, v.Right, v.Bottom} {
		b.setF32(id, left+uint32(i), side)
	}
}

func (b *builder) f32s(id, prop uint32, xs []float64) {
	if xs != nil {
		b.setBytes(id, prop, encodeF32s(toF32s(xs)...))
	}
}

func toF32s(xs []float64) []float32 {
	out := make([]float32, len(xs))
	for i, x := range xs {
		out[i] = float32(x)
	}
	return out
}

func (b *builder) points(id, prop uint32, pts []Point) {
	if pts == nil {
		return
	}
	xs := make([]float32, 0, len(pts)*2)
	for _, p := range pts {
		xs = append(xs, float32(p.X), float32(p.Y))
	}
	b.setBytes(id, prop, encodeF32s(xs...))
}

func (b *builder) brush(id, solid, gradient uint32, br Brush) {
	switch br := br.(type) {
	case Color:
		b.color(id, solid, br)
	case LinearGradient:
		b.setBytes(id, gradient, br.bytes())
	}
}

func (b *builder) drawing(id uint32, d *Drawing) {
	if d != nil {
		b.setBytes(id, cXTK_PROP_CANVAS_DL, d.encode())
	}
}

func (b *builder) dates(id, prop uint32, dates []Date) {
	if dates == nil {
		return
	}
	words := make([]uint32, len(dates))
	for i, d := range dates {
		words[i] = uint32(d.code())
	}
	b.setBytes(id, prop, encodeWords(words...))
}

const densityColors = 10

func (b *builder) densities(id uint32, bars []CalendarDensity) {
	if bars == nil {
		return
	}
	var raw []byte
	for _, bar := range bars {
		colors := bar.Colors[:min(len(bar.Colors), densityColors)]
		raw = append(raw, encodeWords(uint32(bar.Date.code()), uint32(len(colors)))...)
		var slots [densityColors]Color
		copy(slots[:], colors)
		for _, c := range slots {
			raw = append(raw, encodeWords(uint32(c))...)
		}
	}
	b.setBytes(id, cXTK_PROP_DENSITY_BARS, raw)
}

type layout struct {
	Width, Height, Grow, Shrink float64
	AlignSelf                   Align
	Margin                      Insets
	ToolTip, Language           string
	TabStop, NoTabStop          bool
	TabIndex                    *int
	TabNavigation               TabNavigation
}

func (b *builder) layout(id uint32, l *layout) {
	b.f32(id, cXTK_PROP_WIDTH, l.Width)
	b.f32(id, cXTK_PROP_HEIGHT, l.Height)
	b.f32(id, cXTK_PROP_GROW, l.Grow)
	b.f32(id, cXTK_PROP_SHRINK, l.Shrink)
	b.enum(id, cXTK_PROP_ALIGN_SELF, uint32(l.AlignSelf))
	b.insets(id, cXTK_PROP_MARGIN_LEFT, l.Margin)
	b.str(id, cXTK_PROP_TOOLTIP, l.ToolTip)
	b.str(id, cXTK_PROP_LANG, l.Language)
	b.bool(id, cXTK_PROP_TAB_STOP, l.TabStop)
	b.unset(id, cXTK_PROP_TAB_STOP, l.NoTabStop)
	if l.TabIndex != nil {
		b.setInt(id, cXTK_PROP_TAB_INDEX, *l.TabIndex)
	}
	b.enum(id, cXTK_PROP_TAB_NAV, uint32(l.TabNavigation))
}

func (b *builder) extras(id uint32, v *Visual, m *Motion, c *Connected, fly *Flyout, menu Menu) {
	b.visual(id, v)
	b.motion(id, m)
	b.connected(id, c)
	if fly != nil {
		b.keyedKid(id, fly.element(b), "\x00flyout")
	}
	if len(menu) > 0 {
		b.keyedKid(id, b.menuFlyout("", menu), "\x00context-menu")
	}
}

func (b *builder) keyedKid(parent, kid uint32, key string) {
	if !b.arena.els[kid].hasKey {
		b.arena.setKey(kid, hashAny(key))
	}
	b.arena.addKid(parent, kid)
}

func (b *builder) tip(id uint32, target Element) uint32 {
	if target == nil {
		return id
	}
	owner := b.one(target)
	b.keyedKid(owner, id, "\x00tooltip")
	return owner
}

func (b *builder) visual(id uint32, v *Visual) {
	if v == nil {
		return
	}
	b.color(id, cXTK_PROP_STYLE_BG, v.Background)
	b.color(id, cXTK_PROP_STYLE_BORDER, v.BorderColor)
	b.f32(id, cXTK_PROP_STYLE_BORDER_W, v.BorderWidth)
	b.f32(id, cXTK_PROP_STYLE_RADIUS, v.CornerRadius)
	if v.Opacity != nil {
		b.setF32(id, cXTK_PROP_STYLE_OPACITY, *v.Opacity)
	}
	b.f32(id, cXTK_PROP_STYLE_TX, v.TranslateX)
	b.f32(id, cXTK_PROP_STYLE_TY, v.TranslateY)
	b.f32(id, cXTK_PROP_STYLE_SX, v.ScaleX)
	b.f32(id, cXTK_PROP_STYLE_SY, v.ScaleY)
	b.f32(id, cXTK_PROP_STYLE_ROTATION, v.Rotation)
}

func seconds(d time.Duration) uint32 { return math.Float32bits(float32(d.Seconds())) }

func (b *builder) motion(id uint32, m *Motion) {
	if m == nil {
		return
	}
	if m.Implicit != 0 {
		b.setBytes(id, cXTK_PROP_MOTION_IMPLICIT, encodeWords(
			uint32(m.Implicit), seconds(m.OpacityDuration), seconds(m.TransformDuration), seconds(m.BrushDuration),
		))
	}
	b.enum(id, cXTK_PROP_MOTION_ENTER_EXIT, uint32(m.Transition))
}

func (b *builder) connected(id uint32, c *Connected) {
	if c == nil {
		return
	}
	b.str(id, cXTK_PROP_CONNECTED_COORD, c.Coordinate)
	if c.Key == "" {
		return
	}
	shadow := uint32(1)
	if c.NoShadow {
		shadow = 0
	}
	b.setBytes(id, cXTK_PROP_CONNECTED_CONFIG, encodeWords(
		nativeEnum(c.Kind), shadow,
		math.Float32bits(float32(c.OffsetX)), math.Float32bits(float32(c.OffsetY)), seconds(c.Duration),
	))
	b.setStr(id, cXTK_PROP_CONNECTED_KEY, c.Key)
}

func (b *builder) wrap(parent, ty uint32, el Element) {
	id := b.open(ty, nil, nil)
	b.attach(id, el)
	b.arena.addKid(parent, id)
}

func (b *builder) slot(parent uint32, key string, slot uint32, el Element) {
	if el == nil {
		return
	}
	id := b.open(cXTK_CTRL_NAVSLOT, key, nil)
	b.setEnum(id, cXTK_PROP_NAV_SLOT, slot)
	b.attach(id, el)
	b.arena.addKid(parent, id)
}

func (b *builder) listHeader(parent uint32, el Element) {
	if el != nil {
		b.keyedKid(parent, b.one(el), "\x00header")
	}
}

func (b *builder) radios(parent uint32, header string, items []string, disabled bool) {
	if header != "" {
		id := b.open(cXTK_CTRL_TEXT, nil, nil)
		b.setStr(id, cXTK_PROP_TEXT, header)
		b.arena.addKid(parent, id)
	}
	for _, label := range items {
		id := b.open(cXTK_CTRL_RADIO, nil, nil)
		b.setStr(id, cXTK_PROP_TEXT, label)
		b.unset(id, cXTK_PROP_ENABLED, disabled)
		b.arena.addKid(parent, id)
	}
}

func (b *builder) rows(id uint32, count int, item func(int) Element, groups []int, header func(int) Element) {
	if b.arena.els[id].ty != cXTK_CTRL_TREE && (count != 0 || item != nil) {
		b.setInt(id, cXTK_PROP_ITEM_COUNT, max(0, count))
	}
	if item == nil {
		return
	}
	rows := &rowsSpec{count: max(0, count), item: func(i int) uint32 { return b.one(item(i)) }}
	if header != nil {
		words := make([]uint32, len(groups))
		rows.groups = make([]int32, len(groups))
		for i, n := range groups {
			rows.groups[i] = max(0, clampI32(n))
			words[i] = uint32(rows.groups[i])
		}
		rows.header = func(g int) uint32 { return b.one(header(g)) }
		b.setBytes(id, cXTK_PROP_GROUPS, encodeWords(words...))
	}
	b.arena.els[id].rows = rows
}

func (b *builder) strings(id uint32, items []string) {
	if len(items) > 0 {
		b.arena.els[id].model = &elModel{kind: modelStrings, strings: items}
	}
}

func (b *builder) names(id uint32, items []string) { b.strings(id, items) }

func (b *builder) tabs(id uint32, items []TabItem, add bool) {
	b.setBool(id, cXTK_PROP_ADD_VISIBLE, add)
	b.arena.els[id].model = &elModel{kind: modelTabs, tabs: items}
}

func (b *builder) selector(id uint32, items []SelectorItem) {
	b.arena.els[id].model = &elModel{kind: modelSelector, selector: items}
}

func (b *builder) segmented(id uint32, items []SegmentedItem) {
	b.arena.els[id].model = &elModel{kind: modelSegmented, segmented: items}
}

func (b *builder) nav(id uint32, items []NavItem, bar NavTitleBar, title string) {
	b.arena.els[id].model = &elModel{kind: modelNav, navItems: items, navBar: uint8(nativeEnum(bar)), navTitle: title}
}

func (b *builder) tree(id uint32, items []TreeNode) {
	b.arena.els[id].model = &elModel{kind: modelTree, tree: items}
}

// Menu is the content of a menu flyout: MenuItem and MenuSeparator values.
type Menu []MenuEntry

type MenuEntry interface {
	menuEntry(b *builder) uint32
}

type MenuItem struct {
	Key         any
	Text, Icon  string
	Accelerator string
	Disabled    bool
	Checked     bool
	Kind        MenuItemKind
	Group       string
	Items       Menu
	OnClick     Msg
	OnChange    func(bool) Msg
}

type MenuSeparator struct{}

type MenuBarItem struct {
	Text  string
	Items Menu
}

func (m MenuItem) menuEntry(b *builder) uint32 {
	id := b.open(cXTK_CTRL_MENUITEM, m.Key, nil)
	b.setStr(id, cXTK_PROP_TEXT, m.Text)
	b.str(id, cXTK_PROP_ICON, m.Icon)
	b.str(id, cXTK_PROP_ACCELERATOR_TEXT, m.Accelerator)
	b.unset(id, cXTK_PROP_ENABLED, m.Disabled)
	b.enum(id, cXTK_PROP_MENU_ITEM_KIND, uint32(m.Kind))
	b.str(id, cXTK_PROP_GROUP_NAME, m.Group)
	if m.Checked || m.OnChange != nil {
		b.setBool(id, cXTK_PROP_CHECKED, m.Checked)
	}
	b.onMsg(id, cXTK_EVENT_INVOKE, m.OnClick)
	b.onBool(id, cXTK_EVENT_CHANGE_BOOL, m.OnChange)
	b.menuEntries(id, m.Items)
	return id
}

func (MenuSeparator) menuEntry(b *builder) uint32 { return b.open(cXTK_CTRL_MENUITEM, nil, nil) }

func (b *builder) menuEntries(parent uint32, m Menu) {
	for _, e := range m {
		if e != nil {
			b.arena.addKid(parent, e.menuEntry(b))
		}
	}
}

func (b *builder) menuFlyout(title string, m Menu) uint32 {
	id := b.open(cXTK_CTRL_MENUFLY, nil, nil)
	b.str(id, cXTK_PROP_TEXT, title)
	b.menuEntries(id, m)
	return id
}

func (b *builder) menu(parent uint32, m Menu) {
	if len(m) > 0 {
		b.keyedKid(parent, b.menuFlyout("", m), "\x00menu")
	}
}

func (b *builder) menuBar(parent uint32, items []MenuBarItem) {
	for _, it := range items {
		b.arena.addKid(parent, b.menuFlyout(it.Text, it.Items))
	}
}
