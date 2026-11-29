package legacy

import (
	"encoding/binary"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

type plasmaPointMotion struct {
	tangent      int32
	angle        int32
	velocity     int32
	acceleration int32
	ticks        int32
}

type plasmaPathPoint struct {
	x, y   int32
	motion plasmaPointMotion
}

// The three 30-point lanes occupy 28 bytes per point in the original data blob.
func plasmaPaths() *[3][30]plasmaPathPoint {
	return memmap.PtrT[[3][30]plasmaPathPoint](0x5D4594, 1313884)
}

func initPlasmaPaths() {
	blue := game3EffectColor(40, 180, 255)
	white := game3EffectColor(255, 255, 255)
	*memmap.PtrT[[3]uint32](0x5D4594, 1313828) = [3]uint32{blue, white, blue}
	*memmap.PtrT[[3]uint8](0x5D4594, 1313840) = [3]uint8{16, 24, 16}
	*memmap.PtrT[[3]uint32](0x5D4594, 1313844) = [3]uint32{8, 12, 8}
	*memmap.PtrT[[3]float32](0x5D4594, 1313856) = [3]float32{}
	paths := plasmaPaths()
	for lane := range paths {
		for index := range paths[lane] {
			paths[lane][index].motion = plasmaPointMotion{}
		}
	}
	*memmap.PtrUint32(0x5D4594, 1316404) = 1
}

func (m *plasmaPointMotion) advance(lane, index int, direction int32) {
	m.angle += m.velocity
	if m.angle >= 256 {
		m.angle -= 256
	} else if m.angle < 0 {
		m.angle += 255
	}
	if index == 0 {
		m.angle = direction
	}
	limit := int32(25)
	if lane == 1 {
		limit = 10
	}
	m.velocity = min(limit, max(-limit, m.velocity+m.acceleration))
	m.ticks--
	if m.ticks > 0 {
		return
	}
	m.ticks = commonRandomIntMinMax(10, 90)
	m.acceleration = commonRandomIntMinMax(4, 8)
	if commonRandomIntMinMax(0, 1) != 0 {
		m.acceleration = -m.acceleration
	}
	if lane == 1 {
		m.tangent = commonRandomIntMinMax(40, 50)
	} else {
		m.tangent = commonRandomIntMinMax(80, 110)
		if index < 4 && commonRandomIntMinMax(0, 100) > 90 {
			m.tangent = commonRandomIntMinMax(150, 200)
			m.ticks *= 2
		}
	}
}

func plasmaTangent(angle int32, magnitude float32) plasmaCurvePoint {
	sinCos := memmap.PtrT[[2]float32](0x587000, uintptr(194136+8*angle))
	return plasmaCurvePoint{
		field_0: plasmaCurveFloatToInt(magnitude * sinCos[0]),
		field_4: plasmaCurveFloatToInt(magnitude * sinCos[1]),
	}
}

func drawPlasmaPaths(direction, fromX, fromY, toX, toY int32) int32 {
	if memmap.Uint32(0x5D4594, 1316404) == 0 {
		initPlasmaPaths()
	}
	preparePlasmaPaths(direction, fromX, fromY, toX, toY)
	count := int(int32(legacyWords.dword_5d4594_1316408))
	paths := plasmaPaths()
	for lane := range paths {
		for index := 0; index <= count; index++ {
			paths[lane][index].motion.advance(lane, index, int32(direction))
		}
	}
	colors := memmap.PtrT[[3]uint32](0x5D4594, 1313828)
	intensities := memmap.PtrT[[3]uint32](0x5D4594, 1313844)
	widths := memmap.PtrT[[3]uint8](0x5D4594, 1313840)
	for lane := range paths {
		thick := int32(bool2int(lane == 1))
		for index := 0; index < count; index++ {
			current, next := paths[lane][index], paths[lane][index+1]
			from := plasmaCurvePoint{field_0: current.x, field_4: current.y}
			to := plasmaCurvePoint{field_0: next.x, field_4: next.y}
			magnitude := float32(current.motion.tangent)
			startTangent := plasmaTangent(current.motion.angle, magnitude)
			endTangent := plasmaTangent(next.motion.angle, magnitude)
			setPlasmaColor(int32(colors[lane]))
			setPlasmaHalo(1, int32(colors[lane]), int32(intensities[lane]), widths[lane])
			drawPlasmaCurve(&from, &to, &startTangent, &endTangent, 8, thick)
		}
	}
	return int32(count)
}

func plasmaRememberSegment(from, to *plasmaCurvePoint, lane int) byte {
	view := GetClient().Viewport()
	spark := memmap.PtrUint32(0x5D4594, 1316416)
	if *spark == 0 {
		*spark = uint32(GetClient().Cli().Things.IndByID("CyanSpark"))
	}
	index := int(legacyWords.dword_5d4594_1316412)
	points := &plasmaPaths()[lane]
	points[index].x, points[index].y = from.field_0, from.field_4
	points[index+1].x, points[index+1].y = to.field_0, to.field_4
	frame := byte(gameFrame())
	legacyWords.dword_5d4594_1316412++
	if byte(gameFrame())&4 == 0 {
		return byte(frame)
	}
	roll := commonRandomIntMinMax(0, 10)
	if roll <= 5 {
		return byte(roll)
	}
	x := to.field_0 + int32(view.World.Min.X) - int32(view.Screen.Min.X)
	y := to.field_4 + int32(view.World.Min.Y) - int32(view.Screen.Min.Y)
	return byte(spawnEnergyBoltSparks(x, y, 8, int32(*spark)))
}

// The endpoint fields are unaligned inside the native drawable union.
func drawableRayPayload(d *client.Drawable) *[13]byte {
	return (*[13]byte)(drawableEffectBytes(d)[:13])
}

func drawableRayEndpoints(ray *[13]byte) (from, to rayPoint, ok bool) {
	source := binary.LittleEndian.Uint32(ray[5:9])
	target := binary.LittleEndian.Uint32(ray[9:13])
	if ray[0] == 0 {
		return rayPoint{field_0: int32(uint16(source)), field_4: int32(source >> 16)},
			rayPoint{field_0: int32(uint16(target)), field_4: int32(target >> 16)}, true
	}
	objects := GetClient().Cli().Objs
	src, dst := objects.ByNetCode(uint16(source)), objects.ByNetCode(uint16(target))
	if src == nil || dst == nil {
		return from, to, false
	}
	p1, p2 := src.Pos(), dst.Pos()
	return rayPoint{field_0: int32(p1.X), field_4: int32(p1.Y)},
		rayPoint{field_0: int32(p2.X), field_4: int32(p2.Y)}, true
}

func drawableRayScreen(vp *noxrender.Viewport, p rayPoint) rayPoint {
	return rayPoint{
		field_0: int32(vp.Screen.Min.X) + p.field_0 - int32(vp.World.Min.X),
		field_4: int32(vp.Screen.Min.Y) + p.field_4 - int32(vp.World.Min.Y) - 20,
	}
}

func drawPlasma(vp *noxrender.Viewport, drawable *client.Drawable) int32 {
	ray := drawableRayPayload(drawable)
	from, to, ok := drawableRayEndpoints(ray)
	if !ok {
		return 1
	}
	p1, p2 := drawableRayScreen(vp, from), drawableRayScreen(vp, to)
	direction := int32(ray[1])
	if ray[0] != 0 {
		mouse := GetClient().GetMousePos()
		direction = int32(server.DirFromVec(types.Pointf{
			X: float32(int32(mouse.X) - p1.field_0),
			Y: float32(int32(mouse.Y) - p1.field_4),
		}))
	}
	drawPlasmaPaths(direction, p1.field_0, p1.field_4, p2.field_0, p2.field_4)
	return 1
}

func setPlasmaColor(value int32) int32 {
	*memmap.PtrUint32(0x5D4594, 1316980) = uint32(value)
	return value
}

func setPlasmaHalo(a, b, c int32, d byte) byte {
	*memmap.PtrUint32(0x5D4594, 1316988) = uint32(a)
	*memmap.PtrUint32(0x5D4594, 1316984) = uint32(b)
	*memmap.PtrUint32(0x5D4594, 1316992) = uint32(c)
	*memmap.PtrUint8(0x5D4594, 1316996) = byte(d)
	return d
}
