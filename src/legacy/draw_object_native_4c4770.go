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
	"github.com/opennox/opennox/v1/server"
)

var drawObjectPrevious struct {
	address uintptr
	z       int32
}

func drawObjectWallVisible4C4770(vp *noxrender.Viewport, dr *client.Drawable, worldDX int32) bool {
	if memmap.Uint32(0x587000, 80808) == 0 || dr.Flags()&0x40000001 != 0 || dr.Class()&0x80 == 0 {
		return true
	}
	cl := GetClient()
	from := [2]int32{int32(vp.Screen.Min.X) + worldDX,
		int32(vp.Screen.Min.Y) + int32(dr.Pos().Y) - int32(vp.World.Min.Y)}
	direction := dr.AngleOrIdleState
	offset := client.DoorDirectionVectorsOffset_5B6E58 + 8*uintptr(direction)
	to := [2]int32{
		from[0] + memmap.Int32(0x587000, offset),
		from[1] + memmap.Int32(0x587000, offset+4),
	}
	x, y := (from[0]+to[0])>>1, (from[1]+to[1])>>1
	if direction != 0 && direction < 24 && (direction < 8 || direction > 16) {
		if cl.SightScanlineIntersects_4C5630(int(x-5), int(x-5), int(y)) != 0 {
			from[0] -= 2
			to[0] -= 2
		} else if cl.SightScanlineIntersects_4C5630(int(x+5), int(x+5), int(y)) != 0 {
			from[0] += 2
			to[0] += 2
		}
	} else if cl.SightScanlineIntersects_4C5630(int(x), int(x), int(y-5)) != 0 {
		from[1] -= 2
		to[1] -= 2
	} else if cl.SightScanlineIntersects_4C5630(int(x), int(x), int(y+5)) != 0 {
		from[1] += 2
		to[1] += 2
	}
	_, _, visible := cl.ClipWallSegment(image.Pt(int(from[0]), int(from[1])), image.Pt(int(to[0]), int(to[1])),
		0, int(clientDisplayStorageNative.width))
	return visible
}

