package xent

import (
	"math"
	"time"
)

type Theme int

const (
	ThemeSystem Theme = iota
	ThemeLight
	ThemeDark
)

type Backdrop int

const (
	BackdropDefault Backdrop = iota
	BackdropNone
	BackdropMica
	BackdropMicaAlt
	BackdropAcrylic
)

func (b Backdrop) native() int64 {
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

type Animations int

const (
	AnimationsSystem Animations = iota
	AnimationsOn
	AnimationsOff
)

func SetAnimations(a Animations) {
	switch a {
	case AnimationsOn:
		gxSetAnimations(1)
	case AnimationsOff:
		gxSetAnimations(0)
	default:
		gxSetAnimations(-1)
	}
}

func AnimationsEnabled() bool { return gxAnimationsEnabled() }

func SystemDark() bool { return gxSystemDark() }

func NavTransition(from, to int, mode NavPaneMode) NavTransitionKind {
	return NavTransitionKind(gxNavTransition(from, to, int(nativeEnum(mode))) + 1)
}

func nativeEnum[T ~uint32](v T) uint32 {
	if v == 0 {
		return 0
	}
	return uint32(v) - 1
}

type CheckState uint32

const (
	CheckStateUnchecked CheckState = iota
	CheckStateChecked
	CheckStateIndeterminate
)

type DialogResult uint32

const (
	DialogResultNone DialogResult = iota
	DialogResultPrimary
	DialogResultSecondary
)

type TipCloseReason uint32

const (
	TipCloseReasonCloseButton TipCloseReason = iota
	TipCloseReasonLightDismiss
	TipCloseReasonProgrammatic
)

type TextDecorations uint32

const (
	TextDecorationsUnderline TextDecorations = 1 << iota
	TextDecorationsStrikethrough
)

type KeyEvent struct {
	Key                            KeyCode
	Shift, Ctrl, Alt, Meta, Repeat bool
}

func newKeyEvent(code, mods uint32) KeyEvent {
	return KeyEvent{
		Key:    KeyCode(code),
		Shift:  mods&cXTK_KEY_MOD_SHIFT != 0,
		Ctrl:   mods&cXTK_KEY_MOD_CTRL != 0,
		Alt:    mods&cXTK_KEY_MOD_ALT != 0,
		Meta:   mods&cXTK_KEY_MOD_META != 0,
		Repeat: mods&cXTK_KEY_MOD_REPEAT != 0,
	}
}

type ScrollPos struct {
	X, Y, MaxX, MaxY float64
}

func (s ScrollPos) AtEnd() bool { return s.Y >= s.MaxY-1 }

type SelRange struct {
	First, Last int
}

func (r SelRange) Contains(index int) bool { return index >= r.First && index <= r.Last }

func SelectionContains(ranges []SelRange, index int) bool {
	lo, hi := 0, len(ranges)
	for lo < hi {
		mid := lo + (hi-lo)/2
		switch r := ranges[mid]; {
		case index < r.First:
			hi = mid
		case index > r.Last:
			lo = mid + 1
		default:
			return true
		}
	}
	return false
}

func SelectionCount(ranges []SelRange) int {
	total := 0
	for _, r := range ranges {
		total += max(0, r.Last-r.First+1)
	}
	return total
}

type Insets struct {
	Left, Top, Right, Bottom float64
}

func All(v float64) Insets { return Insets{v, v, v, v} }

func XY(x, y float64) Insets { return Insets{x, y, x, y} }

type Point struct {
	X, Y float64
}

// Color is laid out as 0xRRGGBBAA. Its zero value means "not set"; use
// Transparent for a color that is explicitly invisible.
type Color uint32

const Transparent Color = 0xffffff00

func RGB(rgb uint32) Color { return Color(rgb<<8 | 0xff) }

type Brush interface {
	brush()
}

type LinearGradient struct {
	X0, Y0, X1, Y1       float64
	From, To             Color
	FromOffset, ToOffset float64
}

func (Color) brush()          {}
func (LinearGradient) brush() {}

func (g LinearGradient) stops() (float32, float32) {
	if g.FromOffset == 0 && g.ToOffset == 0 {
		return 0, 1
	}
	return float32(g.FromOffset), float32(g.ToOffset)
}

func (g LinearGradient) bytes() []byte {
	s0, s1 := g.stops()
	raw := encodeF32s(float32(g.X0), float32(g.Y0), float32(g.X1), float32(g.Y1), s0, s1)
	for _, c := range [2]Color{g.From, g.To} {
		raw = append(raw, byte(c>>24), byte(c>>16), byte(c>>8), byte(c))
	}
	return raw
}

type Date struct {
	Year, Month, Day int
}

func DateOf(t time.Time) Date {
	y, m, d := t.Date()
	return Date{y, int(m), d}
}

func (d Date) code() int { return d.Year*10000 + d.Month*100 + d.Day }

func newDate(code int) Date { return Date{code / 10000, code / 100 % 100, code % 100} }

type TimeOfDay struct {
	Hour, Minute int
}

func (t *TimeOfDay) code() int {
	if t == nil {
		return -1
	}
	return t.Hour*60 + t.Minute
}

type CalendarDensity struct {
	Date   Date
	Colors []Color
}

type Visual struct {
	Background, BorderColor  Color
	BorderWidth              float64
	CornerRadius             float64
	Opacity                  *float64
	TranslateX, TranslateY   float64
	ScaleX, ScaleY, Rotation float64
}

type MotionProps uint32

const (
	MotionOpacity MotionProps = 1 << iota
	MotionTranslateX
	MotionTranslateY
	MotionScaleX
	MotionScaleY
	MotionRotation
	MotionBackground
	MotionBorderColor
	MotionCornerRadius

	MotionTranslate = MotionTranslateX | MotionTranslateY
	MotionScale     = MotionScaleX | MotionScaleY
	MotionAll       = MotionCornerRadius<<1 - 1
)

type Motion struct {
	Implicit          MotionProps
	OpacityDuration   time.Duration
	TransformDuration time.Duration
	BrushDuration     time.Duration
	Transition        ThemeTransitionKind
}

type Connected struct {
	Key              string
	Coordinate       string
	Kind             ConnectedKind
	NoShadow         bool
	OffsetX, OffsetY float64
	Duration         time.Duration
}

type TabItem struct {
	Text, Icon  string
	NotClosable bool
}

type SelectorItem struct {
	Text, Icon string
	Disabled   bool
}

type SegmentedItem struct {
	Text, Icon string
	ToolTip    string
	Disabled   bool
}

type NavBadge struct {
	Mode  BadgeMode
	Value int
	Icon  string
}

type NavItem struct {
	Kind                  NavKind
	Text, Icon            string
	Expanded              bool
	HasUnrealizedChildren bool
	Badge                 *NavBadge
}

type TreeNode struct {
	Text, Icon string
	Expanded   bool
	Disabled   bool
	Checked    bool
	Children   []TreeNode
	// HasUnrealizedChildren shows the chevron before Children is filled; load them when OnExpand fires.
	HasUnrealizedChildren bool
}

func encodeWords(words ...uint32) []byte {
	out := make([]byte, 0, len(words)*4)
	for _, w := range words {
		out = append(out, byte(w), byte(w>>8), byte(w>>16), byte(w>>24))
	}
	return out
}

func encodeF32s(xs ...float32) []byte {
	out := make([]byte, 0, len(xs)*4)
	for _, x := range xs {
		w := math.Float32bits(x)
		out = append(out, byte(w), byte(w>>8), byte(w>>16), byte(w>>24))
	}
	return out
}
