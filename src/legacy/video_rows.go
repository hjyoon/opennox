package legacy

import "github.com/opennox/libs/noximage"

var (
	videoRows               **uint16
	videoRasterFrame_973C94 *noximage.Image16
)

// VideoModeRowsC exposes the published native row table to ownership tests.
var VideoModeRowsC = &videoRows

// SetVideoRaster_973C94 publishes the active pixels with the PE32 row-table
// view. During allocation and release the row table can be absent.
func SetVideoRaster_973C94(frame *noximage.Image16, rows []*uint16) {
	videoRows = nil
	videoRasterFrame_973C94 = nil
	if len(rows) != 0 {
		videoRows = &rows[0]
		videoRasterFrame_973C94 = frame
	}
}
