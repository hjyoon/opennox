package legacy

import (
	"image"
	"math"
	"unsafe"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/object"
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/server"
)

const spriteFullBrightnessRGBOffset_5B4480 = 0x5B4480 - 0x587000 // PE32 file offset 0x1B4480, loaded at 004C4A0B.

var spriteDrawHistory struct {
	address_716FC0   uintptr // GAME.EXE 004C4A55 stores the drawable in a PE32 pointer slot.
	elevation_716FBC int32   // GAME.EXE 004C4A66 stores the sign-extended sprite elevation.
}

// doorSpriteVisibleInSight_4C488E clips the door segment after probing both
// sides of its midpoint. GAME.EXE PE32 file offset 0x0C488E.
func doorSpriteVisibleInSight_4C488E(viewport *noxrender.Viewport, drawable *client.Drawable, viewportRelativeWorldX int32) bool {
	if memmap.Uint32(0x587000, WallAndDoorSightClippingOffset_59ABA8) == 0 ||
		drawable.Flags().HasAny(object.FlagSelected|object.FlagBelow) || !drawable.Class().Has(object.ClassDoor) {
		return true
	}
	const sightProbeDistance, sightClipBias = 5, 2
	front := GetClient()
	hingeX := int32(viewport.Screen.Min.X) + viewportRelativeWorldX
	hingeY := int32(viewport.Screen.Min.Y) + int32(drawable.Pos().Y) - int32(viewport.World.Min.Y)
	doorDirection := drawable.AngleOrIdleState
	directionVectorOffset := client.DoorDirectionVectorsOffset_5B6E58 + 8*uintptr(doorDirection)
	tipX := hingeX + memmap.Int32(0x587000, directionVectorOffset)
	tipY := hingeY + memmap.Int32(0x587000, directionVectorOffset+4)
	midpointX, midpointY := (hingeX+tipX)>>1, (hingeY+tipY)>>1
	if doorDirection != 0 && doorDirection < 24 && (doorDirection < 8 || doorDirection > 16) {
		if probeX := int(midpointX - sightProbeDistance); front.SightScanlineIntersects_4C5630(probeX, probeX, int(midpointY)) != 0 {
			hingeX -= sightClipBias
			tipX -= sightClipBias
		} else if probeX := int(midpointX + sightProbeDistance); front.SightScanlineIntersects_4C5630(probeX, probeX, int(midpointY)) != 0 {
			hingeX += sightClipBias
			tipX += sightClipBias
		}
	} else if front.SightScanlineIntersects_4C5630(int(midpointX), int(midpointX), int(midpointY-sightProbeDistance)) != 0 {
		hingeY -= sightClipBias
		tipY -= sightClipBias
	} else if front.SightScanlineIntersects_4C5630(int(midpointX), int(midpointX), int(midpointY+sightProbeDistance)) != 0 {
		hingeY += sightClipBias
		tipY += sightClipBias
	}
	_, _, visible := front.ClipWallSegment(image.Pt(int(hingeX), int(hingeY)), image.Pt(int(tipX), int(tipY)),
		0, int(clientDisplayStorageNative.width))
	return visible
}

func spriteWorldLight_4C49F0(drawable *client.Drawable) [3]byte {
	if (drawable.Class().Has(object.ClassLight) && drawable.Flags().Has(object.FlagEnabled)) ||
		drawable.Flags().Has(object.FlagSelected) {
		return [3]byte{
			memmap.Uint8(0x587000, spriteFullBrightnessRGBOffset_5B4480),
			memmap.Uint8(0x587000, spriteFullBrightnessRGBOffset_5B4480+4),
			memmap.Uint8(0x587000, spriteFullBrightnessRGBOffset_5B4480+8),
		}
	}
	// GAME.EXE uses the low byte of each of the three PE32 color DWORDs.
	sample := GetClient().SampleWorldLight_469920(drawable.Pos())
	return [3]byte{byte(sample[0]), byte(sample[1]), byte(sample[2])}
}

func drawObjectSetAlpha(alpha byte) {
	data := GetClient().R2().Data()
	data.SetAlphaEnabled(true)
	data.SetAlpha(alpha)
}

func drawObjectSetTint(color int32) {
	render := GetClient().R2()
	render.Data().SetColorization_434600(1)
	c := noxrender.SplitColor(noxcolor.RGBA5551(int(color)))
	render.SetColorMultAndIntensityRGB(byte(c.R), byte(c.G), byte(c.B))
}

