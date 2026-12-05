package legacy

import (
	"image"

	"github.com/opennox/libs/common"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
	"github.com/opennox/libs/wall"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

const (
	// GAME.EXE reads these DWORDs at 00473CBB and 0047403E.
	WallAndDoorSightClippingOffset_59ABA8 = 0x59ABA8 - 0x587000 // PE32 file offset 0x19ABA8.
	WallGradientLightingOffset_59ABB0     = 0x59ABB0 - 0x587000 // PE32 file offset 0x19ABB0.
	wallSightMaskShapeOffset_5AB774       = 0x5AB774 - 0x587000 // PE32 file offset 0x1AB774, read at 00473C7C.
	wallFirstClipSegmentOffset_59BDC0     = 0x59BDC0 - 0x587000 // PE32 file offset 0x19BDC0, read at 00473CD4.
	wallSecondClipSegmentOffset_59BE00    = 0x59BE00 - 0x587000 // PE32 file offset 0x19BE00, read at 00473D94.
	wallClipSegmentStride                 = 16                  // GAME.EXE 00473CCB multiplies the shape by 16.
)

type wallClipSegmentPE32 struct {
	startX int32 // PE32 +0x00.
	startY int32 // PE32 +0x04.
	endX   int32 // PE32 +0x08.
	endY   int32 // PE32 +0x0C.
}

func wallCellScreenPosition_473C42(view *noxrender.Viewport, gridX, gridY byte) (int32, int32) {
	return int32(view.Screen.Min.X) + common.GridStep*int32(gridX) - int32(view.World.Min.X),
		int32(view.Screen.Min.Y) + common.GridStep*int32(gridY) - int32(view.World.Min.Y)
}

func Nox_xxx_drawWalls_473C10(view *noxrender.Viewport, wallCell *server.Wall) {
	if wallCell == nil || !wallCell.WallFlags.Has(server.WallFlagDrawThisPass) {
		return
	}
	screenX, screenY := wallCellScreenPosition_473C42(view, wallCell.GridX, wallCell.GridY)
	worldOrigin := image.Pt(common.GridStep*int(wallCell.GridX), common.GridStep*int(wallCell.GridY))
	shape := memmap.Int32(0x587000, wallSightMaskShapeOffset_5AB774+4*uintptr(wallCell.SightSegments))
	if shape == -1 {
		shape = int32(wallCell.Direction)
	}
	spriteShape := shape
	if wallCell.WallFlags.Has(wall.FlagWindow) && (shape == 0 || shape == 1) {
		spriteShape += 11
	}
	left, right := int32(0), clientDisplayStorageNative.width
	if memmap.Uint32(0x587000, WallAndDoorSightClippingOffset_59ABA8) != 0 {
		var visible bool
		left, right, spriteShape, visible = clipWallSpriteToSight_473CBB(shape, spriteShape, screenX, screenY, right)
		if !visible {
			return
		}
		if left >= right {
			wallCell.SightSegments = 0
			wallCell.WallFlags &^= server.WallFlagDrawThisPass | wall.FlagFront
			return
		}
	}

	front := wallCell.WallFlags.Has(wall.FlagFront)
	translucent := Get_nox_client_translucentFrontWalls_805844() != 0
	spriteVariant := int32(wallCell.WallFlags>>2) & 2 // The breakable flag selects sprite variants 2 and 3.
	if front {
		spriteVariant |= 1
	}
	variation := int(wallCell.Variation)
	definition := GetServer().S().Walls.DefByInd(int(wallCell.TileIndex))
	drawTranslucent := front && translucent && definition.Flags&server.WallDefOmitFromRenderQueue == 0

	gradientLighting := memmap.Uint32(0x587000, WallGradientLightingOffset_59ABB0) != 0
	var startLight, endLight []uint32
	var savedStartLight [3]uint32
	var spriteInset int32 = 50
	if gradientLighting {
		from, to := wallLightSampleEndpoints_47404B(worldOrigin, shape)
		copy(savedStartLight[:], GetClient().SampleWorldLight_469920(from))
		startLight = savedStartLight[:]
		endLight = GetClient().SampleWorldLight_469920(to)
		spriteInset = 51
	} else {
		startLight = GetClient().SampleWorldLight_469920(worldOrigin.Add(image.Pt(11, 11)))
	}
	spriteOffset := definition.DrawOffset(int(spriteShape), variation, int(spriteVariant))
	screenX += int32(spriteOffset.X) - spriteInset
	screenY -= int32(spriteOffset.Y) + spriteInset + 22
	render := GetClient().R2()
	render.Data().SetColorMultiplication_4345F0(1)
	render.SetColorMultAndIntensityRGB(byte(startLight[0]), byte(startLight[1]), byte(startLight[2]))
	if gradientLighting && !drawTranslucent {
		sprite := noxrender.ImageHandle(definition.Sprite(int(spriteShape), variation, int(spriteVariant)))
		drawWallEdge_480EF0(sprite, screenX, screenY, (*[3]uint32)(startLight), (*[3]uint32)(endLight), clientDisplayStorageNative.height, left, right, 0)
	} else if setHorizontalSpriteClip_47D380(left, right) {
		if drawTranslucent {
			render.Data().SetAlphaEnabled(true)
			render.Data().SetAlpha(0x80)
		}
		render.SetInterlacing(Get_nox_client_highResFrontWalls_80820() == 0, int(int8(view.World.Min.Y)))
		sprite := noxrender.ImageHandle(definition.Sprite(int(spriteShape), variation, int(spriteVariant)))
		render.DrawImageAt(render.GetBag().AsImage(sprite), image.Pt(int(screenX), int(screenY)))
		render.SetInterlacing(false, 0)
		if drawTranslucent {
			render.Data().SetAlphaEnabled(false)
		}
	}
	render.Data().SetColorMultiplication_4345F0(0)
	wallCell.SightSegments = 0
	wallCell.WallFlags &^= server.WallFlagDrawThisPass | wall.FlagFront
	wallCell.Explored = 1
}

func wallClipSegmentEndpoints_473CD4(offset uintptr, screenX, screenY int32) (image.Point, image.Point) {
	segment := memmap.PtrT[wallClipSegmentPE32](0x587000, offset)
	return image.Pt(int(screenX+segment.startX), int(screenY+segment.startY)),
		image.Pt(int(screenX+segment.endX), int(screenY+segment.endY))
}

func clientWallClipSegment(segmentStart, segmentEnd image.Point, leftClipX, rightClipX int32) (int32, int32, bool) {
	clippedLeftX, clippedRightX, visible := GetClient().ClipWallSegment(segmentStart, segmentEnd, int(leftClipX), int(rightClipX))
	return int32(clippedLeftX), int32(clippedRightX), visible
}

func clipWallSpriteToSight_473CBB(shape, spriteShape, screenX, screenY, screenWidth int32) (left, right, clippedSpriteShape int32, visible bool) {
	shapeOffset := wallClipSegmentStride * uintptr(shape)
	from, to := wallClipSegmentEndpoints_473CD4(wallFirstClipSegmentOffset_59BDC0+shapeOffset, screenX, screenY)
	switch shape {
	case 7, 9:
		left, right, visible = clientWallClipSegment(from, to, 0, screenWidth)
		if !visible {
			left = int32(to.X)
		}
		secondFrom, secondTo := wallClipSegmentEndpoints_473CD4(wallSecondClipSegmentOffset_59BE00+shapeOffset, screenX, screenY)
		var secondVisible bool
		left, right, secondVisible = clientWallClipSegment(secondFrom, secondTo, left, right)
		if !secondVisible {
			if !visible {
				return left, right, spriteShape, false
			}
			right = min(right, int32(secondFrom.X))
		}
		return left, right, spriteShape, true
	case 8, 10:
		firstLeft, firstRight, firstOK := clientWallClipSegment(from, to, int32(from.X), int32(to.X))
		firstOK = firstOK && firstRight-firstLeft >= 3
		secondFrom, secondTo := wallClipSegmentEndpoints_473CD4(wallSecondClipSegmentOffset_59BE00+shapeOffset, screenX, screenY)
		startX, endX := int32(secondFrom.X), int32(secondTo.X)
		left, right, visible = clientWallClipSegment(secondFrom, secondTo, startX, endX)
		visible = visible && right-left >= 3
		switch {
		case firstOK && visible:
			left = min(left, firstLeft)
			right = max(right, firstRight)
			if left <= startX {
				left = 0
			}
			if right >= endX {
				right = screenWidth
			}
		case firstOK:
			left, right = firstLeft, firstRight
			if shape == 8 {
				spriteShape = 0
				if right == endX {
					right = screenWidth
				}
			} else {
				spriteShape = 1
				if left == startX {
					left = 0
				}
			}
		case visible:
			spriteShape = 13
			if shape != 8 {
				spriteShape = 14
			}
			if left == startX {
				left = 0
			}
			if right == endX {
				right = screenWidth
			}
		}
		return left, right, spriteShape, firstOK || visible
	default:
		left, right, visible = clientWallClipSegment(from, to, 0, screenWidth)
		return left, right, spriteShape, visible
	}
}

func wallLightSampleEndpoints_47404B(worldOrigin image.Point, shape int32) (from, to image.Point) {
	switch shape {
	case 0, 3:
		from = worldOrigin.Add(image.Pt(0, 23))
		to = worldOrigin.Add(image.Pt(23, 0))
	case 1, 4:
		from = worldOrigin
		to = worldOrigin.Add(image.Pt(23, 23))
	case 7:
		from = worldOrigin
		to = worldOrigin.Add(image.Pt(23, 0))
	case 8:
		from = worldOrigin.Add(image.Pt(11, 11))
		to = worldOrigin.Sub(image.Pt(23, 23))
	case 10:
		from = worldOrigin.Add(image.Pt(0, 23))
		to = worldOrigin.Add(image.Pt(11, 12))
	default:
		from = worldOrigin.Add(image.Pt(0, 23))
		to = worldOrigin.Add(image.Pt(23, 23))
	}
	return
}

func clientDrawableVisible474B40(drawable *client.Drawable) int32 {
	code := uint32(ClientPlayerNetCode())
	if local := teamObjectByNetCode418C80(code); local != nil {
		observed := teamObjectByNetCode418C80(drawable.NetCode32)
		if observed != nil && (code == drawable.NetCode32 || local.SameAs(observed)) {
			return 1
		}
	}
	local := AsDrawableP(*memmap.PtrPtr(0x852978, localPlayerDrawableOffset_852980))
	if drawable == local || local.HasEnchant(server.ENCHANT_INFRAVISION) {
		return 1
	}
	if drawable.Class().Has(object.ClassPlayer) {
		lookupPlayerByNetCode417040(drawable.NetCode32)
	}
	return 0
}

func CanDrawFloorAtViewportCenter_475A67(viewport *noxrender.Viewport) int {
	if noxflags.HasEngine(noxflags.EngineNoFloorRendering) {
		return 0
	}
	center := types.Pointf{X: float32(int32(viewport.World.Max.X)), Y: float32(int32(viewport.World.Max.Y))}
	tileIndex := tileFromPointNative411160(&center)
	return bool2int(tileIndex != 255 && tileIndex != -1)
}
