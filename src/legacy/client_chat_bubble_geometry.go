package legacy

import "unsafe"

type chatBubbleRect struct{ left, top, right, bottom int32 }

func chatBubbleDefaultFontHeight() int32 {
	render := GetClient().R2()
	return int32(render.FontHeight(render.GetFonts().AsFont(nil)))
}

func chatBubbleTouchesRect(box *chatBubbleRect, left, top, right, bottom int32) bool {
	corner := func(x, y int32) bool {
		return x >= left && x <= right && y >= top && y <= bottom
	}
	return corner(box.left, box.top) || corner(box.right, box.bottom)
}

func avoidChatBubbleInterfacePanels_48E000(box *chatBubbleRect, drawTail *uint32) bool {
	width, height := clientDisplayStorageNative.width, clientDisplayStorageNative.height
	if box.left < 0 || box.top < 0 || box.right > width || box.bottom > height {
		*drawTail = 0
	}
	panelBottom := int32(55)
	if inventoryTrayOpenOrOpening_467C80() {
		panelBottom = 279
	}
	blocked := chatBubbleTouchesRect(box, 0, 0, 563, panelBottom)
	if blocked {
		box.top, *drawTail = panelBottom, 0
	}
	if Nox_client_getRenderGUI() == 0 {
		return bool(blocked)
	}
	for _, panel := range [...][3]int32{
		{0, height - 127, 111},
		{width/2 - 160, height - 74, width/2 + 160},
		{width - 91, height - 201, width},
	} {
		if chatBubbleTouchesRect(box, panel[0], panel[1], panel[2], height) {
			box.top += panel[1] - box.bottom
			*drawTail = 0
		}
	}
	blocked = hasActiveSummon_4C3260() && chatBubbleTouchesRect(box, width-87, 0, width, 145)
	if blocked {
		box.top, *drawTail = 145, 0
	}
	return bool(blocked)
}

var chatBubbleMoves = [69][2]byte{
	17: {0xa0, 0x08},
	18: {0x30, 0x8a},
	20: {0x90, 0x02},
	33: {0xc0, 0x2c},
	34: {0xf0, 0x0f},
	36: {0xc0, 0x13},
	65: {0x60, 0x04},
	66: {0x30, 0x45},
	68: {0x50, 0x01},
}

func positionChatBubble_48E240(bubble *chatBubble) byte {
	if bubble == chatBubbleHead {
		return 0
	}
	var result byte
	for earlier := chatBubbleHead; earlier != nil; earlier = earlier.next {
		result = byte(earlier.visible)
		if earlier.visible == 0 {
			continue
		}
		result = byte(earlier.order)
		if uint32(earlier.order) >= uint32(bubble.order) {
			return result
		}
		result = 0
		if !chatBubbleRectsOverlap_48E480(bubble, earlier) {
			continue
		}
		zone := classifyChatBubbleScreenZone_48E530(bubble.x+int32(uint32(bubble.width)/2), bubble.y+int32(uint32(bubble.height)/2))
		for _, moves := range chatBubbleMoves[zone] {
			for bit := range 8 {
				result = byte(1 << bit)
				if moves&result == 0 {
					continue
				}
				gap := 2 * chatBubbleDefaultFontHeight()
				var x, y int32
				chatBubbleCandidate_48E6A0(result, gap, bubble, earlier, &x, &y)
				if canPlaceChatBubbleAt_48E5C0(bubble, x, y) {
					bubble.x, bubble.y = x, y
					return 1
				}
				result = 0
			}
		}
		break
	}
	return result
}

func chatBubbleRectsOverlap_48E480(a, b *chatBubble) bool {
	pad := chatBubbleDefaultFontHeight()
	return uint32(a.x-pad) < uint32(b.x+b.width+pad) &&
		uint32(a.x+a.width+pad) > uint32(b.x-pad) &&
		uint32(a.y-pad) < uint32(b.y+b.height+pad) &&
		a.y+a.height+pad > b.y-pad
}

func classifyChatBubbleScreenZone_48E530(x, y int32) int32 {
	column := int32(16)
	if x >= 2*clientDisplayStorageNative.width/3 {
		column = 64
	} else if x >= clientDisplayStorageNative.width/3 {
		column = 32
	}
	if y < clientDisplayStorageNative.height/3 {
		return column | 1
	}
	if y >= 2*clientDisplayStorageNative.height/3 {
		return column | 4
	}
	return column | 2
}

func canPlaceChatBubbleAt_48E5C0(bubble *chatBubble, x, y int32) bool {
	chatBubbleDefaultFontHeight()
	rect := chatBubbleRect{left: x, top: y, right: x + bubble.width, bottom: y + bubble.height}
	tail := uint32(1)
	avoidChatBubbleInterfacePanels_48E000(&rect, &tail)
	if tail == 0 {
		return false
	}
	if bubble.visible == 0 {
		return true
	}
	for other := chatBubbleHead; other != nil; other = other.next {
		if uint32(other.order) >= uint32(bubble.order) {
			return true
		}
		oldX, oldY := bubble.x, bubble.y
		bubble.x, bubble.y = x, y
		overlaps := chatBubbleRectsOverlap_48E480(bubble, other)
		bubble.x, bubble.y = oldX, oldY
		if overlaps {
			return false
		}
	}
	return true
}

func chatBubbleCandidate_48E6A0(direction byte, gap int32, moving, earlier *chatBubble, x, y *int32) uintptr {
	switch direction {
	case 0x01, 0x04, 0x40:
		*x = earlier.x - moving.width - gap
	case 0x02, 0x08, 0x80:
		*x = earlier.x + earlier.width + gap
	case 0x10, 0x20:
		*x = moving.x
	default:
		return uintptr(gap)
	}

	// The original stores X before loading the fields needed for Y.
	switch direction {
	case 0x01, 0x02, 0x10:
		*y = earlier.y - moving.height - gap
	case 0x04, 0x08, 0x20:
		*y = earlier.y + earlier.height + gap
	case 0x40, 0x80:
		*y = moving.y
	}

	switch direction {
	case 0x01:
		return uintptr(gap)
	case 0x40:
		return uintptr(unsafe.Pointer(x))
	default:
		return uintptr(unsafe.Pointer(y))
	}
}
