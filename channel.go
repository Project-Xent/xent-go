package xent

/* #include "shim.h" */
import "C"
import (
	"fmt"
	"unsafe"
)

type Channel struct {
	raw *C.XtkChannel
}

func NewChannelFromHost(host *C.XtkHost) *Channel {
	if host == nil {
		return nil
	}
	scene := C.gx_scene_new(host)
	if scene == nil {
		return nil
	}
	defer C.gx_scene_free(scene)
	raw := C.gx_channel_create(scene)
	if raw == nil {
		return nil
	}
	return &Channel{raw: raw}
}

func (c *Channel) Close() {
	if c != nil && c.raw != nil {
		C.gx_channel_destroy(c.raw)
		c.raw = nil
	}
}

func (c *Channel) Pending() uint32 {
	if c == nil || c.raw == nil {
		return 0
	}
	return uint32(C.gx_channel_pending(c.raw))
}

func (c *Channel) Clear() {
	if c != nil && c.raw != nil {
		C.gx_channel_clear(c.raw)
	}
}

func (c *Channel) set(target uint64, prop uint32, v propVal) bool {
	if c == nil || c.raw == nil {
		return false
	}
	var ptr *C.char
	var l uint32
	if v.kind == C.XTK_VALUE_STRING && len(v.s) > 0 {
		ptr = (*C.char)(unsafe.Pointer(unsafe.StringData(v.s)))
		l = uint32(len(v.s))
	} else if v.kind == C.XTK_VALUE_BYTES && len(v.b) > 0 {
		ptr = (*C.char)(unsafe.Pointer(&v.b[0]))
		l = uint32(len(v.b))
	}
	return bool(C.gx_channel_set(c.raw, C.uint64_t(target), C.uint32_t(prop), C.int(v.kind), C.int64_t(v.i), C.double(v.d), ptr, C.uint32_t(l)))
}

func (c *Channel) SetBool(target uint64, prop uint32, v bool) bool {
	return c.set(target, prop, boolValue(v))
}

func (c *Channel) SetI32(target uint64, prop uint32, v int32) bool {
	return c.set(target, prop, i32Value(v))
}

func (c *Channel) SetF32(target uint64, prop uint32, v float32) bool {
	return c.set(target, prop, f32Value(v))
}

func (c *Channel) SetF64(target uint64, prop uint32, v float64) bool {
	return c.set(target, prop, f64Value(v))
}

func (c *Channel) SetEnum(target uint64, prop uint32, v uint32) bool {
	return c.set(target, prop, enumValue(v))
}

func (c *Channel) SetColor(target uint64, prop uint32, rgba uint32) bool {
	return c.set(target, prop, colorValue(rgba))
}

func (c *Channel) SetResource(target uint64, prop uint32, v uint64) bool {
	return c.set(target, prop, resourceValue(v))
}

func (c *Channel) SetStr(target uint64, prop uint32, s string) bool {
	return c.set(target, prop, strValue(s))
}

func (c *Channel) Commit() error {
	if c == nil || c.raw == nil {
		return fmt.Errorf("closed channel")
	}
	var diag [3]C.int32_t
	if !bool(C.gx_channel_commit(c.raw, &diag[0])) {
		return fmt.Errorf("channel commit failed: stage %d error %d op %d", diag[0], diag[1], diag[2])
	}
	return nil
}
