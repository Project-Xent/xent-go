//go:build dev || hot

package xent

/* #include "shim.h" */
import "C"
import "unsafe"

func gxRawCall(c *gxCall) {
	C.gx_call((*C.GxCall)(unsafe.Pointer(c)))
}
