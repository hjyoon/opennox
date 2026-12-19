package legacy

import (
	"encoding/binary"
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
)

// Offsets in the original 0x5D4594 region.
const (
	lightningCoreWidthOffset_715BD8              = 1316420
	normalLightningFirstSideColorOffset_715BDC   = 1316424
	normalLightningSecondSideColorOffset_715BE0  = 1316428
	lightningFirstClipBoundOffset_715BE4         = 1316432
	lightningLastClipBoundOffset_715BE6          = 1316434
	lightningSegmentHaloColorOffset_715BEC       = 1316440
	greenBoltSecondSideColorOffset_715BF0        = 1316444
	greenBoltFirstSideColorOffset_715C00         = 1316460
	normalLightningCoreColorOffset_715C04        = 1316464
	energyBoltHaloColorOffset_715C08             = 1316468
	greenBoltHaloColorOffset_715C14              = 1316480
	normalLightningHaloColorOffset_715C1C        = 1316488
	energyBoltCoreColorOffset_715C24             = 1316496
	lightningClipAxisDirectionOffset_715C28      = 1316500
	greenBoltCoreColorOffset_715C2C              = 1316504
	lightningDrawCoreLayerOffset_715C30          = 1316508
	lightningMediumBluePaletteColorOffset_715C34 = 1316512
	lightningPaleBluePaletteColorOffset_715C38   = 1316516
	lightningBlueSparkTypeOffset_715C3C          = 1316520
	lightningYellowSparkTypeOffset_715C40        = 1316524
	lightningGreenSparkTypeOffset_715C44         = 1316528
	lightningLayerModeOffset_715C48              = 1316532
)

// Offsets in the original 0x587000 region.
const (
	lightningFarJitterOffset_5B281C              = 178204
	lightningNearJitterOffset_5B2820             = 178208
	lightningSubdivisionJitterDecayOffset_5B2824 = 178212
)

func lightningPackPoint(p rayPoint) uint32 {
	return uint32(uint16(p.x)) | uint32(uint16(p.y))<<16
}

func lightningUnpackPoint(p uint32) rayPoint {
	return rayPoint{x: int32(int16(p)), y: int32(int16(p >> 16))}
}

func lightningSpan(from, to rayPoint) (dx, dy int32) {
	dx = int32(max(from.x, to.x) - min(from.x, to.x))
	dy = int32(max(from.y, to.y) - min(from.y, to.y))
	return dx, dy
}

func drawLightningSegment(from, to rayPoint) {
	thick := memmap.Uint32(0x5D4594, lightningDrawCoreLayerOffset_715C30) != 0
	var haloColor uint32
	haloRadius, haloBrightness := int32(3), int32(32)
	if thick {
		haloColor = memmap.Uint32(0x5D4594, lightningSegmentHaloColorOffset_715BEC)
		haloRadius = 12
		// GAME.EXE 004BB0AC (PE32 0x0BB0AC) adds 0x30 to AL before widening.
		haloBrightness = int32(memmap.Uint8(0x5D4594, lightningCoreWidthOffset_715BD8) + 48)
	} else {
		haloColor = uint32(legacyWords.lightningLineColor_715C0C)
	}
	setRayHaloColor_434040(haloColor)
	setRayParticleRadius_434080(haloRadius)
	addDrawLinePoints(from, to)
	drawRayHalo_49E4F0(haloBrightness)
	setLineColor_434460(uint32(legacyWords.lightningLineColor_715C0C)) // 004BB136 reloads the center ink.
	addDrawLinePoints(from, to)
	drawPackedLineFromPoints_49E4B0()
	if !thick {
		return
	}

	dx, dy := lightningSpan(from, to)
	for _, side := range [...]int32{1, -1} {
		for i := int32(1); i < int32(memmap.Uint8(0x5D4594, lightningCoreWidthOffset_715BD8)>>1); i++ {
			GetClient().R2().ClearPoints()
			shift := rayPoint{x: 0, y: side * i}
			if dx <= dy {
				shift.x, shift.y = shift.y, 0
			}
			addDrawLinePoints(
				rayPoint{x: to.x + shift.x, y: to.y + shift.y},
				rayPoint{x: from.x + shift.x, y: from.y + shift.y},
			)
			drawPackedLineFromPoints_49E4B0()
		}
	}
}

