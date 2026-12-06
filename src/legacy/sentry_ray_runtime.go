package legacy

import (
	"image"

	noxcolor "github.com/opennox/libs/color"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
)

const (
	sentryRayGroundColorOffset_716FD0 = 0x716FD0 - 0x5D4594
	sentryRayBeamColorOffset_716FD4   = 0x716FD4 - 0x5D4594
	sentryRayEndpointsOffset_716FD8   = 0x716FD8 - 0x5D4594
	sentryRayEdgeColorOffset_7170D8   = 0x7170D8 - 0x5D4594
	sentryRayEndpointStride           = 8  // GAME.EXE 004C51B8 advances one PE32 record.
	sentryRayQueueCapacity            = 32 // GAME.EXE 004C5025 caps the queue.
)

type sentryRayEndpointsPE32 struct {
	startWorldX uint16 // PE32 +0x00. GAME.EXE 004C5094 reads the unsigned coordinate.
	startWorldY uint16 // PE32 +0x02. GAME.EXE 004C509D.
	endWorldX   uint16 // PE32 +0x04. GAME.EXE 004C50BC.
	endWorldY   uint16 // PE32 +0x06. GAME.EXE 004C50D3.
}

func sentryRayFromWorldPoints(rayStart, rayEnd image.Point) sentryRayEndpointsPE32 {
	return sentryRayEndpointsPE32{
		startWorldX: uint16(rayStart.X), startWorldY: uint16(rayStart.Y),
		endWorldX: uint16(rayEnd.X), endWorldY: uint16(rayEnd.Y),
	}
}

func sentryRaySlot_4C5020(rayIndex int) *sentryRayEndpointsPE32 {
	return memmap.PtrT[sentryRayEndpointsPE32](0x5D4594, uintptr(sentryRayEndpointsOffset_716FD8+sentryRayEndpointStride*rayIndex))
}

// enqueueSentryRay_4C5020 copies a packed ray into the frame's queue.
// GAME.EXE PE32 file offset 0x0C5020.
func enqueueSentryRay_4C5020(ray sentryRayEndpointsPE32) int32 {
	count := int32(legacyAddressableWords.sentryRayCount_7170DC)
	if count < sentryRayQueueCapacity {
		*sentryRaySlot_4C5020(int(count)) = ray
		count++
		legacyAddressableWords.sentryRayCount_7170DC = uint32(count)
	}
	return count
}

func sentryRayCount4C5020() int { return int(int32(legacyAddressableWords.sentryRayCount_7170DC)) }

// ClearSentryRays4C5050 clears the per-frame queue. GAME.EXE PE32 file offset 0x0C5050.
func ClearSentryRays4C5050() { legacyAddressableWords.sentryRayCount_7170DC = 0 }

func sentryRayScreenPosition4C5060(viewport *noxrender.Viewport, ray sentryRayEndpointsPE32) (image.Point, image.Point) {
	screenOffsetX := int32(viewport.Screen.Min.X) - int32(viewport.World.Min.X)
	screenOffsetY := int32(viewport.Screen.Min.Y) - int32(viewport.World.Min.Y)
	rayStart := image.Pt(int(screenOffsetX+int32(ray.startWorldX)), int(screenOffsetY+int32(ray.startWorldY)))
	rayEnd := image.Pt(int(screenOffsetX+int32(ray.endWorldX)), int(screenOffsetY+int32(ray.endWorldY)))
	return rayStart, rayEnd
}

