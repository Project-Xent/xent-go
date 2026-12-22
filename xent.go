package xent

import (
	"sync"
	"sync/atomic"
)

type Msg = any

type App interface {
	Update(msg Msg)
	View() Child
}

type Key = KeyCode

const (
	KeyModNone   uint32 = cXTK_KEY_MOD_NONE
	KeyModShift  uint32 = cXTK_KEY_MOD_SHIFT
	KeyModCtrl   uint32 = cXTK_KEY_MOD_CTRL
	KeyModAlt    uint32 = cXTK_KEY_MOD_ALT
	KeyModMeta   uint32 = cXTK_KEY_MOD_META
	KeyModRepeat uint32 = cXTK_KEY_MOD_REPEAT
)

type KeyEvent struct {
	Code KeyCode
	Mods uint32
}

func keyEventFromRaw(code uint32, mods uint32) KeyEvent {
	if code <= uint32(KeyCodeGrave) {
		return KeyEvent{Code: KeyCode(code), Mods: mods}
	}
	return KeyEvent{Code: KeyCodeNone, Mods: mods}
}

func (k KeyEvent) Ctrl() bool   { return (k.Mods & KeyModCtrl) != 0 }
func (k KeyEvent) Shift() bool  { return (k.Mods & KeyModShift) != 0 }
func (k KeyEvent) Alt() bool    { return (k.Mods & KeyModAlt) != 0 }
func (k KeyEvent) Meta() bool   { return (k.Mods & KeyModMeta) != 0 }
func (k KeyEvent) Repeat() bool { return (k.Mods & KeyModRepeat) != 0 }

type ScrollPos struct {
	X    float32
	Y    float32
	MaxX float32
	MaxY float32
}

func (s ScrollPos) AtEnd() bool { return s.Y >= s.MaxY-1.0 }

type Theme int

const (
	ThemeSystem Theme = 0
	ThemeLight  Theme = 1
	ThemeDark   Theme = 2
)

type Backdrop int

const (
	BackdropDefault Backdrop = 0
	BackdropNone    Backdrop = 1
	BackdropMica    Backdrop = 2
	BackdropMicaAlt Backdrop = 3
	BackdropAcrylic Backdrop = 4
)

func toCBackdrop(b Backdrop) int64 {
	switch b {
	case BackdropNone:
		return cFLUX_BACKDROP_NONE
	case BackdropMicaAlt:
		return cFLUX_BACKDROP_MICA_ALT
	case BackdropAcrylic:
		return cFLUX_BACKDROP_ACRYLIC
	default:
		return cFLUX_BACKDROP_MICA
	}
}

type Window struct {
	Title    string
	Width    int
	Height   int
	Theme    Theme
	Backdrop Backdrop
}

func normalizeWindow(w Window) Window {
	if w.Title == "" {
		w.Title = "xent-go"
	}
	if w.Width <= 0 {
		w.Width = 960
	}
	if w.Height <= 0 {
		w.Height = 640
	}
	return w
}

type TabItem struct {
	Icon  string
	Label string
}

type SelectorItem struct {
	Icon     string
	Text     string
	Disabled bool
}

type NavItem struct {
	Kind  NavKind
	Icon  string
	Label string
}

type TreeNode struct {
	Text     string
	Icon     string
	Expanded bool
	Disabled bool
	Checked  bool
	Children []TreeNode
}

type SelRange struct {
	First int32
	Last  int32
}

func (r SelRange) Has(index int32) bool {
	return index >= r.First && index <= r.Last
}

func SelRangesHas(ranges []SelRange, index int32) bool {
	lo, hi := 0, len(ranges)
	for lo < hi {
		mid := lo + (hi-lo)/2
		if index < ranges[mid].First {
			hi = mid
		} else if index > ranges[mid].Last {
			lo = mid + 1
		} else {
			return true
		}
	}
	return false
}

func SelRangesCount(ranges []SelRange) int {
	total := 0
	for _, r := range ranges {
		if r.Last >= r.First {
			total += int(r.Last-r.First) + 1
		}
	}
	return total
}

