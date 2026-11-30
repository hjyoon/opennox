package legacy

import (
	"encoding/binary"
	"unicode/utf16"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type chatBubble struct {
	text          [318]uint16
	durationHint  uint32
	expireFrame   uint32
	drawableX     uint16
	drawableY     uint16
	x, y          int32
	netCode       uint32
	visible       uint32
	drawTail      uint32
	_             uint32
	width, height int32
	order         int32
	_             [2]uint32
	drawable      *client.Drawable
	next, prev    *chatBubble
}

var chatBubbleAllocator unsafe.Pointer

func ChatBubbleSize() uintptr { return unsafe.Sizeof(chatBubble{}) }

func Get_nox_alloc_chat_1197364() unsafe.Pointer { return chatBubbleAllocator }

func Set_nox_alloc_chat_1197364(p unsafe.Pointer) { chatBubbleAllocator = p }

func Nox_xxx_netCode2ChatBubble_48D850(code int) int {
	return int(uintptr(unsafe.Pointer(chatBubbleByCode(uint32(code)))))
}

func Nox_xxx_createTextBubble_48D880(packet []byte, text string) {
	if len(packet) < chatBubblePacketHeaderSize {
		return
	}
	wide := append(utf16.Encode([]rune(text)), 0)
	createChatBubble(packet, &wide[0])
}

var chatBubbleHead, chatBubbleTail *chatBubble

func chatBubblePool() *alloc.Class {
	return alloc.AsClass(chatBubbleAllocator)
}

func resetChatBubbleList() {
	chatBubbleHead, chatBubbleTail = nil, nil
	*memmap.PtrUint32(0x5D4594, 1197368) = 0
}

func Sub_48D800() {
	if pool := chatBubblePool(); pool != nil {
		pool.Free()
	}
	Set_nox_alloc_chat_1197364(nil)
	resetChatBubbleList()
}

func chatBubbleByCode(code uint32) *chatBubble {
	for bubble := chatBubbleHead; bubble != nil; bubble = bubble.next {
		if bubble.netCode == code {
			return bubble
		}
	}
	return nil
}

const chatBubblePacketHeaderSize = 11

func createChatBubble(packet []byte, text *uint16) {
	code := uint32(binary.LittleEndian.Uint16(packet[1:3]))
	bubble := chatBubbleByCode(code)
	isNew := bubble == nil
	if isNew {
		bubble = (*chatBubble)(chatBubblePool().NewObject())
		if bubble == nil {
			return
		}
	}
	copyChatBubbleText(&bubble.text, text)
	bubble.durationHint = uint32(packet[8])
	bubble.drawableX = binary.LittleEndian.Uint16(packet[4:6])
	bubble.drawableY = binary.LittleEndian.Uint16(packet[6:8])
	bubble.netCode = code
	duration := uint32(binary.LittleEndian.Uint16(packet[9:11]))
	if duration == 0 {
		duration = gameFPS() * (min(uint32(bubble.durationHint)/8, 8) + 2)
	}
	bubble.expireFrame = gameFrame() + duration

	if isNew {
		tail := chatBubbleTail
		bubble.prev, bubble.next = tail, nil
		if tail == nil {
			chatBubbleHead = bubble
		} else {
			tail.next = bubble
		}
		chatBubbleTail = bubble
	}
}

func copyChatBubbleText(dst *[318]uint16, text *uint16) {
	if text == nil {
		dst[0] = 0
		return
	}
	for i := range len(dst) - 1 {
		value := *(*uint16)(unsafe.Add(unsafe.Pointer(text), i*2))
		dst[i] = value
		if value == 0 {
			return
		}
	}
	dst[len(dst)-1] = 0
}

func unlinkChatBubble(bubble *chatBubble) {
	if bubble.prev != nil {
		bubble.prev.next = bubble.next
	} else {
		chatBubbleHead = bubble.next
	}
	if bubble.next != nil {
		bubble.next.prev = bubble.prev
	} else {
		chatBubbleTail = bubble.prev
	}
}

func RemoveChatBubble(code int) {
	bubble := chatBubbleByCode(uint32(code))
	if bubble != nil {
		unlinkChatBubble(bubble)
		chatBubblePool().FreeObjectFirst(unsafe.Pointer(bubble))
	}
}

func ResetChatBubbles() {
	chatBubblePool().FreeAllObjects()
	resetChatBubbleList()
}
