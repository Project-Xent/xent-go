//go:build !dev && !hot

package xent

/*
#cgo CFLAGS: -std=c17 -I${SRCDIR}/include
#cgo windows,amd64 LDFLAGS: -L${SRCDIR}/lib/windows_amd64
#cgo windows,arm64 LDFLAGS: -L${SRCDIR}/lib/windows_arm64
#cgo windows LDFLAGS: -lxent -luser32 -lgdi32 -ldcomp -ld2d1 -ld3d11 -ldxgi -ldwrite -ldwmapi -lole32 -loleaut32 -luuid -luxtheme -limm32 -ladvapi32 -lshell32 -lcoremessaging -luiautomationcore -lruntimeobject -lwindowscodecs
*/
import "C"
