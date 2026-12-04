package legacy

import (
	"image"

	noxcolor "github.com/opennox/libs/color"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
)

const sentryRayEndpointsOffset_716FD8 = 1321540

// Offsets in the original 0x5D4594 region.
const (
	sentryRayGroundColorOffset_716FD0 = 1321532
	sentryRayBeamColorOffset_716FD4   = 1321536
	sentryRayEdgeColorOffset_7170D8   = 1321796
)

func sentryRaySlot4C5020(index int) *[4]uint16 {
	return memmap.PtrT[[4]uint16](0x5D4594, uintptr(sentryRayEndpointsOffset_716FD8+8*index))
}

func addSentryRayNative4C5020(ray [4]uint16) int32 {
	count := int32(legacyAddressableWords.sentryRayCount_7170DC)
	if count < 32 {
		*sentryRaySlot4C5020(int(count)) = ray
		count++
		legacyAddressableWords.sentryRayCount_7170DC = uint32(count)
	}
	return count
}

func sentryRayCount4C5020() int { return int(int32(legacyAddressableWords.sentryRayCount_7170DC)) }

func sentryRayScreenPosition4C5060(vp *noxrender.Viewport, ray [4]uint16) (image.Point, image.Point) {
	x := int32(vp.Screen.Min.X) - int32(vp.World.Min.X)
	y := int32(vp.Screen.Min.Y) - int32(vp.World.Min.Y)
	from := image.Pt(int(x+int32(ray[0])), int(y+int32(ray[1])))
	to := image.Pt(int(x+int32(ray[2])), int(y+int32(ray[3])))
	return from, to
}

func drawSentryRays4C5060(vp *noxrender.Viewport) int32 {
	if *memmap.PtrPtr(0x852978, 8) == nil || sentryRayCount4C5020() == 0 {
		return 0
	}
	sight := &GetClient().Cli().Sight
	for index := 0; ; index++ {
		from, to := sentryRayScreenPosition4C5060(vp, *sentryRaySlot4C5020(index))
		x, y := from.X, from.Y
		visible := sight.SightContainsPoint_4992B0(x, y)
		if x <= 0 || x >= int(int32(vp.Size.X))-1 || y <= 0 || y >= int(int32(vp.Size.Y))-1 {
			visible = 0
		}
		crossings := sight.FindSightCrossings_498C20(&from, &to, 1)
		for i := int32(0); i < crossings; i++ {
			point := sight.SightCrossingAt_499290(int(i))
			next := image.Pt(int(int32(point.X)), int(int32(point.Y)))
			if visible != 0 {
				drawSentryRaySegment4C51D0(from, next)
			}
			from = next
			visible = 1 - visible
		}
		if visible != 0 {
			drawSentryRaySegment4C51D0(from, to)
		}
		if next := index + 1; next >= sentryRayCount4C5020() {
			return int32(next)
		}
	}
}

func sentryAbs4C51D0(value int32) int32 {
	if value < 0 {
		return -value
	}
	return value
}

func drawSentryRaySegment4C51D0(from, to image.Point) int32 {
	x, y := int32(from.X), int32(from.Y)
	dx, dy := int32(to.X)-x, int32(to.Y)-y
	render := GetClient().R2()
	data := render.Data()
	add := func(x, y int32) { render.AddPoint(image.Pt(int(x), int(y))) }
	data.SetColor2(noxcolor.RGBA5551(memmap.Uint32(0x5D4594, sentryRayGroundColorOffset_716FD0)))
	data.SetAlphaEnabled(true)
	add(x, y)
	render.AddPointRel(image.Pt(int(dx), int(dy)))
	render.DrawLineFromPoints(data.Color2())
	data.SetAlphaEnabled(false)

	y -= 22
	data.SetColor2(noxcolor.RGBA5551(memmap.Uint32(0x5D4594, sentryRayBeamColorOffset_716FD4)))
	add(x, y)
	render.AddPointRel(image.Pt(int(dx), int(dy)))
	render.DrawLineFromPoints(data.Color2())

	data.SetColor2(noxcolor.RGBA5551(memmap.Uint32(0x5D4594, sentryRayEdgeColorOffset_7170D8)))
	offsetX, offsetY := int32(1), int32(0)
	if sentryAbs4C51D0(dx) > sentryAbs4C51D0(dy) {
		offsetX, offsetY = 0, 1
	}
	add(x-offsetX, y-offsetY)
	add(x+dx-offsetX, y+dy-offsetY)
	render.DrawLineFromPoints(data.Color2())
	add(x+offsetX, y+offsetY)
	add(x+dx+offsetX, y+dy+offsetY)
	return int32(bool2int(render.DrawLineFromPoints(data.Color2())))
}
