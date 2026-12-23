package xent

import (
	"strings"
	"unsafe"
)

const keyDisposition = cXTK_EVENT_HANDLED | cXTK_EVENT_PREVENT_DEFAULT | cXTK_EVENT_STOP_PROPAGATION

func (b *builder) hook(id, event, disposition uint32, f func(*gxEvent) Msg) {
	lift := b.lift
	b.arena.setHook(id, elHook{event, disposition, func(ev *gxEvent) Msg {
		msg := f(ev)
		if msg == nil || lift == nil {
			return msg
		}
		return lift(msg)
	}})
}

func on[T any](b *builder, id, event uint32, f func(T) Msg, decode func(*gxEvent) T) {
	if f != nil {
		b.hook(id, event, cXTK_EVENT_HANDLED, func(ev *gxEvent) Msg { return f(decode(ev)) })
	}
}

func on2[T, U any](b *builder, id, event uint32, f func(T, U) Msg, decode func(*gxEvent) (T, U)) {
	if f != nil {
		b.hook(id, event, cXTK_EVENT_HANDLED, func(ev *gxEvent) Msg { return f(decode(ev)) })
	}
}

func onEnum[T ~uint32](b *builder, id, event uint32, f func(T) Msg) {
	on(b, id, event, f, func(ev *gxEvent) T { return T(ev.i1) + 1 })
}

func evText(ev *gxEvent) string { return gxStringN(ev.str, ev.strLen) }

func (b *builder) onMsg(id, event uint32, msg Msg) {
	if msg != nil {
		b.hook(id, event, cXTK_EVENT_HANDLED, func(*gxEvent) Msg { return msg })
	}
}

func (b *builder) onBool(id, event uint32, f func(bool) Msg) {
	on(b, id, event, f, func(ev *gxEvent) bool { return ev.b != 0 })
}

func (b *builder) onInt(id, event uint32, f func(int) Msg) {
	on(b, id, event, f, func(ev *gxEvent) int { return int(ev.i1) })
}

func (b *builder) onF32(id, event uint32, f func(float64) Msg) {
	on(b, id, event, f, func(ev *gxEvent) float64 { return float64(ev.f1) })
}

func (b *builder) onF64(id, event uint32, f func(float64) Msg) {
	on(b, id, event, f, func(ev *gxEvent) float64 { return ev.d1 })
}

func (b *builder) onStr(id, event uint32, f func(string) Msg) { on(b, id, event, f, evText) }

func (b *builder) onFiles(id, event uint32, f func([]string) Msg) {
	on(b, id, event, f, func(ev *gxEvent) []string {
		return strings.FieldsFunc(evText(ev), func(r rune) bool { return r == '\n' })
	})
}

func (b *builder) onQuery(id, event uint32, f func(string, int) Msg) {
	on2(b, id, event, f, func(ev *gxEvent) (string, int) { return evText(ev), int(ev.i1) })
}

func (b *builder) onIndexBool(id, event uint32, f func(int, bool) Msg) {
	on2(b, id, event, f, func(ev *gxEvent) (int, bool) { return int(ev.i1), ev.b != 0 })
}

func (b *builder) onMove(id, event uint32, f func(int, int) Msg) {
	on2(b, id, event, f, func(ev *gxEvent) (int, int) { return int(ev.i1), int(ev.i2) })
}

func (b *builder) onRange(id, event uint32, f func(float64, float64) Msg) {
	on2(b, id, event, f, func(ev *gxEvent) (float64, float64) { return float64(ev.f1), float64(ev.f2) })
}

func (b *builder) onRanges(id, event uint32, f func([]SelRange, int) Msg) {
	on2(b, id, event, f, func(ev *gxEvent) ([]SelRange, int) {
		var out []SelRange
		if ev.ranges != nil {
			for _, r := range unsafe.Slice(ev.ranges, ev.rangesCount) {
				out = append(out, SelRange{int(r.first), int(r.last)})
			}
		}
		return out, int(ev.i1)
	})
}

func (b *builder) onScroll(id, event uint32, f func(ScrollPos) Msg) {
	on(b, id, event, f, func(ev *gxEvent) ScrollPos {
		return ScrollPos{float64(ev.f1), float64(ev.f2), float64(ev.f3), float64(ev.f4)}
	})
}

func (b *builder) onKey(id, event uint32, f func(KeyEvent) Msg) {
	if f != nil {
		b.hook(id, event, keyDisposition, func(ev *gxEvent) Msg { return f(newKeyEvent(ev.u1, ev.u2)) })
	}
}

func (b *builder) onDate(id, event uint32, f func(Date) Msg) {
	on(b, id, event, f, func(ev *gxEvent) Date { return newDate(int(ev.i1)) })
}

func (b *builder) onDateSelect(id, event uint32, f func(Date, bool) Msg) {
	on2(b, id, event, f, func(ev *gxEvent) (Date, bool) { return newDate(int(ev.i1)), ev.b != 0 })
}

func (b *builder) onDateRange(id, event uint32, f func(Date, Date) Msg) {
	on2(b, id, event, f, func(ev *gxEvent) (Date, Date) { return newDate(int(ev.i1)), newDate(int(ev.i2)) })
}

func (b *builder) onTime(id, event uint32, f func(TimeOfDay) Msg) {
	on(b, id, event, f, func(ev *gxEvent) TimeOfDay { return TimeOfDay{int(ev.i1) / 60, int(ev.i1) % 60} })
}

func (b *builder) onColor(id, event uint32, f func(Color) Msg) {
	on(b, id, event, f, func(ev *gxEvent) Color { return Color(uint32(ev.i1)) })
}

func (b *builder) onCheckState(id, event uint32, f func(CheckState) Msg) {
	on(b, id, event, f, func(ev *gxEvent) CheckState { return CheckState(ev.i1) })
}

func (b *builder) onDialogResult(id, event uint32, f func(DialogResult) Msg) {
	on(b, id, event, f, func(ev *gxEvent) DialogResult { return DialogResult(ev.i1) })
}

func (b *builder) onTipClose(id, event uint32, f func(TipCloseReason) Msg) {
	on(b, id, event, f, func(ev *gxEvent) TipCloseReason { return TipCloseReason(ev.i1) })
}

func (b *builder) onSelection(id, event uint32, f func(int, int) Msg) {
	on2(b, id, event, f, func(ev *gxEvent) (int, int) { return int(ev.f1), int(ev.f2) })
}