// spriteFadeAlpha_4C4AE8 preserves the unsigned frame difference and signed
// tick rate. The x87 rounds each instruction toward zero before 00566DCC.
func spriteFadeAlpha_4C4AE8(elapsedFrames uint32, ticksPerSecond int32) byte {
	elapsed := legacycrt.Div53TowardZero(float64(elapsedFrames), float64(ticksPerSecond))
	remaining := legacycrt.Add53TowardZero(1, -elapsed)
	if !(remaining >= 0) {
		remaining = float64(float32(0.001)) // GAME.EXE 00583B28.
	}
	alpha := legacycrt.Mul53TowardZero(remaining, 255)
	return byte(legacyDoubleToInt(alpha))
}

func applySpriteFade_4C4770(vp *noxrender.Viewport, drawable *client.Drawable) {
	ghost := drawable.ThingTypeIndex() == uint32(legacyWords.drawGhostType_716FC4)
	if drawable.FadingFromSight != 0 {
		alpha := spriteFadeAlpha_4C4AE8(gameFrame()-drawable.LastVisibleDrawFrame, int32(gameFPS()))
		if ghost {
			alpha = min(alpha, ghostVisibility4C4EC0(vp, drawable))
		} else if drawable.Flags().Has(object.FlagTranslucent) {
			alpha >>= 1
		}
		drawObjectSetAlpha(alpha)
	} else if ghost {
		drawObjectSetAlpha(ghostVisibility4C4EC0(vp, drawable))
	} else if drawable.Flags().Has(object.FlagTranslucent) {
		drawObjectSetAlpha(0x80)
	}
}

func applySpriteVisibility_4C4770(drawable, localDrawable *client.Drawable, player *server.Player, sameTeam, observer bool) bool {
	if !drawable.HasEnchant(server.ENCHANT_INVISIBLE) && !observer &&
		!(drawable.ThingTypeIndex() == uint32(legacyWords.drawGhostType_716FC4) && localDrawable.HasEnchant(server.ENCHANT_INFRAVISION)) {
		return true
	}
	if player != nil && player.StatusFlags&server.PlayerStatusObserver != 0 {
		drawObjectSetAlpha(0x80)
		return true
	}
	pos := drawable.Pos()
	dx, dy := int32(pos.X)-int32(drawable.PreviousPositionX), int32(pos.Y)-int32(drawable.PreviousPositionY)
	if dx > -4 && dx < 4 && dy > -4 && dy < 4 && localDrawable != nil && !localDrawable.HasEnchant(server.ENCHANT_INFRAVISION) && !sameTeam {
		return false
	}
	var motionPerFrame int32
	if dx != 0 || dy != 0 {
		frameCount := int32(drawable.PositionUpdateFrame) - int32(drawable.PreviousPositionFrame)
		if frameCount == 0 {
			frameCount = 1
		}
		motionPerFrame = legacyDoubleToInt(math.Sqrt(float64(dx*dx+dy*dy))) / frameCount
	}
	if observer {
		drawObjectSetAlpha(0x80)
		return true
	}
	if !sameTeam && localDrawable.HasEnchant(server.ENCHANT_INFRAVISION) {
		drawObjectSetTint(int32(worldWordStorage.clientHighlightColor_853BAC))
		drawObjectSetAlpha(0xff)
		return true
	}
	alpha := byte(0x80)
	if motionPerFrame < 8 {
		alpha = byte((motionPerFrame << 7) / 8)
	}
	if alpha == 0 {
		alpha = 1
	}
	if sameTeam && alpha <= 1 &&
		((drawable.Class().Has(object.ClassMonster) && drawable.AnimationState == 8) ||
			(drawable.Class().Has(object.ClassPlayer) && drawable.AnimationState == 0)) {
		drawObjectSetTint(int32(worldWordStorage.clientHighlightColor_853BAC))
		alpha = 0x80
	}
	drawObjectSetAlpha(alpha)
	return true
}

