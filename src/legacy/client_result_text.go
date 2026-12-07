package legacy

import "github.com/opennox/opennox/v1/common/memmap"

// GAME.EXE 00435700 (PE32 file offset 0x35700) publishes the result text and style.
func setRoundEndOverlayText_435700(resultText *uint16, backgroundStyle int32) *uint16 {
	destination := memmap.PtrT[[roundEndOverlayTextUnits]uint16](0x5D4594, roundEndOverlayTextOffset_69A704)[:]
	if resultText == nil {
		destination[0] = 0
	} else {
		copyLegacyCString(destination, resultText)
	}
	*memmap.PtrInt32(0x5D4594, roundEndOverlayStyleOffset_69A5C8) = backgroundStyle
	return &destination[0]
}