// drawSentryRays4C5060 alternates between visible and hidden parts of each ray
// at the saved sight crossings. GAME.EXE PE32 file offset 0x0C5060.
func drawSentryRays4C5060(viewport *noxrender.Viewport) int32 {
	if *memmap.PtrPtr(0x852978, localPlayerDrawableOffset_852980) == nil || sentryRayCount4C5020() == 0 {
		return 0
	}
	sight := &GetClient().Cli().Sight
	var crossingSequence client.SightCrossingSequence
	for rayIndex := 0; ; rayIndex++ {
		rayStart, rayEnd := sentryRayScreenPosition4C5060(viewport, *sentryRaySlot_4C5020(rayIndex))
		startX, startY := rayStart.X, rayStart.Y
		segmentVisible := sight.SightContainsPoint_4992B0(startX, startY) != 0
		if startX <= 0 || startX >= int(int32(viewport.Size.X))-1 || startY <= 0 || startY >= int(int32(viewport.Size.Y))-1 {
			segmentVisible = false
		}
		crossingCount := sight.FindSightCrossingsInSequence_498C20(&crossingSequence, &rayStart, &rayEnd, 1)
		segmentStart := rayStart
		for crossingIndex := int32(0); crossingIndex < crossingCount; crossingIndex++ {
			crossing := sight.SightCrossingAt_499290(int(crossingIndex))
			segmentEnd := image.Pt(int(int32(crossing.X)), int(int32(crossing.Y)))
			if segmentVisible {
				drawSentryRaySegment4C51D0(segmentStart, segmentEnd)
			}
			segmentStart = segmentEnd
			segmentVisible = !segmentVisible
		}
		if segmentVisible {
			drawSentryRaySegment4C51D0(segmentStart, rayEnd)
		}
		if raysProcessed := rayIndex + 1; raysProcessed >= sentryRayCount4C5020() {
			return int32(raysProcessed)
		}
	}
}

func sentryAbs4C51D0(value int32) int32 {
	if value < 0 {
		return -value
	}
	return value
}

// drawSentryRaySegment4C51D0 draws the ground trace, raised beam, and two
// border strokes. GAME.EXE PE32 file offset 0x0C51D0.
func drawSentryRaySegment4C51D0(segmentStart, segmentEnd image.Point) int32 {
	groundStartX, groundStartY := int32(segmentStart.X), int32(segmentStart.Y)
	deltaX, deltaY := int32(segmentEnd.X)-groundStartX, int32(segmentEnd.Y)-groundStartY
	render := GetClient().R2()
	data := render.Data()
	addScreenPoint := func(screenX, screenY int32) { render.AddPoint(image.Pt(int(screenX), int(screenY))) }
	data.SetColor2(noxcolor.RGBA5551(memmap.Uint32(0x5D4594, sentryRayGroundColorOffset_716FD0)))
	data.SetAlphaEnabled(true)
	addScreenPoint(groundStartX, groundStartY)
	render.AddPointRel(image.Pt(int(deltaX), int(deltaY)))
	render.DrawLineFromPoints(data.Color2())
	data.SetAlphaEnabled(false)

	beamStartY := groundStartY - 22 // GAME.EXE 004C521C raises the visible beam.
	data.SetColor2(noxcolor.RGBA5551(memmap.Uint32(0x5D4594, sentryRayBeamColorOffset_716FD4)))
	addScreenPoint(groundStartX, beamStartY)
	render.AddPointRel(image.Pt(int(deltaX), int(deltaY)))
	render.DrawLineFromPoints(data.Color2())

	data.SetColor2(noxcolor.RGBA5551(memmap.Uint32(0x5D4594, sentryRayEdgeColorOffset_7170D8)))
	borderOffsetX, borderOffsetY := int32(1), int32(0)
	if sentryAbs4C51D0(deltaX) > sentryAbs4C51D0(deltaY) {
		borderOffsetX, borderOffsetY = 0, 1
	}
	addScreenPoint(groundStartX-borderOffsetX, beamStartY-borderOffsetY)
	addScreenPoint(groundStartX+deltaX-borderOffsetX, beamStartY+deltaY-borderOffsetY)
	render.DrawLineFromPoints(data.Color2())
	addScreenPoint(groundStartX+borderOffsetX, beamStartY+borderOffsetY)
	addScreenPoint(groundStartX+deltaX+borderOffsetX, beamStartY+deltaY+borderOffsetY)
	return int32(bool2int(render.DrawLineFromPoints(data.Color2())))
}
