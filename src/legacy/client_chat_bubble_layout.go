package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
)

// layoutChatBubbles_48DCF0 sizes, expires, and positions the queued bubbles.
// GAME.EXE PE32 file offset 0x08DCF0.
func layoutChatBubbles_48DCF0(vp *noxrender.Viewport) {
	render := GetClient().R2()
	fontHeight := int32(render.FontHeight(nil))
	var order int32
	for bubble := chatBubbleHead; bubble != nil; {
		next := bubble.next
		bubble.order = order
		order++
		layoutChatBubble_48DD1F(bubble, vp, render, fontHeight)
		if gameFrame() > bubble.expireFrame {
			unlinkChatBubble(bubble)
			chatBubblePool().FreeObjectFirst(unsafe.Pointer(bubble))
		}
		bubble = next
	}
	for bubble := chatBubbleHead; bubble != nil; bubble = bubble.next {
		positionChatBubble_48E240(bubble)
	}
}

// layoutChatBubble_48DD1F resolves the speaker and measures the inline caption.
// GAME.EXE PE32 file offsets 0x08DD1F and 0x08DDE1.
func layoutChatBubble_48DD1F(bubble *chatBubble, vp *noxrender.Viewport, render Render2, fontHeight int32) {
	code := int(int32(bubble.netCode &^ 0x8000))
	objects := &GetClient().Cli().Objs
	if bubble.netCode&0x8000 != 0 {
		bubble.drawable = objects.ByNetCodeStatic(code)
	} else {
		bubble.drawable = objects.ByNetCodeDynamic(code)
	}
	if dr := bubble.drawable; dr != nil {
		bubble.drawableX, bubble.drawableY = uint16(dr.WorldPosition.X), uint16(dr.WorldPosition.Y)
	}
	x := int32(vp.Screen.Min.X + int(bubble.drawableX) - vp.World.Min.X)
	y := int32(vp.Screen.Min.Y + int(bubble.drawableY) - vp.World.Min.Y)
	size, _ := measureWrappedTextNative_43F840(render, nil, &bubble.text[0], 128, noxrender.TextPlain)
	bubble.width, bubble.height = min(int32(size.X), 128), int32(size.Y)
	x -= bubble.width / 2
	y -= 64 + bubble.height
	bubble.x, bubble.y, bubble.visible, bubble.drawTail = x, y, 1, 1

	if noxflags.HasGame(noxflags.GameModeCoop) &&
		(int(x) < vp.Screen.Min.X || int(x) > vp.Screen.Max.X ||
			int(y-64) < vp.Screen.Min.Y || int(y-64) > vp.Screen.Max.Y) {
		bubble.visible, bubble.drawTail = 0, 0
		return
	}

	if left := int32(vp.Screen.Min.X) + fontHeight; x < left {
		x, bubble.drawTail = left, 0
	} else if right := int32(vp.Screen.Max.X); x+bubble.width+fontHeight > right {
		x, bubble.drawTail = right-bubble.width-fontHeight, 0
	}
	if top := int32(vp.Screen.Min.Y) + 2*fontHeight + 2; y < top {
		y, bubble.drawTail = top, 0
	} else if bottom := int32(vp.Screen.Max.Y); y+bubble.height+fontHeight > bottom {
		y, bubble.drawTail = bottom-bubble.height-fontHeight, 0
	}
	box := chatBubbleRect{left: x, top: y, right: x + bubble.width, bottom: y + bubble.height}
	avoidChatBubbleInterfacePanels_48E000(&box, &bubble.drawTail)
	bubble.x, bubble.y = box.left, box.top
}
