package legacy

import (
	"encoding/binary"
	"image"

	"github.com/opennox/libs/common"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
	"github.com/opennox/libs/wall"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/legacycrt"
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
	wallArrowMinimumClipWidth             = 3                   // GAME.EXE 00473D84 and 00473DF8 check each half.
)

type wallClipBounds struct {
	leftX  int32
	rightX int32
}

// wallCellScreenPosition_473C42 converts the wall cell origin to screen pixels.
// GAME.EXE PE32 file offset 0x073C42.
func wallCellScreenPosition_473C42(viewport *noxrender.Viewport, gridX, gridY byte) (screenX, screenY int32) {
	return int32(viewport.Screen.Min.X) + common.GridStep*int32(gridX) - int32(viewport.World.Min.X),
		int32(viewport.Screen.Min.Y) + common.GridStep*int32(gridY) - int32(viewport.World.Min.Y)
}

// DrawWallSprite_473C10 draws the visible wall cell and records it as explored.
// GAME.EXE PE32 file offset 0x073C10.
func DrawWallSprite_473C10(viewport *noxrender.Viewport, wallCell *server.Wall) {
	if wallCell == nil || !wallCell.WallFlags.Has(server.WallFlagDrawThisPass) {
		return
	}
	cellScreenX, cellScreenY := wallCellScreenPosition_473C42(viewport, wallCell.GridX, wallCell.GridY)
	cellWorldOrigin := image.Pt(common.GridStep*int(wallCell.GridX), common.GridStep*int(wallCell.GridY))
	visibleDirection := memmap.Int32(0x587000, wallSightMaskShapeOffset_5AB774+4*uintptr(wallCell.SightSegments))
	if visibleDirection == -1 {
		visibleDirection = int32(wallCell.Direction)
	}
	spriteDirection := visibleDirection
	if wallCell.WallFlags.Has(wall.FlagWindow) &&
		(visibleDirection == int32(server.WallDirUp) || visibleDirection == int32(server.WallDirDown)) {
		spriteDirection += int32(server.WallDirWindowUp - server.WallDirUp)
	}
	bounds := wallClipBounds{rightX: clientDisplayStorageNative.width}
	if memmap.Uint32(0x587000, WallAndDoorSightClippingOffset_59ABA8) != 0 {
		var visible bool
		bounds, spriteDirection, visible = clipWallSpriteToSight_473CBB(
			visibleDirection, spriteDirection, cellScreenX, cellScreenY, bounds.rightX)
		if !visible {
			return
		}
		if bounds.leftX >= bounds.rightX {
			wallCell.ClearDrawPass_4745A5()
			return
		}
	}

	frontWall := wallCell.WallFlags.Has(wall.FlagFront)
	allowTranslucentFrontWall := Get_nox_client_translucentFrontWalls_805844() != 0
	spriteVariant := int32(wallCell.WallFlags>>2) & 2 // The breakable flag selects sprite variants 2 and 3.
	if frontWall {
		spriteVariant |= 1
	}
	variation := int(wallCell.Variation)
	definition := GetServer().S().Walls.DefinitionSlot_410D40(int(wallCell.TileIndex))
	if definition == nil {
		wallCell.ClearDrawPass_4745A5()
		return
	}
	drawTranslucent := frontWall && allowTranslucentFrontWall && definition.Flags&server.WallDefDepthSorted == 0

	front := GetClient()
	gradientLighting := memmap.Uint32(0x587000, WallGradientLightingOffset_59ABB0) != 0
	var startRGB, endRGB [3]uint32
	spriteInset := int32(50) // GAME.EXE 00474483 positions a wall with flat lighting.
	if gradientLighting {
		startLightPoint, endLightPoint := wallLightSampleEndpoints_47404B(cellWorldOrigin, visibleDirection)
		// The next sample reuses the lighting sampler's RGB storage.
		copy(startRGB[:], front.SampleWorldLight_469920(startLightPoint))
		copy(endRGB[:], front.SampleWorldLight_469920(endLightPoint))
		spriteInset = 51 // GAME.EXE 00474346 positions a wall with gradient lighting.
	} else {
		copy(startRGB[:], front.SampleWorldLight_469920(cellWorldOrigin.Add(image.Pt(common.GridStep/2, common.GridStep/2))))
	}
	spriteOffset := definition.DrawOffset(int(spriteDirection), variation, int(spriteVariant))
	spriteScreenX := cellScreenX + int32(spriteOffset.X) - spriteInset
	spriteScreenY := cellScreenY - (int32(spriteOffset.Y) + spriteInset + common.GridStep - 1)
	render := front.R2()
	render.Data().SetColorMultiplication_4345F0(1)
	render.SetColorMultAndIntensityRGB(byte(startRGB[0]), byte(startRGB[1]), byte(startRGB[2]))
	if gradientLighting && !drawTranslucent {
		handle := noxrender.ImageHandle(definition.Sprite(int(spriteDirection), variation, int(spriteVariant)))
		sprite := render.GetBag().AsImage(handle)
		if sprite.Type()&wallSpriteImageTypeMask == wallSpriteGradientImageType {
			drawGradientWallSprite_480EF0(sprite.Pixdata(), image.Pt(int(spriteScreenX), int(spriteScreenY)), &startRGB, &endRGB,
				clientDisplayStorageNative.height, bounds.leftX, bounds.rightX, 0)
		}
	} else if setHorizontalSpriteClip_47D380(bounds.leftX, bounds.rightX) {
		if drawTranslucent {
			render.Data().SetAlphaEnabled(true)
			render.Data().SetAlpha(0x80)
		}
		render.SetInterlacing(Get_nox_client_highResFrontWalls_80820() == 0, int(int8(viewport.World.Min.Y)))
		sprite := noxrender.ImageHandle(definition.Sprite(int(spriteDirection), variation, int(spriteVariant)))
		render.DrawImageAt(render.GetBag().AsImage(sprite), image.Pt(int(spriteScreenX), int(spriteScreenY)))
		render.SetInterlacing(false, 0)
		if drawTranslucent {
			render.Data().SetAlphaEnabled(false)
		}
	}
	render.Data().SetColorMultiplication_4345F0(0)
	wallCell.ClearDrawPass_4745A5()
	wallCell.Explored = 1
}

