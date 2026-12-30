package legacy

import (
	"image"
	"math"
	"strconv"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
)

var clientHealthManaImages [10]*noxrender.Image
var clientPoisonTube *noxrender.Image

func meterRGB(r, g, b int32) uint32 {
	return noxcolor.RGB5551Color(byte(r), byte(g), byte(b)).Color32()
}

func setMeterColor(color uint32) {
	GetClient().R2().Data().SetColor2Packed(color)
}

func drawMeterRect(x, y, width, height int32) {
	r := GetClient().R2()
	r.DrawRectFilledOpaquePacked(int(x), int(y), int(width), int(height), r.Data().Color2Packed())
}

func drawMeterBubblePixel_4720C0(x, y int32) {
	r := GetClient().R2()
	r.DrawPixel(image.Pt(int(x+1), int(y)), r.Data().Color2())
	r.DrawRectFilledOpaquePacked(int(x), int(y+1), 3, 1, r.Data().Color2Packed())
	r.DrawPixel(image.Pt(int(x+1), int(y+2)), r.Data().Color2())
}

func updateClientStamina_472080() int32 {
	meter := &clientTubeMeters[4]
	if meter.current == meter.maximum {
		return int32(meter.current)
	}
	if !LegacyInputSlotFrameDiffers_416120(17) {
		return 0
	}
	add := 100 / gameFPS()
	meter.current += add
	return int32(add)
}

func handleHealthManaTubeEvent_472100(event int) int {
	switch event {
	case 7:
		previous := clientTubeState.barsVisible
		clientTubeState.barsVisible = 1 - previous
		clientTubeMeters[2].win.SetHidden(previous == 1)
		if memmap.Uint8(0x85B3FC, 12254) != 0 {
			clientTubeMeters[3].win.SetHidden(clientTubeState.barsVisible == 0)
		}
		Nox_xxx_clientPlaySoundSpecial_452D80(901, 100)
		return 1
	case 8, 12, 16:
		return 0
	default:
		return 1
	}
}

// drawPotionBottleSlot_471A80 draws the potion, count, and binding label.
// GAME.EXE PE32 file offset 0x071A80.
func drawPotionBottleSlot_471A80(win *gui.Window, _ *gui.WindowData) int {
	bottleIndex := uintptr(win.WidgetData)
	itemTypeOffset := quickHealthItemTypeOffset_6DE898 + quickPotionRecordStride_471BBF*bottleIndex
	pos := win.GlobalPos()
	renderer := GetClient().R2()
	font := renderer.GetFonts().AsFont(clientTubeState.labelFont)
	if memmap.Uint16(0x5D4594, itemTypeOffset+quickPotionCountAfterType) != 0 {
		drawable := &quickPotionDrawables[bottleIndex]
		if drawable.DrawFuncPtr != nil {
			drawable.WorldPosition = pos.Add(image.Pt(14, 15))
			viewport := packedGUIViewport(potionBottleViewportOffset_6DEED8)
			drawable.CallDrawUnchecked(&viewport)
		}
		renderer.Data().SetTextColorPacked(clientRenderColors.white)
		count := memmap.Uint16(0x5D4594, itemTypeOffset+quickPotionCountAfterType)
		var digits [5]byte
		var countText [len(digits) + 1]uint16
		for i, digit := range strconv.AppendUint(digits[:0], uint64(count), 10) {
			countText[i] = uint16(digit)
		}
		height := renderer.FontHeight(font)
		drawStringNative_43F6E0(renderer, font, &countText[0], pos.Add(image.Pt(-2, 10-height)), noxrender.TextPlain)
	}
	bindingLabel := memmap.PtrUint16(0x5D4594, itemTypeOffset-quickPotionLabelBeforeType)
	height := renderer.FontHeight(font)
	drawStringNative_43F6E0(renderer, font, bindingLabel, pos.Add(image.Pt(-2, 33-height)), noxrender.TextPlain)
	return 1
}

func handlePotionBottleSlotEvent_471B90(win *gui.Window, event int) int {
	switch event {
	case 5:
		itemTypeOffset := quickHealthItemTypeOffset_6DE898 + quickPotionRecordStride_471BBF*uintptr(win.WidgetData)
		if typeID := memmap.Int32(0x5D4594, itemTypeOffset); typeID != 0 {
			useInventoryPotion(typeID)
		}
		return 1
	case 8, 12, 16:
		return 0
	default:
		return 1
	}
}

// GAME.EXE 00470FB8, 00471C7F and 00471DED divide signed DWORDs after
// scaling. The callers handle zero maximums.
func (meter *clientTubeRecord) scaledFill(scale int32) int32 {
	scaledCurrent := scale * int32(meter.current)
	maximum := int32(meter.maximum)
	if scaledCurrent == math.MinInt32 && maximum == -1 {
		// This malformed meter drew empty before the signed divide was restored.
		return 0
	}
	return scaledCurrent / maximum
}

