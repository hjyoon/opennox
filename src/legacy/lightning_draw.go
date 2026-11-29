package legacy

import (
	"encoding/binary"
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
)

func lightningPackPoint(p rayPoint) uint32 {
	return uint32(uint16(p.field_0)) | uint32(uint16(p.field_4))<<16
}

func lightningUnpackPoint(p uint32) rayPoint {
	return rayPoint{field_0: int32(int16(p)), field_4: int32(int16(p >> 16))}
}

func lightningSpan(from, to rayPoint) (dx, dy int32) {
	dx = int32(max(from.field_0, to.field_0) - min(from.field_0, to.field_0))
	dy = int32(max(from.field_4, to.field_4) - min(from.field_4, to.field_4))
	return dx, dy
}

func drawLightningSegment(from, to rayPoint) {
	color := int32(legacyWords.dword_5d4594_1316472)
	thick := memmap.Uint32(0x5D4594, 1316508) != 0
	halo, intensity, extent := color, int32(3), int32(32)
	if thick {
		halo = memmap.Int32(0x5D4594, 1316440)
		intensity = 12
		extent = int32(memmap.Uint8(0x5D4594, 1316420)) + 48
	}
	setRayHalo(halo)
	setRayIntensity(intensity)
	addDrawLinePoints(from, to)
	drawRayHalo(extent)
	setRayColor(color)
	addDrawLinePoints(from, to)
	drawRayLine()
	if !thick {
		return
	}

	dx, dy := lightningSpan(from, to)
	for _, side := range [...]int32{1, -1} {
		for i := int32(1); i < int32(memmap.Uint8(0x5D4594, 1316420)>>1); i++ {
			GetClient().R2().ClearPoints()
			shift := rayPoint{field_0: 0, field_4: side * i}
			if dx <= dy {
				shift.field_0, shift.field_4 = shift.field_4, 0
			}
			addDrawLinePoints(
				rayPoint{field_0: to.field_0 + shift.field_0, field_4: to.field_4 + shift.field_4},
				rayPoint{field_0: from.field_0 + shift.field_0, field_4: from.field_4 + shift.field_4},
			)
			drawRayLine()
		}
	}
}

func drawLightningStep(start, end uint32) int32 {
	legacyWords.dword_5d4594_1316492++
	depth := int32(legacyWords.dword_5d4594_1316492)
	from, to := lightningUnpackPoint(start), lightningUnpackPoint(end)
	if legacyWords.dword_5d4594_1316492 == legacyWords.dword_5d4594_1316448 {
		drawLightningSegment(from, to)
	} else {
		num, den := int32(1), int32(1)
		decay := int32(memmap.Uint32(0x587000, 178212) + 9)
		for i := int32(1); i < depth; i++ {
			num *= 10
			den *= decay
		}
		jitter := int32(legacyWords.dword_5d4594_1316476)
		dx := num * commonRandomIntMinMax(-jitter, jitter) / den
		dy := num * commonRandomIntMinMax(-jitter, jitter) / den
		mid := lightningPackPoint(rayPoint{
			field_0: int32(dx) + ((from.field_0 + to.field_0) >> 1),
			field_4: int32(dy) + ((from.field_4 + to.field_4) >> 1),
		})
		drawLightningStep(start, mid)
		drawLightningStep(mid, end)
	}
	legacyWords.dword_5d4594_1316492--
	return int32(legacyWords.dword_5d4594_1316492)
}

func lightningConfigureDistance(dx, dy int32) {
	var distance int32
	if squared := dx*dx + dy*dy; squared > 0 {
		distance = int32(math.Sqrt(float64(squared)))
	}
	steps := legacyWords.nox_xxx_lightningSteps_587000_178216
	far := memmap.Uint32(0x587000, 178204)
	if distance >= 512 {
		legacyWords.dword_5d4594_1316476 = legacyUint32(far)
		legacyWords.dword_5d4594_1316448 = steps
		return
	}
	near := memmap.Uint32(0x587000, 178208)
	legacyWords.dword_5d4594_1316476 = legacyUint32(near + uint32(distance)*(far-near)/512)
	switch {
	case distance < 64:
		steps = legacyUint32(max(1, int32(steps)-3))
	case distance < 128:
		steps = legacyUint32(max(1, int32(steps)-2))
	case distance < 256:
		steps = legacyUint32(max(1, int32(steps)-1))
	}
	legacyWords.dword_5d4594_1316448 = steps
}