func drawSpriteWithWorldLight_4C4770(vp *noxrender.Viewport, drawable *client.Drawable, sprite noxrender.ImageHandle) {
	if vp == nil || drawable == nil || sprite == nil {
		return
	}
	if legacyWords.drawGhostType_716FC4 == 0 {
		legacyWords.drawGhostType_716FC4 = legacyUint32(GetClient().Cli().Things.IndByID("Ghost"))
	}
	var sameTeam, observer bool
	if drawable.Class().Has(object.ClassPlayer) {
		localCode := uint32(ClientPlayerNetCode())
		info := lookupPlayerByNetCode417040(drawable.RawNetCode())
		if info != nil && info.StatusFlags&server.PlayerStatusObserver != 0 {
			if localCode != drawable.RawNetCode() {
				return
			}
			observer = true
		}
		local := teamObjectByNetCode418C80(localCode)
		team := teamObjectByNetCode418C80(drawable.RawNetCode())
		sameTeam = local != nil && team != nil &&
			(localCode == drawable.RawNetCode() || local.SameAs(team))
	}

	pos := drawable.Pos()
	worldOffsetX := int32(pos.X) - int32(vp.World.Min.X)
	screenX := worldOffsetX + int32(vp.Screen.Min.X) - int32(byte(drawable.ImageAnchorAndBoundsFlag))
	screenY := int32(vp.Screen.Min.Y) + int32(pos.Y) - int32(int16(drawable.Elevation)) -
		int32(byte(drawable.ImageAnchorAndBoundsFlag>>8)) - int32(int16(drawable.SpriteZOffset)) - int32(vp.World.Min.Y)
	if !doorSpriteVisibleInSight_4C488E(vp, drawable, worldOffsetX) {
		return
	}

	light := spriteWorldLight_4C49F0(drawable)
	elevation := int32(int16(drawable.Elevation))
	address := uintptr(unsafe.Pointer(drawable))
	reuseBottomCrop := elevation < 0 && spriteDrawHistory.elevation_716FBC < 0 && spriteDrawHistory.address_716FC0 == address
	spriteDrawHistory.address_716FC0, spriteDrawHistory.elevation_716FBC = address, elevation
	render := GetClient().R2()
	if drawable.HasEnchant(server.ENCHANT_FREEZE) ||
		(drawable.Class().Has(object.ClassMonster) && drawable.Flags().Has(object.FlagSelected) &&
			!drawable.Flags().HasAny(object.FlagDead|object.FlagDestroyed)) {
		drawObjectSetTint(int32(clientRenderColors.skyBlue))
	} else {
		render.Data().SetColorMultiplication_4345F0(1)
		render.SetColorMultAndIntensityRGB(light[0], light[1], light[2])
	}

	applySpriteFade_4C4770(vp, drawable)
	localDrawable := AsDrawableP(*memmap.PtrPtr(0x852978, localPlayerDrawableOffset_852980))
	if !applySpriteVisibility_4C4770(drawable, localDrawable, LocalClientPlayer_853BB0(), sameTeam, observer) {
		return
	}
	if !drawable.Class().Has(object.ClassPlayer) && drawable.HasEnchant(server.ENCHANT_INVULNERABLE) && !noxflags.HasGame(noxflags.GameModeCoop) {
		tint := clientRenderColors.skyBlue
		if gameFrame()&1 != 0 {
			tint = clientRenderColors.white
		}
		drawObjectSetTint(int32(tint))
	}
	if !drawable.HasEnchant(server.ENCHANT_INVULNERABLE) && drawable.HasEnchant(server.ENCHANT_AFRAID) {
		drawObjectSetTint(memmap.Int32(0x85B3FC, DefaultGrayColorOffset_85B7B8))
	}
	if reuseBottomCrop {
		saveRenderClip_49F7F0()
		render.ClipToCroppedSpriteBottom_49F7C0()
	} else {
		render.SetSpriteBottomCrop_47D370(int(max(0, -elevation)))
	}
	render.DrawImageAt(render.GetBag().AsImage(sprite), image.Pt(int(screenX), int(screenY)))
	render.Data().SetColorMultiplication_4345F0(0)
	render.Data().SetAlphaEnabled(false)
	render.Data().SetColorization_434600(0)
	if reuseBottomCrop {
		restoreRenderClip_49F860()
	}
	drawable.ImageAnchorAndBoundsFlag = drawable.ImageAnchorAndBoundsFlag&0xffff | 1<<16
	drawable.ImageBoundsSize = uint32(memmap.Uint16(0x973F18, DrawnImageWidthOffset_973F70)) |
		uint32(memmap.Uint16(0x973F18, DrawnImageHeightOffset_973F64))<<16
	drawable.LastDrawnImage = unsafe.Pointer(sprite)
}

func Nox_xxx_drawObject_4C4770_draw(vp *noxrender.Viewport, dr *client.Drawable, img noxrender.ImageHandle) {
	drawSpriteWithWorldLight_4C4770(vp, dr, img)
}
