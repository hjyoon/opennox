//go:build !cgo

package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
)

var clientRankTokens [3]byte

var clientRankProc = struct {
	event, draw, list unsafe.Pointer
}{
	unsafe.Pointer(&clientRankTokens[0]), unsafe.Pointer(&clientRankTokens[1]), unsafe.Pointer(&clientRankTokens[2]),
}

func init() {
	noEvent := func(*gui.Window, int, uintptr, uintptr) uintptr { return 0 }
	gui.RegisterWindowProcC(clientRankProc.event, noEvent)
	gui.RegisterWindowProcC(clientRankProc.list, noEvent)
	gui.RegisterWindowDrawC(clientRankProc.draw, func(win *gui.Window, draw *gui.WindowData) int {
		return int(drawRankView_46F080(win, draw))
	})
}