type LinearGrad struct {
	X0, Y0, X1, Y1 float32
	S0, S1         float32
	C0, C1         uint32
}

type Point struct {
	X, Y float32
}

type propVal struct {
	kind uint8
	i    int64
	d    float64
	s    string
	b    []byte
}

func boolValue(v bool) propVal {
	iv := int64(0)
	if v {
		iv = 1
	}
	return propVal{kind: cXTK_VALUE_BOOL, i: iv}
}

func i32Value(v int32) propVal       { return propVal{kind: cXTK_VALUE_I32, i: int64(v)} }
func f32Value(v float32) propVal     { return propVal{kind: cXTK_VALUE_F32, d: float64(v)} }
func f64Value(v float64) propVal     { return propVal{kind: cXTK_VALUE_F64, d: v} }
func enumValue(v uint32) propVal     { return propVal{kind: cXTK_VALUE_ENUM, i: int64(v)} }
func colorValue(v uint32) propVal    { return propVal{kind: cXTK_VALUE_COLOR, i: int64(v)} }
func resourceValue(v uint64) propVal { return propVal{kind: cXTK_VALUE_RESOURCE, i: int64(v)} }
func strValue(v string) propVal      { return propVal{kind: cXTK_VALUE_STRING, s: v} }
func bytesValue(v []byte) propVal {
	return propVal{kind: cXTK_VALUE_BYTES, b: append([]byte(nil), v...)}
}

type A11y struct {
	fields []propEntry
}

type propEntry struct {
	id uint32
	v  propVal
}

func NewA11y() A11y { return A11y{} }

func (a A11y) with(id uint32, v propVal) A11y {
	out := make([]propEntry, 0, len(a.fields)+1)
	for _, f := range a.fields {
		if f.id != id {
			out = append(out, f)
		}
	}
	out = append(out, propEntry{id: id, v: v})
	return A11y{fields: out}
}

type Style struct {
	Bg      *uint32
	Border  *uint32
	Radius  *float32
	BorderW *float32
	Opacity *float32
	Tx      *float32
	Ty      *float32
	Sx      *float32
	Sy      *float32
	Rot     *float32
}

func OptU32(v uint32) *uint32   { return &v }
func OptF32(v float32) *float32 { return &v }

func Styled(child Child, s Style) El {
	el := child.asEl()
	if s.Bg != nil {
		el.setColor(cXTK_PROP_STYLE_BG, *s.Bg)
	}
	if s.Border != nil {
		el.setColor(cXTK_PROP_STYLE_BORDER, *s.Border)
	}
	floats := []struct {
		id uint32
		v  *float32
	}{
		{cXTK_PROP_STYLE_RADIUS, s.Radius},
		{cXTK_PROP_STYLE_BORDER_W, s.BorderW},
		{cXTK_PROP_STYLE_OPACITY, s.Opacity},
		{cXTK_PROP_STYLE_TX, s.Tx},
		{cXTK_PROP_STYLE_TY, s.Ty},
		{cXTK_PROP_STYLE_SX, s.Sx},
		{cXTK_PROP_STYLE_SY, s.Sy},
		{cXTK_PROP_STYLE_ROTATION, s.Rot},
	}
	for _, item := range floats {
		if item.v != nil {
			el.setF32(item.id, *item.v)
		}
	}
	return el
}

type MotionOpts struct {
	ImplicitMask uint32
	OpacityDur   float32
	TransformDur float32
	BrushDur     float32
	EnterExit    *ThemeTransitionKind
}

func OptTransition(v ThemeTransitionKind) *ThemeTransitionKind { return &v }

func Motion(child Child, m MotionOpts) El {
	el := child.asEl()
	raw := encodeWords(
		m.ImplicitMask,
		f32Bits(m.OpacityDur),
		f32Bits(m.TransformDur),
		f32Bits(m.BrushDur),
	)
	el.setBytes(cXTK_PROP_MOTION_IMPLICIT, raw)
	if m.EnterExit != nil {
		el.setEnum(cXTK_PROP_MOTION_ENTER_EXIT, uint32(*m.EnterExit))
	}
	return el
}