func drawLightningStep_4BB070(packedStart, packedEnd uint32) int32 {
	legacyWords.lightningSubdivisionDepth_715C20++
	depth := int32(legacyWords.lightningSubdivisionDepth_715C20)
	from, to := lightningUnpackPoint(packedStart), lightningUnpackPoint(packedEnd)
	if legacyWords.lightningSubdivisionDepth_715C20 == legacyWords.lightningSubdivisionLimit_715BF4 {
		drawLightningSegment(from, to)
	} else {
		jitterNumerator, jitterDenominator := int32(1), int32(1)
		decay := int32(memmap.Uint32(0x587000, lightningSubdivisionJitterDecayOffset_5B2824) + 9)
		for i := int32(1); i < depth; i++ {
			jitterNumerator *= 10
			jitterDenominator *= decay
		}
		jitter := int32(legacyWords.lightningMidpointJitter_715C10)
		dx := jitterNumerator * commonRandomIntMinMax(-jitter, jitter) / jitterDenominator
		dy := jitterNumerator * commonRandomIntMinMax(-jitter, jitter) / jitterDenominator
		packedMidpoint := lightningPackPoint(rayPoint{
			x: int32(dx) + ((from.x + to.x) >> 1),
			y: int32(dy) + ((from.y + to.y) >> 1),
		})
		drawLightningStep_4BB070(packedStart, packedMidpoint)
		drawLightningStep_4BB070(packedMidpoint, packedEnd)
	}
	legacyWords.lightningSubdivisionDepth_715C20--
	return int32(legacyWords.lightningSubdivisionDepth_715C20)
}

func lightningConfigureDistance(dx, dy int32) {
	var distance int32
	if squared := dx*dx + dy*dy; squared > 0 {
		distance = int32(math.Sqrt(float64(squared)))
	}
	subdivisionLimit := legacyWords.lightningMaxSubdivisions_5B2828
	farJitter := memmap.Uint32(0x587000, lightningFarJitterOffset_5B281C)
	if distance >= 512 {
		legacyWords.lightningMidpointJitter_715C10 = legacyUint32(farJitter)
		legacyWords.lightningSubdivisionLimit_715BF4 = subdivisionLimit
		return
	}
	nearJitter := memmap.Uint32(0x587000, lightningNearJitterOffset_5B2820)
	legacyWords.lightningMidpointJitter_715C10 = legacyUint32(nearJitter + uint32(distance)*(farJitter-nearJitter)/512)
	switch {
	case distance < 64:
		subdivisionLimit = legacyUint32(max(1, int32(subdivisionLimit)-3))
	case distance < 128:
		subdivisionLimit = legacyUint32(max(1, int32(subdivisionLimit)-2))
	case distance < 256:
		subdivisionLimit = legacyUint32(max(1, int32(subdivisionLimit)-1))
	}
	legacyWords.lightningSubdivisionLimit_715BF4 = subdivisionLimit
}

func drawLightningLayers_4BAE60(from, to *rayPoint, layerMode int32, clipBounds *int16, _ int32, sideLayers, drawCore int32) int32 {
	dx, dy := lightningSpan(*from, *to)
	lightningConfigureDistance(dx, dy)
	*memmap.PtrUint32(0x5D4594, lightningLayerModeOffset_715C48) = uint32(layerMode)
	if layerMode == 1 || layerMode == 3 {
		bounds := unsafe.Slice(clipBounds, 3)
		*memmap.PtrUint16(0x5D4594, lightningFirstClipBoundOffset_715BE4) = uint16(bounds[0])
		*memmap.PtrUint16(0x5D4594, lightningLastClipBoundOffset_715BE6) = uint16(bounds[2])
		var axisDirection int
		if dx <= dy {
			axisDirection = 2 + bool2int(from.y >= to.y)
		} else {
			axisDirection = bool2int(from.x >= to.x)
		}
		*memmap.PtrUint32(0x5D4594, lightningClipAxisDirectionOffset_715C28) = uint32(axisDirection)
	}

	start, end := lightningPackPoint(*from), lightningPackPoint(*to)
	if sideLayers != 0 {
		*memmap.PtrUint32(0x5D4594, lightningDrawCoreLayerOffset_715C30) = 0
		for _, color := range [...]legacyUint32{legacyWords.lightningFirstSideColor_715BFC, legacyWords.lightningSecondSideColor_715BF8} {
			legacyWords.lightningSubdivisionDepth_715C20 = 1
			legacyWords.lightningLineColor_715C0C = color
			drawLightningStep_4BB070(start, end)
		}
	}
	if drawCore != 0 {
		legacyWords.lightningSubdivisionDepth_715C20 = 1
		legacyWords.lightningLineColor_715C0C = legacyWords.lightningCoreColor_715BE8
		*memmap.PtrUint32(0x5D4594, lightningSegmentHaloColorOffset_715BEC) = uint32(legacyWords.lightningCoreHaloColor_715C18)
		*memmap.PtrUint32(0x5D4594, lightningDrawCoreLayerOffset_715C30) = 1
		return drawLightningStep_4BB070(start, end)
	}
	return drawCore
}