// wallClipSegmentEndpoints_473CD4 adds the cell origin to a relative segment.
// GAME.EXE PE32 file offset 0x073CD4.
func wallClipSegmentEndpoints_473CD4(segmentOffset uintptr, cellScreenX, cellScreenY int32) (image.Point, image.Point) {
	record := memmap.Slice(0x587000, segmentOffset)
	startX := int32(binary.LittleEndian.Uint32(record[0:4]))
	startY := int32(binary.LittleEndian.Uint32(record[4:8]))
	endX := int32(binary.LittleEndian.Uint32(record[8:12]))
	endY := int32(binary.LittleEndian.Uint32(record[12:16]))
	return image.Pt(int(cellScreenX+startX), int(cellScreenY+startY)),
		image.Pt(int(cellScreenX+endX), int(cellScreenY+endY))
}

func clientWallClipSegment(segmentStart, segmentEnd image.Point, bounds wallClipBounds) (wallClipBounds, bool) {
	left, right, visible := GetClient().ClipWallSegment(segmentStart, segmentEnd, int(bounds.leftX), int(bounds.rightX))
	return wallClipBounds{leftX: int32(left), rightX: int32(right)}, visible
}

// clipWallSpriteToSight_473CBB sets the horizontal clip and selects partial
// arrow sprites when a single segment remains visible. PE32 file offset 0x073CBB.
func clipWallSpriteToSight_473CBB(visibleDirection, spriteDirection, cellScreenX, cellScreenY, screenWidth int32) (wallClipBounds, int32, bool) {
	directionOffset := wallClipSegmentStride * uintptr(visibleDirection)
	firstStart, firstEnd := wallClipSegmentEndpoints_473CD4(wallFirstClipSegmentOffset_59BDC0+directionOffset, cellScreenX, cellScreenY)
	screenBounds := wallClipBounds{rightX: screenWidth}
	switch visibleDirection {
	case int32(server.WallDirArrowDown), int32(server.WallDirArrowUp):
		bounds, firstVisible := clientWallClipSegment(firstStart, firstEnd, screenBounds)
		if !firstVisible {
			bounds.leftX = int32(firstEnd.X)
		}
		secondStart, secondEnd := wallClipSegmentEndpoints_473CD4(wallSecondClipSegmentOffset_59BE00+directionOffset, cellScreenX, cellScreenY)
		bounds, secondVisible := clientWallClipSegment(secondStart, secondEnd, bounds)
		if !secondVisible {
			if !firstVisible {
				return bounds, spriteDirection, false
			}
			bounds.rightX = min(bounds.rightX, int32(secondStart.X))
		}
		return bounds, spriteDirection, true
	case int32(server.WallDirArrowLeft), int32(server.WallDirArrowRight):
		firstBounds, firstVisible := clientWallClipSegment(firstStart, firstEnd,
			wallClipBounds{leftX: int32(firstStart.X), rightX: int32(firstEnd.X)})
		firstVisible = firstVisible && firstBounds.rightX-firstBounds.leftX >= wallArrowMinimumClipWidth
		secondStart, secondEnd := wallClipSegmentEndpoints_473CD4(wallSecondClipSegmentOffset_59BE00+directionOffset, cellScreenX, cellScreenY)
		secondStartX, secondEndX := int32(secondStart.X), int32(secondEnd.X)
		bounds, secondVisible := clientWallClipSegment(secondStart, secondEnd,
			wallClipBounds{leftX: secondStartX, rightX: secondEndX})
		secondVisible = secondVisible && bounds.rightX-bounds.leftX >= wallArrowMinimumClipWidth
		switch {
		case firstVisible && secondVisible:
			bounds.leftX = min(bounds.leftX, firstBounds.leftX)
			bounds.rightX = max(bounds.rightX, firstBounds.rightX)
			if bounds.leftX <= secondStartX {
				bounds.leftX = 0
			}
			if bounds.rightX >= secondEndX {
				bounds.rightX = screenWidth
			}
		case firstVisible:
			bounds = firstBounds
			if visibleDirection == int32(server.WallDirArrowLeft) {
				spriteDirection = int32(server.WallDirUp)
				if bounds.rightX == secondEndX {
					bounds.rightX = screenWidth
				}
			} else {
				spriteDirection = int32(server.WallDirDown)
				if bounds.leftX == secondStartX {
					bounds.leftX = 0
				}
			}
		case secondVisible:
			spriteDirection = int32(server.WallDirRightHalfArrowUp)
			if visibleDirection != int32(server.WallDirArrowLeft) {
				spriteDirection = int32(server.WallDirLeftHalfArrowUp)
			}
			if bounds.leftX == secondStartX {
				bounds.leftX = 0
			}
			if bounds.rightX == secondEndX {
				bounds.rightX = screenWidth
			}
		}
		return bounds, spriteDirection, firstVisible || secondVisible
	default:
		bounds, visible := clientWallClipSegment(firstStart, firstEnd, screenBounds)
		return bounds, spriteDirection, visible
	}
}

