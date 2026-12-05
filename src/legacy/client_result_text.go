package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

func setRoundEndOverlayText_435700(resultText *uint16, backgroundStyle int32) *uint16 {
	destination := memmap.PtrT[[264]uint16](0x5D4594, roundEndOverlayTextOffset_69A704)[:]
	textLength := 0
	if resultText != nil {
		for textLength < len(destination)-1 {
			codeUnit := *(*uint16)(unsafe.Add(unsafe.Pointer(resultText), 2*textLength))
			if codeUnit == 0 {
				break
			}
			destination[textLength] = codeUnit
			textLength++
		}
	}
	destination[textLength] = 0
	*memmap.PtrInt32(0x5D4594, roundEndOverlayStyleOffset_69A5C8) = backgroundStyle
	return &destination[0]
}
