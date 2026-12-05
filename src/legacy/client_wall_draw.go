package legacy

import (
	"image"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func clientWallScreenPosition(view *noxrender.Viewport, x, y byte) (int32, int32) {
	return int32(view.Screen.Min.X) + 23*int32(x) - int32(view.World.Min.X),
		int32(view.Screen.Min.Y) + 23*int32(y) - int32(view.World.Min.Y)
}

func Nox_xxx_drawWalls_473C10(view *noxrender.Viewport, wall *server.Wall) {
	if wall == nil || wall.WallFlags&1 == 0 {
		return
	}
	x, y := clientWallScreenPosition(view, wall.GridX, wall.GridY)
	grid := image.Pt(23*int(wall.GridX), 23*int(wall.GridY))
	shape := memmap.Int32(0x587000, 149364+4*uintptr(wall.SightSegments))
	if shape == -1 {
		shape = int32(wall.Direction)
	}
	spriteShape := shape
	if wall.WallFlags&0x40 != 0 && (shape == 0 || shape == 1) {
		spriteShape += 11
	}
	left, right := int32(0), clientDisplayStorageNative.width
	if memmap.Uint32(0x587000, 80808) != 0 {
		var visible bool
		left, right, spriteShape, visible = clientWallClipSpan(shape, spriteShape, x, y, right)
		if !visible {
			return
		}
		if left >= right {
			wall.SightSegments = 0
			wall.WallFlags &^= 3
			return
		}
	}

	front := wall.WallFlags&2 != 0
	translucent := Get_nox_client_translucentFrontWalls_805844() != 0
	variant := int32(wall.WallFlags>>2) & 2
	if front {
		variant |= 1
	}
	variation := int(wall.Variation)
	definition := GetServer().S().Walls.DefByInd(int(wall.TileIndex))
	seeThrough := front && translucent && definition.Flags&4 == 0

	gradient := memmap.Uint32(0x587000, 80816) != 0
	var first, last []uint32
	var firstColor [3]uint32
	var inset int32 = 50
	if gradient {
		from, to := clientWallLightEndpoints(grid, shape)
		copy(firstColor[:], GetClient().SampleWorldLight_469920(from))
		first = firstColor[:]
		last = GetClient().SampleWorldLight_469920(to)
		inset = 51
	} else {
		first = GetClient().SampleWorldLight_469920(grid.Add(image.Pt(11, 11)))
	}
	offset := definition.DrawOffset(int(spriteShape), variation, int(variant))
	x += int32(offset.X) - inset
	y -= int32(offset.Y) + inset + 22
	render := GetClient().R2()
	render.Data().SetColorMultiplication_4345F0(1)
	render.SetColorMultAndIntensityRGB(byte(first[0]), byte(first[1]), byte(first[2]))
	if gradient && !seeThrough {
		sprite := noxrender.ImageHandle(definition.Sprite(int(spriteShape), variation, int(variant)))
		drawWallEdge_480EF0(sprite, x, y, (*[3]uint32)(first), (*[3]uint32)(last), clientDisplayStorageNative.height, left, right, 0)
	} else if setHorizontalSpriteClip_47D380(left, right) {
		if seeThrough {
			render.Data().SetAlphaEnabled(true)
			render.Data().SetAlpha(0x80)
		}
		render.SetInterlacing(Get_nox_client_highResFrontWalls_80820() == 0, int(int8(view.World.Min.Y)))
		sprite := noxrender.ImageHandle(definition.Sprite(int(spriteShape), variation, int(variant)))
		render.DrawImageAt(render.GetBag().AsImage(sprite), image.Pt(int(x), int(y)))
		render.SetInterlacing(false, 0)
		if seeThrough {
			render.Data().SetAlphaEnabled(false)
		}
	}
	render.Data().SetColorMultiplication_4345F0(0)
	wall.SightSegments = 0
	wall.WallFlags &^= 3
	wall.Explored = 1
}

func clientWallClipEndpoints(offset uintptr, x, y int32) (image.Point, image.Point) {
	p := memmap.PtrT[[4]int32](0x587000, offset)
	return image.Pt(int(x+p[0]), int(y+p[1])), image.Pt(int(x+p[2]), int(y+p[3]))
}

func clientWallClipSegment(from, to image.Point, left, right int32) (int32, int32, bool) {
	l, r, visible := GetClient().ClipWallSegment(from, to, int(left), int(right))
	return int32(l), int32(r), visible
}

func clientWallClipSpan(shape, spriteShape, x, y, screenWidth int32) (left, right, sprite int32, visible bool) {
	offset := 16 * uintptr(shape)
	from, to := clientWallClipEndpoints(85440+offset, x, y)
	switch shape {
	case 7, 9:
		left, right, visible = clientWallClipSegment(from, to, 0, screenWidth)
		if !visible {
			left = int32(to.X)
		}
		secondFrom, secondTo := clientWallClipEndpoints(85504+offset, x, y)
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
		secondFrom, secondTo := clientWallClipEndpoints(85504+offset, x, y)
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

func clientWallLightEndpoints(grid image.Point, shape int32) (from, to image.Point) {
	switch shape {
	case 0, 3:
		from = grid.Add(image.Pt(0, 23))
		to = grid.Add(image.Pt(23, 0))
	case 1, 4:
		from = grid
		to = grid.Add(image.Pt(23, 23))
	case 7:
		from = grid
		to = grid.Add(image.Pt(23, 0))
	case 8:
		from = grid.Add(image.Pt(11, 11))
		to = grid.Sub(image.Pt(23, 23))
	case 10:
		from = grid.Add(image.Pt(0, 23))
		to = grid.Add(image.Pt(11, 12))
	default:
		from = grid.Add(image.Pt(0, 23))
		to = grid.Add(image.Pt(23, 23))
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
	local := AsDrawableP(*memmap.PtrPtr(0x852978, 8))
	if drawable == local || local.HasEnchant(21) {
		return 1
	}
	if drawable.ObjClass&4 != 0 {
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