// wallLightSampleEndpoints_47404B chooses the two world-space light samples
// for the visible wall direction. GAME.EXE PE32 file offset 0x07404B.
func wallLightSampleEndpoints_47404B(cellWorldOrigin image.Point, visibleDirection int32) (startLightPoint, endLightPoint image.Point) {
	const cell, halfCell = common.GridStep, common.GridStep / 2
	switch visibleDirection {
	case int32(server.WallDirUp), int32(server.WallDirTNorthWest):
		return cellWorldOrigin.Add(image.Pt(0, cell)), cellWorldOrigin.Add(image.Pt(cell, 0))
	case int32(server.WallDirDown), int32(server.WallDirTNorthEast):
		return cellWorldOrigin, cellWorldOrigin.Add(image.Pt(cell, cell))
	case int32(server.WallDirArrowDown):
		return cellWorldOrigin, cellWorldOrigin.Add(image.Pt(cell, 0))
	case int32(server.WallDirArrowLeft):
		return cellWorldOrigin.Add(image.Pt(halfCell, halfCell)), cellWorldOrigin.Sub(image.Pt(cell, cell))
	case int32(server.WallDirArrowRight):
		return cellWorldOrigin.Add(image.Pt(0, cell)), cellWorldOrigin.Add(image.Pt(halfCell, cell-halfCell))
	default:
		return cellWorldOrigin.Add(image.Pt(0, cell)), cellWorldOrigin.Add(image.Pt(cell, cell))
	}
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
	center := floorProbePoint_475A7B(viewport.World.Max)
	tileIndex := tileFromPointInWorld411160(&center, activeFloorWorld())
	return bool2int(tileIndex != 255 && tileIndex != -1)
}

// floorProbePoint_475A7B stores the signed camera coordinates using the
// original startup x87 rounding mode before calling the floor tile lookup.
func floorProbePoint_475A7B(center image.Point) types.Pointf {
	return types.Ptf(
		legacycrt.Float32TowardZero(float64(int32(center.X))),
		legacycrt.Float32TowardZero(float64(int32(center.Y))),
	)
}