func drawLightningLayers(from, to *rayPoint, mode int32, bounds *int16, _ int32, sideLayers, core int32) int32 {
	dx, dy := lightningSpan(*from, *to)
	lightningConfigureDistance(dx, dy)
	*memmap.PtrUint32(0x5D4594, 1316532) = uint32(mode)
	if mode == 1 || mode == 3 {
		limit := unsafe.Slice(bounds, 3)
		*memmap.PtrUint16(0x5D4594, 1316432) = uint16(limit[0])
		*memmap.PtrUint16(0x5D4594, 1316434) = uint16(limit[2])
		var axis int
		if dx <= dy {
			axis = 2 + bool2int(from.field_4 >= to.field_4)
		} else {
			axis = bool2int(from.field_0 >= to.field_0)
		}
		*memmap.PtrUint32(0x5D4594, 1316500) = uint32(axis)
	}

	start, end := lightningPackPoint(*from), lightningPackPoint(*to)
	if sideLayers != 0 {
		*memmap.PtrUint32(0x5D4594, 1316508) = 0
		for _, color := range [...]legacyUint32{legacyWords.dword_5d4594_1316456, legacyWords.dword_5d4594_1316452} {
			legacyWords.dword_5d4594_1316492 = 1
			legacyWords.dword_5d4594_1316472 = color
			drawLightningStep(start, end)
		}
	}
	if core != 0 {
		legacyWords.dword_5d4594_1316492 = 1
		legacyWords.dword_5d4594_1316472 = legacyWords.dword_5d4594_1316436
		*memmap.PtrUint32(0x5D4594, 1316440) = uint32(legacyWords.dword_5d4594_1316484)
		*memmap.PtrUint32(0x5D4594, 1316508) = 1
		return drawLightningStep(start, end)
	}
	return core
}

type lightningKind uint8

const (
	lightningNormal lightningKind = iota
	lightningEnergy
	lightningGreen
)

func drawLightningRay(vp *noxrender.Viewport, dr *client.Drawable, kind lightningKind) int32 {
	ray := drawableRayPayload(dr)
	if kind == lightningGreen && ray[0] == 0 {
		if ticks := binary.LittleEndian.Uint32(ray[1:5]); ticks != 0 {
			ticks--
			binary.LittleEndian.PutUint32(ray[1:5], ticks)
			if ticks == 0 {
				GetClient().Nox_xxx_spriteDeleteStatic_45A4E0_drawable(dr)
				return 0
			}
		}
	}
	from, to, ok := drawableRayEndpoints(ray)
	if !ok {
		return 1
	}
	p1, p2 := drawableRayScreen(vp, from), drawableRayScreen(vp, to)
	var particleOffset uintptr
	width, sideLayers := byte(1), int32(1)
	switch kind {
	case lightningNormal:
		legacyWords.dword_5d4594_1316452 = legacyUint32(memmap.Uint32(0x5D4594, 1316428))
		legacyWords.dword_5d4594_1316436 = legacyUint32(memmap.Uint32(0x5D4594, 1316464))
		legacyWords.dword_5d4594_1316456 = legacyUint32(memmap.Uint32(0x5D4594, 1316424))
		legacyWords.dword_5d4594_1316484 = legacyUint32(memmap.Uint32(0x5D4594, 1316488))
		particleOffset = 1316520
	case lightningEnergy:
		width, sideLayers = byte(2*(int(int8(ray[1]))+127)), 0
		legacyWords.dword_5d4594_1316436 = legacyUint32(memmap.Uint32(0x5D4594, 1316496))
		legacyWords.dword_5d4594_1316484 = legacyUint32(memmap.Uint32(0x5D4594, 1316468))
		particleOffset = 1316524
	case lightningGreen:
		legacyWords.dword_5d4594_1316452 = legacyUint32(memmap.Uint32(0x5D4594, 1316444))
		legacyWords.dword_5d4594_1316436 = legacyUint32(memmap.Uint32(0x5D4594, 1316504))
		legacyWords.dword_5d4594_1316456 = legacyUint32(memmap.Uint32(0x5D4594, 1316460))
		legacyWords.dword_5d4594_1316484 = legacyUint32(memmap.Uint32(0x5D4594, 1316480))
		particleOffset = 1316528
	}
	*memmap.PtrUint8(0x5D4594, 1316420) = width
	drawLightningLayers(&p1, &p2, 2, nil, sideLayers, sideLayers, 1)
	if checkPauseNative413A50() == 0 {
		makeLightningParticles(memmap.Int32(0x5D4594, particleOffset), &from, &to)
	}
	return 1
}

func drawNormalLightning(vp *noxrender.Viewport, dr *client.Drawable) int32 {
	return drawLightningRay(vp, dr, lightningNormal)
}

func drawEnergyLightning(vp *noxrender.Viewport, dr *client.Drawable) int32 {
	return drawLightningRay(vp, dr, lightningEnergy)
}

func drawGreenLightning(vp *noxrender.Viewport, dr *client.Drawable) int32 {
	return drawLightningRay(vp, dr, lightningGreen)
}
