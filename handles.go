package xent

import (
	"sync"
)

type handleTable struct {
	mu    sync.Mutex
	slots []any
	free  []uintptr
}

var gxHandles = handleTable{
	slots: []any{nil},
}

func newHandle(v any) uintptr {
	gxHandles.mu.Lock()
	defer gxHandles.mu.Unlock()
	if n := len(gxHandles.free); n > 0 {
		h := gxHandles.free[n-1]
		gxHandles.free = gxHandles.free[:n-1]
		gxHandles.slots[h] = v
		return h
	}
	h := uintptr(len(gxHandles.slots))
	gxHandles.slots = append(gxHandles.slots, v)
	return h
}

func getHandle(h uintptr) any {
	if h == 0 {
		return nil
	}
	gxHandles.mu.Lock()
	defer gxHandles.mu.Unlock()
	if int(h) >= len(gxHandles.slots) {
		return nil
	}
	return gxHandles.slots[h]
}

func freeHandle(h uintptr) {
	if h == 0 {
		return
	}
	gxHandles.mu.Lock()
	if int(h) < len(gxHandles.slots) && gxHandles.slots[h] != nil {
		gxHandles.slots[h] = nil
		gxHandles.free = append(gxHandles.free, h)
	}
	gxHandles.mu.Unlock()
}
