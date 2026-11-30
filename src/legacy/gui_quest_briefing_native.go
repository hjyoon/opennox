package legacy

/*
#include "client__gui__guibrief.h"
#include "noxstring.h"
*/
import "C"

import (
	"fmt"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

const briefingStringsFile = "C:\\NoxPost\\src\\client\\Gui\\GUIBrief.c"

func briefingText(name string, line int32) *C.wchar2_t {
	return nox_strman_loadString_40F1D0(internCStr(name), nil, internCStr(briefingStringsFile), line)
}

func loadChapterBriefing(image string, line int32, offset uintptr) {
	*memmap.PtrPtr(0x5D4594, offset) = unsafe.Pointer(g2bImage(image))
	var dialog *C.char
	key := internCStr("Briefing:" + image)
	text := nox_strman_loadString_40F1D0(key, &dialog, internCStr(briefingStringsFile), line)
	*memmap.PtrPtr(0x5D4594, offset+4) = unsafe.Pointer(text)
	*memmap.PtrPtr(0x5D4594, offset+8) = unsafe.Pointer(dialog)
}

//export sub_44E410
func sub_44E410() *C.wchar2_t {
	for chapter := 1; chapter <= 11; chapter++ {
		for class := range 3 {
			className := GoString((*C.char)(*memmap.PtrPtr(0x587000, 122944+4*uintptr(class))))
			sound := uint32(chapter + 2)
			switch chapter {
			case 1:
				sound = 1
			case 2:
				sound = [...]uint32{4, 2, 3}[class]
			}
			offset := 831300 + 32*uintptr(11*class+chapter-1)
			loadChapterBriefing(fmt.Sprintf("%sChapterBegin%d", className, chapter), 1221, offset)
			*memmap.PtrUint32(0x5D4594, offset+12) = sound
			loadChapterBriefing(fmt.Sprintf("%sChapterLoss%d", className, chapter), 1227, offset+16)
			*memmap.PtrUint32(0x5D4594, offset+28) = sound
		}
	}
	*memmap.PtrPtr(0x5D4594, 831264) = unsafe.Pointer(g2bImage("CreditsImage"))
	var dialog *C.char
	text := nox_strman_loadString_40F1D0(internCStr("Nox:Credits"), &dialog, internCStr(briefingStringsFile), 1233)
	*memmap.PtrPtr(0x5D4594, 831268) = unsafe.Pointer(text)
	*memmap.PtrPtr(0x5D4594, 831272) = unsafe.Pointer(dialog)
	return text
}

//export sub_44E8E0
func sub_44E8E0(_ *C.nox_window, draw *C.nox_window_data) C.int {
	return C.int(drawQuestBriefingScore(asWindowData(draw)))
}

//export sub_44F0F0
func sub_44F0F0(_ *C.nox_window, draw *C.nox_window_data) C.int {
	return C.int(drawQuestBriefingStage(asWindowData(draw)))
}
