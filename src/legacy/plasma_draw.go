package legacy

import (
	"encoding/binary"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

// Offsets in the original 0x5D4594 region.
const (
	plasmaLaneColorOffset_7151B8          = 1313828
	plasmaLaneHaloBrightnessOffset_7151C4 = 1313840
	plasmaLaneHaloRadiusOffset_7151C8     = 1313844
	plasmaLanePhaseOffset_7151D4          = 1313856
	plasmaStartTangentXOffset_7151E0      = 1313868
	plasmaStartTangentYOffset_7151E4      = 1313872
	plasmaDirectionXOffset_7151E8         = 1313876
	plasmaDirectionYScratchOffset_7151EC  = 1313880
	plasmaPathPointsOffset_7151F0         = 1313884
	plasmaPathsInitializedOffset_715BC8   = 1316404
	plasmaCyanSparkTypeOffset_715BD4      = 1316416
	plasmaLineColorOffset_715E08          = 1316980
	plasmaHaloColorOffset_715E0C          = 1316984
	plasmaHaloEnabledOffset_715E10        = 1316988
	plasmaHaloRadiusOffset_715E14         = 1316992
	plasmaHaloBrightnessOffset_715E18     = 1316996
)

type plasmaPointMotion struct {
	tangentLength       int32 // PE32 offset 0 within the motion record.
	directionIndex      int32 // PE32 offset 4.
	angularVelocity     int32 // PE32 offset 8.
	angularAcceleration int32 // PE32 offset 12.
	ticksUntilReset     int32 // PE32 offset 16.
}

type plasmaPathPoint struct {
	x, y   int32             // PE32 offsets 0 and 4.
	motion plasmaPointMotion // PE32 offset 8.
}

// The three 30-point lanes occupy 28 bytes per point in the original data blob.
func plasmaPaths() *[3][30]plasmaPathPoint {
	return memmap.PtrT[[3][30]plasmaPathPoint](0x5D4594, plasmaPathPointsOffset_7151F0)
}

func initPlasmaPaths_4BA245() {
	blue := game3EffectColor(40, 180, 255)
	white := game3EffectColor(255, 255, 255)
	*memmap.PtrT[[3]uint32](0x5D4594, plasmaLaneColorOffset_7151B8) = [3]uint32{blue, white, blue}
	*memmap.PtrT[[3]uint8](0x5D4594, plasmaLaneHaloBrightnessOffset_7151C4) = [3]uint8{16, 24, 16}
	*memmap.PtrT[[3]uint32](0x5D4594, plasmaLaneHaloRadiusOffset_7151C8) = [3]uint32{8, 12, 8}
	*memmap.PtrT[[3]float32](0x5D4594, plasmaLanePhaseOffset_7151D4) = [3]float32{}
	paths := plasmaPaths()
	for lane := range paths {
		for index := range paths[lane] {
			paths[lane][index].motion = plasmaPointMotion{}
		}
	}
	*memmap.PtrUint32(0x5D4594, plasmaPathsInitializedOffset_715BC8) = 1
}

func (m *plasmaPointMotion) advance(lane, index int, direction int32) {
	m.directionIndex += m.angularVelocity
	if m.directionIndex >= 256 {
		m.directionIndex -= 256
	} else if m.directionIndex < 0 {
		m.directionIndex += 255
	}
	if index == 0 {
		m.directionIndex = direction
	}
	limit := int32(25)
	if lane == 1 {
		limit = 10
	}
	m.angularVelocity = min(limit, max(-limit, m.angularVelocity+m.angularAcceleration))
	m.ticksUntilReset--
	if m.ticksUntilReset > 0 {
		return
	}
	m.ticksUntilReset = commonRandomIntMinMax(10, 90)
	m.angularAcceleration = commonRandomIntMinMax(4, 8)
	if commonRandomIntMinMax(0, 1) != 0 {
		m.angularAcceleration = -m.angularAcceleration
	}
	if lane == 1 {
		m.tangentLength = commonRandomIntMinMax(40, 50)
	} else {
		m.tangentLength = commonRandomIntMinMax(80, 110)
		if index < 4 && commonRandomIntMinMax(0, 100) > 90 {
			m.tangentLength = commonRandomIntMinMax(150, 200)
			m.ticksUntilReset *= 2
		}
	}
}

func plasmaTangent(angle int32, magnitude float32) plasmaCurvePoint {
	sinCos := memmap.PtrT[[2]float32](0x587000, uintptr(effectDirectionVectorsOffset_5B6658+8*angle))
	return plasmaCurvePoint{
		x: plasmaCurveFloatToInt(magnitude * sinCos[0]),
		y: plasmaCurveFloatToInt(magnitude * sinCos[1]),
	}
}

func drawPlasmaPaths_4BA230(directionIndex, fromX, fromY, toX, toY int32) int32 {
	if memmap.Uint32(0x5D4594, plasmaPathsInitializedOffset_715BC8) == 0 {
		initPlasmaPaths_4BA245()
	}
	preparePlasmaPaths_4BA670(directionIndex, fromX, fromY, toX, toY)
	segmentCount := int(int32(legacyWords.plasmaSegmentCount_715BCC))
	paths := plasmaPaths()
	for lane := range paths {
		for index := 0; index <= segmentCount; index++ {
			paths[lane][index].motion.advance(lane, index, int32(directionIndex))
		}
	}
	colors := memmap.PtrT[[3]uint32](0x5D4594, plasmaLaneColorOffset_7151B8)
	haloRadii := memmap.PtrT[[3]uint32](0x5D4594, plasmaLaneHaloRadiusOffset_7151C8)
	haloBrightness := memmap.PtrT[[3]uint8](0x5D4594, plasmaLaneHaloBrightnessOffset_7151C4)
	for lane := range paths {
		thick := int32(bool2int(lane == 1))
		for index := 0; index < segmentCount; index++ {
			current, next := paths[lane][index], paths[lane][index+1]
			from := plasmaCurvePoint{x: current.x, y: current.y}
			to := plasmaCurvePoint{x: next.x, y: next.y}
			magnitude := float32(current.motion.tangentLength)
			startTangent := plasmaTangent(current.motion.directionIndex, magnitude)
			endTangent := plasmaTangent(next.motion.directionIndex, magnitude)
			setPlasmaLineColor_4BE800(int32(colors[lane]))
			setPlasmaHalo_4BE810(1, int32(colors[lane]), int32(haloRadii[lane]), haloBrightness[lane])
			drawPlasmaCurve_4BEAD0(&from, &to, &startTangent, &endTangent, 8, thick)
		}
	}
	return int32(segmentCount)
}

func storePlasmaSegment_4BA8B0(from, to *plasmaCurvePoint, lane int) byte {
	viewport := GetClient().Viewport()
	sparkType := memmap.PtrUint32(0x5D4594, plasmaCyanSparkTypeOffset_715BD4)
	if *sparkType == 0 {
		*sparkType = uint32(GetClient().Cli().Things.IndByID("CyanSpark"))
	}
	writeIndex := int(legacyWords.plasmaSegmentWriteIndex_715BD0)
	points := &plasmaPaths()[lane]
	points[writeIndex].x, points[writeIndex].y = from.x, from.y
	points[writeIndex+1].x, points[writeIndex+1].y = to.x, to.y
	frame := byte(gameFrame())
	legacyWords.plasmaSegmentWriteIndex_715BD0++
	if byte(gameFrame())&4 == 0 {
		return byte(frame)
	}
	spawnRoll := commonRandomIntMinMax(0, 10)
	if spawnRoll <= 5 {
		return byte(spawnRoll)
	}
	x := to.x + int32(viewport.World.Min.X) - int32(viewport.Screen.Min.X)
	y := to.y + int32(viewport.World.Min.Y) - int32(viewport.Screen.Min.Y)
	return byte(spawnEnergyBoltSparks_499710(x, y, 8, int32(*sparkType)))
}

func drawableRayEndpoints(ray *client.DrawableUnionRay) (from, to rayPoint, ok bool) {
	source := binary.LittleEndian.Uint32(ray.SourceEndpoint[:])
	target := binary.LittleEndian.Uint32(ray.TargetEndpoint[:])
	if ray.UsesNetCodes == 0 {
		return rayPoint{x: int32(uint16(source)), y: int32(source >> 16)},
			rayPoint{x: int32(uint16(target)), y: int32(target >> 16)}, true
	}
	objects := GetClient().Cli().Objs
	src, dst := objects.ByNetCode(uint16(source)), objects.ByNetCode(uint16(target))
	if src == nil || dst == nil {
		return from, to, false
	}
	p1, p2 := src.Pos(), dst.Pos()
	return rayPoint{x: int32(p1.X), y: int32(p1.Y)},
		rayPoint{x: int32(p2.X), y: int32(p2.Y)}, true
}

func drawableRayScreen(vp *noxrender.Viewport, p rayPoint) rayPoint {
	return rayPoint{
		x: int32(vp.Screen.Min.X) + p.x - int32(vp.World.Min.X),
		y: int32(vp.Screen.Min.Y) + p.y - int32(vp.World.Min.Y) - 20,
	}
}

func drawPlasma(vp *noxrender.Viewport, drawable *client.Drawable) int32 {
	ray := drawable.UnionRay()
	from, to, ok := drawableRayEndpoints(ray)
	if !ok {
		return 1
	}
	p1, p2 := drawableRayScreen(vp, from), drawableRayScreen(vp, to)
	direction := int32(ray.EffectParameter[0])
	if ray.UsesNetCodes != 0 {
		mouse := GetClient().GetMousePos()
		direction = int32(server.DirFromVec(types.Pointf{
			X: float32(int32(mouse.X) - p1.x),
			Y: float32(int32(mouse.Y) - p1.y),
		}))
	}
	drawPlasmaPaths_4BA230(direction, p1.x, p1.y, p2.x, p2.y)
	return 1
}

func setPlasmaLineColor_4BE800(color int32) int32 {
	*memmap.PtrUint32(0x5D4594, plasmaLineColorOffset_715E08) = uint32(color)
	return color
}

func setPlasmaHalo_4BE810(enabled, color, radius int32, brightness byte) byte {
	*memmap.PtrUint32(0x5D4594, plasmaHaloEnabledOffset_715E10) = uint32(enabled)
	*memmap.PtrUint32(0x5D4594, plasmaHaloColorOffset_715E0C) = uint32(color)
	*memmap.PtrUint32(0x5D4594, plasmaHaloRadiusOffset_715E14) = uint32(radius)
	*memmap.PtrUint8(0x5D4594, plasmaHaloBrightnessOffset_715E18) = byte(brightness)
	return brightness
}
