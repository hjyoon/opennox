package legacy

/*
#include "GAME2_1.h"
#include "GAME2_3.h"
*/
import "C"

import "unsafe"

var _ [C.sizeof_int4]byte = [unsafe.Sizeof(chatBubbleRect{})]byte{}

//export sub_48E000
func sub_48E000(box *C.int4, drawTail *C.uint32_t) C.bool {
	return C.bool(avoidChatBubbleInterfacePanels_48E000((*chatBubbleRect)(unsafe.Pointer(box)), (*uint32)(drawTail)))
}

//export sub_48E240
func sub_48E240(unused C.int, ptr *C.uint32_t) C.char {
	return C.char(positionChatBubble_48E240((*chatBubble)(unsafe.Pointer(ptr))))
}

//export sub_48E480
func sub_48E480(a, b *C.uint32_t) C.int {
	return C.int(bool2int(chatBubbleRectsOverlap_48E480((*chatBubble)(unsafe.Pointer(a)), (*chatBubble)(unsafe.Pointer(b)))))
}

//export sub_48E530
func sub_48E530(x, y C.int) C.int {
	return C.int(classifyChatBubbleScreenZone_48E530(int32(x), int32(y)))
}

//export sub_48E5C0
func sub_48E5C0(ptr *C.uint32_t, x, y C.int) C.int {
	return C.int(bool2int(canPlaceChatBubbleAt_48E5C0((*chatBubble)(unsafe.Pointer(ptr)), int32(x), int32(y))))
}

//export sub_48E6A0
func sub_48E6A0(direction C.char, moving, earlier *C.uint32_t, x, y *C.int) C.uintptr_t {
	gap := 2 * chatBubbleDefaultFontHeight()
	return C.uintptr_t(chatBubbleCandidate_48E6A0(byte(direction), gap, (*chatBubble)(unsafe.Pointer(moving)),
		(*chatBubble)(unsafe.Pointer(earlier)), (*int32)(x), (*int32)(y)))
}