type lightningKind uint8

const (
	lightningNormal lightningKind = iota
	lightningEnergy
	lightningGreen
)

func drawLightningRay(vp *noxrender.Viewport, dr *client.Drawable, kind lightningKind) int32 {
	ray := dr.UnionRay()
	if kind == lightningGreen && ray.UsesNetCodes == 0 {
		if ticks := binary.LittleEndian.Uint32(ray.EffectParameter[:]); ticks != 0 {
			ticks--
			binary.LittleEndian.PutUint32(ray.EffectParameter[:], ticks)
			if ticks == 0 {
				GetClient().DeleteDrawable_45A4E0(dr)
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
		legacyWords.lightningSecondSideColor_715BF8 = legacyUint32(memmap.Uint32(0x5D4594, normalLightningSecondSideColorOffset_715BE0))
		legacyWords.lightningCoreColor_715BE8 = legacyUint32(memmap.Uint32(0x5D4594, normalLightningCoreColorOffset_715C04))
		legacyWords.lightningFirstSideColor_715BFC = legacyUint32(memmap.Uint32(0x5D4594, normalLightningFirstSideColorOffset_715BDC))
		legacyWords.lightningCoreHaloColor_715C18 = legacyUint32(memmap.Uint32(0x5D4594, normalLightningHaloColorOffset_715C1C))
		particleOffset = lightningBlueSparkTypeOffset_715C3C
	case lightningEnergy:
		width, sideLayers = byte(2*(int(int8(ray.EffectParameter[0]))+127)), 0
		legacyWords.lightningCoreColor_715BE8 = legacyUint32(memmap.Uint32(0x5D4594, energyBoltCoreColorOffset_715C24))
		legacyWords.lightningCoreHaloColor_715C18 = legacyUint32(memmap.Uint32(0x5D4594, energyBoltHaloColorOffset_715C08))
		particleOffset = lightningYellowSparkTypeOffset_715C40
	case lightningGreen:
		legacyWords.lightningSecondSideColor_715BF8 = legacyUint32(memmap.Uint32(0x5D4594, greenBoltSecondSideColorOffset_715BF0))
		legacyWords.lightningCoreColor_715BE8 = legacyUint32(memmap.Uint32(0x5D4594, greenBoltCoreColorOffset_715C2C))
		legacyWords.lightningFirstSideColor_715BFC = legacyUint32(memmap.Uint32(0x5D4594, greenBoltFirstSideColorOffset_715C00))
		legacyWords.lightningCoreHaloColor_715C18 = legacyUint32(memmap.Uint32(0x5D4594, greenBoltHaloColorOffset_715C14))
		particleOffset = lightningGreenSparkTypeOffset_715C44
	}
	*memmap.PtrUint8(0x5D4594, lightningCoreWidthOffset_715BD8) = width
	drawLightningLayers_4BAE60(&p1, &p2, 2, nil, sideLayers, sideLayers, 1)
	if checkPauseNative413A50() == 0 {
		spawnLightningSparks_4999D0(memmap.Int32(0x5D4594, particleOffset), &from, &to)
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
