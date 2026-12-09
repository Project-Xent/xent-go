package xent

import (
	"fmt"
)

type Channel struct {
	raw uintptr
}

func NewChannelFromHost(host uintptr) *Channel {
	if host == 0 {
		return nil
	}
	scene := gxSceneNew(host)
	if scene == 0 {
		return nil
	}
	defer gxSceneFree(scene)
	raw := gxChannelCreate(scene)
	if raw == 0 {
		return nil
	}
	return &Channel{raw: raw}
}

func (c *Channel) Close() {
	if c != nil && c.raw != 0 {
		gxChannelDestroy(c.raw)
		c.raw = 0
	}
}

func (c *Channel) Pending() uint32 {
	if c == nil || c.raw == 0 {
		return 0
	}
	return gxChannelPending(c.raw)
}

func (c *Channel) Clear() {
	if c != nil && c.raw != 0 {
		gxChannelClear(c.raw)
	}
}

func (c *Channel) set(target uint64, prop uint32, v propVal) bool {
	if c == nil || c.raw == 0 {
		return false
	}
	return gxChannelSet(c.raw, target, prop, v)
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
	if c == nil || c.raw == 0 {
		return fmt.Errorf("closed channel")
	}
	ok, diag := gxChannelCommit(c.raw)
	if !ok {
		return fmt.Errorf("channel commit failed: stage %d error %d op %d", diag[0], diag[1], diag[2])
	}
	return nil
}
