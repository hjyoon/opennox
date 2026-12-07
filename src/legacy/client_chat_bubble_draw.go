package legacy

import (
	"image"

	noxcolor "github.com/opennox/libs/color"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
)

func DrawViewportChatBubbles_437180() { drawClientChatBubbles_48D990(GetClient().Viewport()) }

func drawClientChatBubbles_48D990(view *noxrender.Viewport) {
	fontHeight := chatBubbleDefaultFontHeight()
	ApplyViewportRenderClip_437260()
	defer GetClient().R2().SetFullRenderClip_437290()
	layoutChatBubbles_48DCF0(view)
	for bubble := chatBubbleHead; bubble != nil; bubble = bubble.next {
		if bubble.visible != 0 {
			drawVisibleChatBubble_48D9E0(bubble, fontHeight)
		}
	}
}

// drawVisibleChatBubble_48D9E0 draws the bubble and its optional speaker name.
// GAME.EXE PE32 file offset 0x08D9E0.
func drawVisibleChatBubble_48D9E0(bubble *chatBubble, fontHeight int32) {
	var playerName *uint16
	textColor := noxcolor.RGBA5551(clientRenderColors.white)
	if drawable := bubble.drawable; drawable != nil && drawable.ObjClass&4 != 0 {
		team := teamObjectByNetCode418C80(drawable.NetCode32)
		if info := lookupPlayerByNetCode417040(bubble.netCode); info != nil {
			playerName = &info.NameFinal[0]
		}
		if team != nil {
			teams := &GetServer().S().Teams
			if found := teams.ByID(team.ID); found != nil {
				textColor = noxcolor.ToRGBA5551Color(teams.GetTeamColor(found))
			}
		}
	}
	render := GetClient().R2()
	data := render.Data()
	x, y, w, h := bubble.x, bubble.y, bubble.width, bubble.height
	outline := noxcolor.RGBA5551(memmap.Int32(0x852978, 4))
	data.SetColor2(outline)
	drawChatBubbleBorder(render, x, y, w, h, fontHeight, bubble.drawTail != 0)
	x, y = x-1, y-1
	data.SetColor2(noxcolor.RGBA5551(memmap.Int32(0x85B3FC, 956)))
	drawChatBubbleBorder(render, x, y, w, h, fontHeight, bubble.drawTail != 0)

	data.SetTextColor(noxcolor.RGBA5551(clientRenderColors.white))
	data.SetColor(outline)
	// 0048DC8F and 0048DCBC pass the WCHAR addresses to the highlighted renderer.
	drawWrappedTextNative_43FAF0(render, nil, &bubble.text[0], wrappedTextRect(x, y, 128, 0), noxrender.TextHighlight)
	if playerName != nil {
		data.SetTextColor(textColor)
		nameY := y - fontHeight - 1
		drawWrappedTextNative_43FAF0(render, nil, playerName, wrappedTextRect(x, nameY, 128, 0), noxrender.TextHighlight)
	}
}

func drawChatBubbleBorder(render Render2, x, y, width, height, fontHeight int32, tail bool) {
	line := func(x0, y0, x1, y1 int32) {
		render.AddPoint(image.Pt(int(x0), int(y0)))
		render.AddPoint(image.Pt(int(x1), int(y1)))
		render.DrawLineFromPoints(render.Data().Color2())
	}
	half := fontHeight / 2
	right, bottom := x+width, y+height
	outerBottom := bottom + half
	line(x, y-half, x-half, y)
	line(x, y-half, right, y-half)
	line(right+half, y, right, y-half)
	line(right+half, y, right+half, bottom)
	line(right, outerBottom, right+half, bottom)
	if tail {
		middle := x + width/2
		line(right, outerBottom, middle+half, outerBottom)
		line(middle, outerBottom+fontHeight, middle+half, outerBottom)
		line(middle, outerBottom+fontHeight, middle-half, outerBottom)
		line(x, outerBottom, middle-half, outerBottom)
	} else {
		line(x, outerBottom, right, outerBottom)
	}
	line(x, outerBottom, x-half, bottom)
	line(x-half, y, x-half, bottom)
}