func drawObjectLight4C4770(dr *client.Drawable) *[9]byte {
	var light unsafe.Pointer
	if (dr.Class()&0x80000 != 0 && dr.Flags()&0x1000000 != 0) || dr.Flags()&0x40000000 != 0 {
		light = memmap.PtrOff(0x587000, 185472)
	} else {
		raw := dr.Pos()
		dst := GetClient().SampleWorldLight_469920(image.Pt(int(int32(raw.X)), int(int32(raw.Y))))
		light = unsafe.Pointer(&dst[0])
	}
	return (*[9]byte)(light)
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

func drawObjectFade4C4770(vp *noxrender.Viewport, dr *client.Drawable) {
	ghost := dr.ThingTypeIndex() == uint32(legacyWords.drawGhostType_716FC4)
	if dr.FadingOut != 0 {
		alpha := 1 - float64(gameFrame()-dr.LastVisibleDrawFrame)/float64(int32(gameFPS()))
		if alpha < 0 {
			alpha = 0.001
		}
		fade := byte(alpha * 255)
		if ghost {
			fade = min(fade, ghostVisibility4C4EC0(vp, dr))
		} else if dr.Flags()&0x4000000 != 0 {
			fade >>= 1
		}
		drawObjectSetAlpha(fade)
	} else if ghost {
		drawObjectSetAlpha(ghostVisibility4C4EC0(vp, dr))
	} else if dr.Flags()&0x4000000 != 0 {
		drawObjectSetAlpha(0x80)
	}
}

func drawObjectInvisibility4C4770(dr, local *client.Drawable, player *server.Player, sameTeam, observer bool) bool {
	if !dr.HasEnchant(server.ENCHANT_INVISIBLE) && !observer &&
		!(dr.ThingTypeIndex() == uint32(legacyWords.drawGhostType_716FC4) && local.HasEnchant(server.ENCHANT_INFRAVISION)) {
		return true
	}
	if player != nil && player.StatusFlags&1 != 0 {
		drawObjectSetAlpha(0x80)
		return true
	}
	pos := dr.Pos()
	dx, dy := int32(pos.X)-int32(dr.PreviousPositionX), int32(pos.Y)-int32(dr.PreviousPositionY)
	if dx > -4 && dx < 4 && dy > -4 && dy < 4 && local != nil && !local.HasEnchant(server.ENCHANT_INFRAVISION) && !sameTeam {
		return false
	}
	var distance int32
	if dx != 0 || dy != 0 {
		scale := int32(dr.PositionUpdateFrame) - int32(dr.PreviousPositionFrame)
		if scale == 0 {
			scale = 1
		}
		distance = legacyDoubleToInt(math.Sqrt(float64(dx*dx+dy*dy))) / scale
	}
	if observer {
		drawObjectSetAlpha(0x80)
		return true
	}
	if !sameTeam && local.HasEnchant(server.ENCHANT_INFRAVISION) {
		drawObjectSetTint(int32(worldWordStorage.clientHighlightColor_853BAC))
		drawObjectSetAlpha(0xff)
		return true
	}
	alpha := byte(0x80)
	if distance < 8 {
		alpha = byte((distance << 7) / 8)
	}
	if alpha == 0 {
		alpha = 1
	}
	if sameTeam && alpha <= 1 &&
		((dr.Class()&0x2 != 0 && dr.AnimationState == 8) || (dr.Class().Has(object.ClassPlayer) && dr.AnimationState == 0)) {
		drawObjectSetTint(int32(worldWordStorage.clientHighlightColor_853BAC))
		alpha = 0x80
	}
	drawObjectSetAlpha(alpha)
	return true
}

func drawObject4C4770(vp *noxrender.Viewport, dr *client.Drawable, img noxrender.ImageHandle) {
	if vp == nil || dr == nil || img == nil {
		return
	}
	if legacyWords.drawGhostType_716FC4 == 0 {
		legacyWords.drawGhostType_716FC4 = legacyUint32(GetClient().Cli().Things.IndByID("Ghost"))
	}
	var sameTeam, observer bool
	if dr.Class().Has(object.ClassPlayer) {
		localCode := uint32(ClientPlayerNetCode())
		info := lookupPlayerByNetCode417040(dr.RawNetCode())
		if info != nil && info.StatusFlags&1 != 0 {
			if localCode != dr.RawNetCode() {
				return
			}
			observer = true
		}
		local := teamObjectByNetCode418C80(localCode)
		team := teamObjectByNetCode418C80(dr.RawNetCode())
		sameTeam = local != nil && team != nil &&
			(localCode == dr.RawNetCode() || local.SameAs(team))
	}

	pos := dr.Pos()
	worldDX := int32(pos.X) - int32(vp.World.Min.X)
	screenX := worldDX + int32(vp.Screen.Min.X) - int32(byte(dr.ImageAnchorAndBoundsFlag))
	screenY := int32(vp.Screen.Min.Y) + int32(pos.Y) - int32(int16(dr.ZVal)) -
		int32(byte(dr.ImageAnchorAndBoundsFlag>>8)) - int32(int16(dr.ZVal2)) - int32(vp.World.Min.Y)
	if !drawObjectWallVisible4C4770(vp, dr, worldDX) {
		return
	}

	light := drawObjectLight4C4770(dr)
	z := int32(int16(dr.ZVal))
	address := uintptr(unsafe.Pointer(dr))
	restoreClip := z < 0 && drawObjectPrevious.z < 0 && drawObjectPrevious.address == address
	drawObjectPrevious.address, drawObjectPrevious.z = address, z
	render := GetClient().R2()
	if dr.HasEnchant(server.ENCHANT_FREEZE) ||
		(dr.Class()&0x2 != 0 && dr.Flags()&0x40000000 != 0 && dr.Flags()&0x8020 == 0) {
		drawObjectSetTint(int32(clientRenderColors.blue))
	} else {
		render.Data().SetColorMultiplication_4345F0(1)
		render.SetColorMultAndIntensityRGB(light[0], light[4], light[8])
	}

	drawObjectFade4C4770(vp, dr)
	if !drawObjectInvisibility4C4770(dr, AsDrawableP(*memmap.PtrPtr(0x852978, 8)), LocalClientPlayer_853BB0(), sameTeam, observer) {
		return
	}
	if !dr.Class().Has(object.ClassPlayer) && dr.HasEnchant(server.ENCHANT_INVULNERABLE) && !noxflags.HasGame(noxflags.GameModeCoop) {
		tint := clientRenderColors.blue
		if gameFrame()&1 != 0 {
			tint = clientRenderColors.white
		}
		drawObjectSetTint(int32(tint))
	}
	if !dr.HasEnchant(server.ENCHANT_INVULNERABLE) && dr.HasEnchant(server.ENCHANT_AFRAID) {
		drawObjectSetTint(memmap.Int32(0x85B3FC, 956))
	}
	if restoreClip {
		saveRenderClip_49F7F0()
		render.ClipToCroppedSpriteBottom_49F7C0()
	} else {
		render.SetSpriteBottomCrop_47D370(int(max(0, -z)))
	}
	render.DrawImageAt(render.GetBag().AsImage(img), image.Pt(int(screenX), int(screenY)))
	render.Data().SetColorMultiplication_4345F0(0)
	render.Data().SetAlphaEnabled(false)
	render.Data().SetColorization_434600(0)
	if restoreClip {
		restoreRenderClip_49F860()
	}
	dr.ImageAnchorAndBoundsFlag = dr.ImageAnchorAndBoundsFlag&0xffff | 1<<16
	dr.ImageBoundsSize = uint32(memmap.Uint16(0x973F18, DrawnImageWidthOffset_973F70)) |
		uint32(memmap.Uint16(0x973F18, DrawnImageHeightOffset_973F64))<<16
	dr.LastDrawnImage = unsafe.Pointer(img)
}

func Nox_xxx_drawObject_4C4770_draw(vp *noxrender.Viewport, dr *client.Drawable, img noxrender.ImageHandle) {
	drawObject4C4770(vp, dr, img)
}
