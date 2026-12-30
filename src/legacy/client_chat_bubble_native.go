package legacy

/*
#include "GAME2_3.h"
#include "common/alloc/classes/alloc_class.h"

*/
import "C"

import "unsafe"

var (
	_ [unsafe.Sizeof(chatBubble{}) - C.sizeof_nox_chat_bubble]struct{}
	_ [C.sizeof_nox_chat_bubble - unsafe.Sizeof(chatBubble{})]struct{}
	_ = [1]struct{}{}[unsafe.Offsetof(C.nox_chat_bubble{}.drawable)-unsafe.Offsetof(chatBubble{}.drawable)]
	_ = [1]struct{}{}[unsafe.Offsetof(C.nox_chat_bubble{}.next)-unsafe.Offsetof(chatBubble{}.next)]
	_ = [1]struct{}{}[unsafe.Offsetof(C.nox_chat_bubble{}.prev)-unsafe.Offsetof(chatBubble{}.prev)]
)

func chatBubbleHeadC() *C.nox_chat_bubble {
	return (*C.nox_chat_bubble)(unsafe.Pointer(chatBubbleHead))
}

//export sub_48D800
func sub_48D800() C.int {
	FreeClientChatBubbles_48D800()
	return 1
}

//export nox_xxx_netCode2ChatBubble_48D850
func nox_xxx_netCode2ChatBubble_48D850(code C.int) *C.nox_chat_bubble {
	return (*C.nox_chat_bubble)(unsafe.Pointer(chatBubbleByCode(uint32(code))))
}

//export nox_xxx_createTextBubble_48D880
func nox_xxx_createTextBubble_48D880(packet unsafe.Pointer, text *wchar2_t) {
	if packet != nil {
		createChatBubble(unsafe.Slice((*byte)(packet), chatBubblePacketHeaderSize), (*uint16)(unsafe.Pointer(text)))
	}
}

func nox_chat_bubble_unlink_48DCF0(bubble *C.nox_chat_bubble) {
	unlinkChatBubble((*chatBubble)(unsafe.Pointer(bubble)))
}

//export sub_48E8E0
func sub_48E8E0(code C.int) { RemoveChatBubble_48E8E0(int(code)) }

//export sub_48E940
func sub_48E940() { ResetChatBubbles_48E940() }
