package legacy

import "unsafe"

var videoRows **uint16

// VideoModeRowsC exposes the published native row table to ownership tests.
var VideoModeRowsC = &videoRows

func Set_nox_pixbuffer_rows_3798784(rows unsafe.Pointer) {
	videoRows = (**uint16)(rows)
}