func Connected(child Child, key string, kind ConnectedKind) El {
	el := child.asEl()
	raw := encodeWords(uint32(kind), 1, 0, 0, 0)
	el.setBytes(cXTK_PROP_CONNECTED_CONFIG, raw)
	el.setStr(cXTK_PROP_CONNECTED_KEY, key)
	return el
}

func ConnectedCoord(child Child, key string) El {
	el := child.asEl()
	el.setStr(cXTK_PROP_CONNECTED_COORD, key)
	return el
}

func Map(lift func(Msg) Msg, build func() Child) Child {
	prev := curBuild.lift
	curBuild.lift = func(m Msg) Msg {
		next := lift(m)
		if next == nil {
			return nil
		}
		if prev != nil {
			return prev(next)
		}
		return next
	}
	defer func() { curBuild.lift = prev }()
	return build()
}

func Each[T any](xs []T, f func(T) Child) []Child {
	out := make([]Child, 0, len(xs))
	for _, x := range xs {
		if c := f(x); c != nil {
			out = append(out, c)
		}
	}
	return out
}

func If(cond bool, c Child) Child {
	if !cond {
		return nil
	}
	return c
}

var (
	liveAppMu   sync.Mutex
	liveAppPtr  uintptr
	regionMu    sync.Mutex
	regionRevs  = map[uint64]uint64{}
	regionDirty atomic.Bool
)

func setLiveApp(app uintptr) {
	liveAppMu.Lock()
	liveAppPtr = app
	liveAppMu.Unlock()
}

func getLiveApp() uintptr {
	liveAppMu.Lock()
	app := liveAppPtr
	liveAppMu.Unlock()
	return app
}

func Invalidate(key any) bool {
	k := hashAny(key)
	regionMu.Lock()
	regionRevs[k]++
	regionMu.Unlock()
	regionDirty.Store(true)
	app := getLiveApp()
	if app == 0 {
		return false
	}
	return gxWake(app)
}

func regionRev(key uint64) uint64 {
	regionMu.Lock()
	v := regionRevs[key]
	regionMu.Unlock()
	return v
}

type PixelFormat int32

const (
	PixelBGRA8       PixelFormat = 0
	PixelRGBA8       PixelFormat = 1
	PixelBGRA8Premul PixelFormat = 2
	PixelRGBA8Premul PixelFormat = 3
)

func validPixels(pixels []byte, width, height, stride uint32) bool {
	if width == 0 || height == 0 {
		return false
	}
	row := uint64(width) * 4
	s := row
	if stride != 0 {
		s = uint64(stride)
	}
	if s < row {
		return false
	}
	need := uint64(height-1)*s + row
	return uint64(len(pixels)) >= need
}

func ImageSource(path string) uint64 {
	return gxImageRespath(path)
}

func ImagePixels(pixels []byte, width, height, stride uint32, format PixelFormat) uint64 {
	if !validPixels(pixels, width, height, stride) {
		return 0
	}
	return gxImageRespixels(pixels, width, height, stride, int32(format))
}

func ImagePixelsUpdate(res uint64, pixels []byte, width, height, stride uint32, format PixelFormat) bool {
	if !validPixels(pixels, width, height, stride) {
		return false
	}
	return gxImageResupdate(res, pixels, width, height, stride, int32(format))
}

func ImagePixelsFree(res uint64) {
	gxImageResfree(res)
}

func AnimationsEnabled() bool {
	return gxAnimationsEnabled()
}

func SetAnimations(mode int) {
	gxSetAnimations(mode)
}

func SystemDark() bool {
	return gxSystemDark()
}

func SetBackdrop(backdrop Backdrop) bool {
	app := getLiveApp()
	if app == 0 {
		return false
	}
	return gxSetBackdrop(app, toCBackdrop(backdrop))
}

func NavTransition(prev int, next int, mode NavPaneMode) NavTransitionKind {
	v := uint32(gxNavTransition(prev, next, int(mode)))
	return NavTransitionKind(v)
}

func Run(win Window, app App) int {
	return runStatic(win, app)
}
