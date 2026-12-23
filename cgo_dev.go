//go:build dev && !hot

package xent

/*
#cgo CFLAGS: -std=c17 -I${SRCDIR}/../fluxent/include -I${SRCDIR}/../xent-kit/include -I${SRCDIR}/../xent-core/include
#cgo windows,amd64 LDFLAGS: -L${SRCDIR}/../fluxent/build/mingw/x86_64/release
#cgo windows,arm64 LDFLAGS: -L${SRCDIR}/../fluxent/build/mingw/arm64/release
#cgo windows LDFLAGS: -Wl,--start-group -lfluxent -lxtk -lxent_core -lcwinrt-rt -lcwinrt-bindings-foundation -lcwinrt-bindings-ui-composition -lcwinrt-bindings-ui-composition-interactions -lcwinrt-bindings-ui-viewmanagement -lcwinrt-bindings-ui-notifications -lcwinrt-bindings-data-xml-dom -lcwinrt-bindings-globalization -lcwinrt-bindings-globalization-datetimeformatting -lcwinrt-bindings-globalization-numberformatting -lcwinrt-bindings-data-text -lcwinrt-bindings-system-userprofile -lcwinrt-bindings-ui-input -Wl,--end-group -luser32 -lgdi32 -ldcomp -ld2d1 -ld3d11 -ldxgi -ldwrite -ldwmapi -lole32 -loleaut32 -luuid -luxtheme -limm32 -ladvapi32 -lshell32 -lcoremessaging -luiautomationcore -lruntimeobject -lwindowscodecs
*/
import "C"