// drawClientFloatingMeter draws the center-screen bar (PE32 0x071C00).
func drawClientFloatingMeter(win *gui.Window, _ *gui.WindowData) int {
	index := uintptr(win.WidgetData)
	meter := &clientTubeMeters[index]
	if Nox_xxx_clientIsObserver_4372E0() != 0 || WorldDrawSuppressed_85B7C4() != 0 ||
		noxflags.HasGame(noxflags.GameMapDownloadPending|noxflags.GameMapChangePending) {
		return 1
	}
	renderer := GetClient().R2()
	x, y := clientDisplayStorageNative.width/2+15, clientDisplayStorageNative.height/2-48
	if index != 0 {
		x += 6
	}
	var fill int32
	if meter.maximum != 0 {
		fill = meter.scaledFill(48)
	}
	setMeterColor(clientRenderColors.black)
	drawMeterRect(int32(x), int32(y), 2, 48)
	setMeterColor(meter.color)
	drawMeterRect(int32(x), int32(y-fill+48), 2, int32(fill))
	border := clientRenderColors.darkRed
	if index != 0 {
		border = memmap.Uint32(0x85B3FC, 944)
	} else if clientTubeState.poisoned != 0 {
		border = memmap.Uint32(0x85B3FC, 984)
	}
	setMeterColor(border)
	renderer.DrawBorderPacked(int(x-1), int(y-1), 4, 50, renderer.Data().Color2Packed())
	return 1
}

type clientMeterBubble struct {
	x      int32  // PE32 +0x00.
	y      int32  // PE32 +0x04, in sixteenths of a pixel.
	size   int32  // PE32 +0x08.
	speed  int32  // PE32 +0x0C, in sixteenths of a pixel per draw.
	active uint32 // PE32 +0x10.
	color  uint32 // PE32 +0x14.
}

// The two consecutive tables at 006DF3D0 each occupy 0x600 bytes in PE32.
func clientTubeBubbles_6DF3D0() *[2][64]clientMeterBubble {
	return memmap.PtrT[[2][64]clientMeterBubble](0x5D4594, 0x6DF3D0-0x5D4594)
}

func clientMeterDrawBubbles(index int, left, top, level int32, color uint32) {
	bubbles := &clientTubeBubbles_6DF3D0()[index]
	for i := range bubbles {
		b := &bubbles[i]
		if b.active == 0 {
			continue
		}
		y := b.y >> 4
		if y < 125-level {
			b.active = 0
			continue
		}
		drawColor := b.color
		if clientTubeState.poisoned != 0 {
			drawColor = color
		}
		setMeterColor(drawColor)
		x := left + b.x
		if b.size <= 2 {
			drawMeterRect(x, top+y, b.size, b.size)
		} else {
			drawMeterBubblePixel_4720C0(x, top+y)
		}
		b.y -= b.speed
	}
	if level <= 1 {
		return
	}
	for i := range bubbles {
		b := &bubbles[i]
		if b.active != 0 {
			continue
		}
		switch size := commonRandomIntMinMax(1, 100); {
		case size >= 95:
			b.size = 3
		case size >= 80:
			b.size = 2
		default:
			b.size = 1
		}
		b.x = min(15-b.size, commonRandomIntMinMax(0, 14))
		b.y = 16 * (125 - b.size)
		b.speed = commonRandomIntMinMax(4, 48)
		b.active = 1
		shade := commonRandomIntMinMax(0, 64)
		if index != 0 {
			b.color = meterRGB(shade, shade, 255)
		} else {
			b.color = meterRGB(255, shade, shade)
		}
	}
}

func clientMeterDrawHealthIcon() {
	index := int32(clientTubeState.iconPhase >> 3)
	if int32(clientTubeState.iconTicks) > 0 {
		clientTubeState.iconPhase += clientTubeState.iconTicks
		clientTubeState.iconTicks--
		index = int32(clientTubeState.iconPhase) >> 3
		if index >= int32(len(clientHealthManaImages)) {
			index = 0
			clientTubeState.iconPhase = 0
		}
	}
	clientMeterRoot.DrawData().SetBackgroundImage(clientHealthManaImages[index])
}

// drawClientTube draws the lower HUD tube (PE32 0x071D10).
func drawClientTube(win *gui.Window, _ *gui.WindowData) int {
	index := int(uintptr(win.WidgetData))
	meter := &clientTubeMeters[index]
	renderer := GetClient().R2()
	if index == 0 && clientTubeState.poisoned != 0 {
		renderer.DrawImageAt(clientPoisonTube, clientMeterRoot.GlobalPos())
	}
	pos := win.GlobalPos()
	left, top := int32(pos.X)+5, int32(pos.Y)
	if GetClient().Cli().GUI.ViewportInset_973F40 != 0 {
		setMeterColor(Get_nox_color_black_2650656())
		drawMeterRect(left, top, 15, 125)
	}
	if meter.maximum == 0 {
		renderer.DrawRectFilledAlpha(int(left), int(top), 15, 125)
		return 1
	}
	level := meter.scaledFill(125)
	surface := top + 125 - level
	renderer.DrawRectFilledAlpha(int(left), int(top), 15, int(125-level))
	setMeterColor(meter.color)
	renderer.Data().SetAlphaEnabled(true)
	drawMeterRect(left, surface, 15, level)
	renderer.Data().SetAlphaEnabled(false)
	renderer.AddPoint(image.Pt(int(left), int(surface)))
	renderer.AddPointRel(image.Pt(14, 0))
	renderer.DrawLineFromPointsPacked(renderer.Data().Color2Packed())
	if index < 2 && Get_nox_client_renderBubbles_80844() == 1 {
		clientMeterDrawBubbles(index, left, top, level, uint32(meter.color))
	}
	if index == 0 {
		clientMeterDrawHealthIcon()
	}
	updateClientStamina_472080()
	return 1
}
