//go:build !dev && !hot

package xent

import (
	"syscall"
	"unsafe"

	"github.com/Project-Xent/xent-go/internal/syso"
)

func gxRawCall(c *gxCall) {
	syscall.SyscallN(syso.CallPtr(), uintptr(unsafe.Pointer(c)))
}
