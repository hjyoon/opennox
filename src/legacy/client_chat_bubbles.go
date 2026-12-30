package legacy

import (
	"encoding/binary"
	"unicode/utf16"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// GAME.EXE 0048D7D2 allocates 0x2B4-byte chat records. The original
// next and previous links are at +0x2AC and +0x2B0.
type chatBubble struct {
	text          [318]uint16 // PE32 +0x000. NUL-terminated UTF-16.
	durationHint  uint32      // PE32 +0x27C. Text packet size byte used for the default duration.
	expireFrame   uint32      // PE32 +0x280. Server frame after which the bubble expires.
	drawableX     uint16      // PE32 +0x284. Packet X coordinate.
	drawableY     uint16      // PE32 +0x286. Packet Y coordinate.
	x, y          int32       // PE32 +0x288 and +0x28C. Bubble origin in screen pixels.
	netCode       uint32      // PE32 +0x290. Sender's drawable network code.
	visible       uint32      // PE32 +0x294. Draw the bubble if nonzero.
	drawTail      uint32      // PE32 +0x298. Draw the notch toward the speaker if nonzero.
	_             uint32      // PE32 +0x29C. Go stores the native-width drawable pointer below.
	width, height int32       // PE32 +0x2A0 and +0x2A4. Wrapped text bounds in pixels.
	order         int32       // PE32 +0x2A8. List order used by overlap resolution.
	_             [2]uint32
	drawable      *client.Drawable // Original PE32 slot +0x29C.
	next, prev    *chatBubble      // Original PE32 slots +0x2AC and +0x2B0.
}

var chatBubbleAllocator unsafe.Pointer // PE32 006F8AC8. Pool published at 0048D7EB.

func ChatBubbleSize() uintptr { return unsafe.Sizeof(chatBubble{}) }

func ChatBubbleAllocator_6F8AC8() unsafe.Pointer { return chatBubbleAllocator }

func SetChatBubbleAllocator_6F8AC8(p unsafe.Pointer) { chatBubbleAllocator = p }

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

// CreateChatBubbleUTF16_48D880 copies a packet's formatted WCHAR text into the bubble.
// GAME.EXE PE32 file offset 0x08D880.
func CreateChatBubbleUTF16_48D880(packet []byte, text *uint16) {
	if len(packet) < chatBubblePacketHeaderSize {
		return
	}
	createChatBubble(packet, text)
}

var (
	chatBubbleHead *chatBubble // PE32 006F8ACC.
	chatBubbleTail *chatBubble // PE32 006F8AD0.
)

func chatBubblePool() *alloc.Class {
	return alloc.AsClass(chatBubbleAllocator)
}

func resetChatBubbleList() {
	chatBubbleHead, chatBubbleTail = nil, nil
	const chatBubbleHeadOffset_6F8ACC = 1197368
	*memmap.PtrUint32(0x5D4594, chatBubbleHeadOffset_6F8ACC) = 0
}

func FreeClientChatBubbles_48D800() {
	if pool := chatBubblePool(); pool != nil {
		pool.Free()
	}
	SetChatBubbleAllocator_6F8AC8(nil)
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

func RemoveChatBubble_48E8E0(code int) {
	bubble := chatBubbleByCode(uint32(code))
	if bubble != nil {
		unlinkChatBubble(bubble)
		chatBubblePool().FreeObjectFirst(unsafe.Pointer(bubble))
	}
}

func ResetChatBubbles_48E940() {
	chatBubblePool().FreeAllObjects()
	resetChatBubbleList()
}
