package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
)

func AsWindowP(win unsafe.Pointer) *gui.Window { return (*gui.Window)(win) }
