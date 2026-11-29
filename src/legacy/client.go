package legacy

/*
#include "noxstring.h"
#include "GAME2_3.h"
void sub_4519C0();
void sub_44D3A0();
void sub_45D810();
*/
import "C"

func Sub_4519C0() {
	C.sub_4519C0()
}

func Sub_495430() {
	sub_495430()
}

func Sub_479280() {
	sub_479280()
}

func Sub_45D810() {
	C.sub_45D810()
}

func Sub_49A630() {
	sub_49A630()
}

func Sub_49BBB0() {
	sub_49BBB0()
}

func Nox_xxx_createTextBubble_48D880(pck []byte, text string) {
	if len(pck) < chatBubblePacketHeaderSize {
		return
	}
	ctext, free := CWString(text)
	defer free()
	createChatBubble(pck, ctext)
}

func ChatBubbleSize() uintptr {
	return uintptr(C.sizeof_nox_chat_bubble)
}

func RemoveChatBubble(netCode int) {
	sub_48E8E0(C.int(netCode))
}

func ResetChatBubbles() {
	sub_48E940()
}
