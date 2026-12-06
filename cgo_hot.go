//go:build hot

package xent

/*
#cgo CFLAGS: -std=c17 -DXENT_GO_HOT=1 -I${SRCDIR}/../fluxent/include -I${SRCDIR}/../fluxent/dev/include -I${SRCDIR}/../xent-kit/include -I${SRCDIR}/../xent-core/include
#cgo windows,amd64 LDFLAGS: -L${SRCDIR}/../fluxent/build/mingw/x86_64/release
#cgo windows,arm64 LDFLAGS: -L${SRCDIR}/../fluxent/build/mingw/arm64/release
#cgo windows LDFLAGS: -lxent_dev -luser32 -lgdi32 -ldcomp -ld2d1 -ld3d11 -ldxgi -ldwrite -ldwmapi -lole32 -loleaut32 -luuid -luxtheme -limm32 -ladvapi32 -lshell32 -lcoremessaging -luiautomationcore -lruntimeobject -lwindowscodecs
*/
import "C"
