package legacy

import (
	"image"
	"unsafe"

	noxcolor "github.com/opennox/libs/color"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type ScreenParticle struct {
	DrawCallback       unsafe.Pointer  // PE32 offset 0.
	PaletteIndex       uint32          // PE32 offset 4.
	GlowColor          uint32          // PE32 offset 8.
	CoreColor          uint32          // PE32 offset 12.
	VelocityXFixed     uint32          // PE32 offset 16. 16.16 fixed point.
	VelocityYFixed     uint32          // PE32 offset 20. 16.16 fixed point.
	PositionXFixed     uint32          // PE32 offset 24. 16.16 fixed point.
	PositionYFixed     uint32          // PE32 offset 28. 16.16 fixed point.
	TrailSpawnFlags    uint32          // PE32 offset 32. The low byte controls secondary sparks.
	VerticalAccelFixed uint32          // PE32 offset 36. 16.16 fixed point.
	RadiusAnimation    [4]byte         // PE32 offsets 40–43. Radius, countdown, resize mode, interval.
	Next               *ScreenParticle // PE32 offset 44.
	Previous           *ScreenParticle // PE32 offset 48.
}

var screenParticles, _ = alloc.New(struct {
	pool_699230              unsafe.Pointer
	head_699234, tail_699238 *ScreenParticle
}{})

func ScreenParticlePool_699230() unsafe.Pointer {
	return screenParticles.pool_699230
}

func SetScreenParticlePool_699230(pool unsafe.Pointer) {
	screenParticles.pool_699230 = pool
}

func SetScreenParticleHead_699234(head unsafe.Pointer) {
	screenParticles.head_699234 = (*ScreenParticle)(head)
}

func SetScreenParticleTail_699238(tail unsafe.Pointer) {
	screenParticles.tail_699238 = (*ScreenParticle)(tail)
}

func DrawScreenParticles_431720(viewport *noxrender.Viewport) { drawScreenParticles_431720(viewport) }

func SpawnScreenParticle_431540(paletteIndex, x, y, velocityX, velocityY, verticalAccel, radiusPixels, resizeInterval, resizeMode, trailSpawnFlags int) {
	createScreenParticle_431540(int32(paletteIndex), int32(x), int32(y), int32(velocityX), int32(velocityY), int32(verticalAccel),
		byte(radiusPixels), byte(resizeInterval), byte(resizeMode), byte(trailSpawnFlags))
}

const (
	screenParticleBlueCoreOffset_699208   = 0x699208 - 0x5D4594
	screenParticleOrangeGlowOffset_69920C = 0x69920C - 0x5D4594
	screenParticleYellowCoreOffset_699210 = 0x699210 - 0x5D4594
	screenParticleVioletGlowOffset_699214 = 0x699214 - 0x5D4594
	screenParticleYellowGlowOffset_699218 = 0x699218 - 0x5D4594
	screenParticleOrangeCoreOffset_69921C = 0x69921C - 0x5D4594
	screenParticleBlueGlowOffset_699220   = 0x699220 - 0x5D4594
	screenParticleGreenGlowOffset_699224  = 0x699224 - 0x5D4594
	screenParticleVioletCoreOffset_699228 = 0x699228 - 0x5D4594
	screenParticleGreenCoreOffset_69922C  = 0x69922C - 0x5D4594
)

// LoadScreenParticlePalette_4313E0 writes the palette in PE32 store order.
// GAME.EXE file offset 0x0313E0.
func LoadScreenParticlePalette_4313E0() {
	for _, slot := range [...]struct {
		offset           uintptr
		red, green, blue byte
	}{
		{screenParticleYellowCoreOffset_699210, 255, 255, 200},
		{screenParticleBlueCoreOffset_699208, 50, 150, 255},
		{screenParticleVioletCoreOffset_699228, 200, 255, 255},
		{screenParticleOrangeCoreOffset_69921C, 255, 200, 100},
		{screenParticleGreenCoreOffset_69922C, 200, 255, 200},
		{screenParticleYellowGlowOffset_699218, 255, 255, 0},
		{screenParticleBlueGlowOffset_699220, 0, 0, 255},
		{screenParticleVioletGlowOffset_699214, 128, 128, 255},
		{screenParticleOrangeGlowOffset_69920C, 255, 128, 64},
		{screenParticleGreenGlowOffset_699224, 0, 255, 0},
	} {
		*memmap.PtrUint32(0x5D4594, slot.offset) = noxcolor.RGB5551Color(slot.red, slot.green, slot.blue).Color32()
	}
}

// The five selectors follow the PE32 jump table at 00431660.
var screenParticlePaletteOffsets = [...]struct{ glow, core uintptr }{
	{screenParticleVioletGlowOffset_699214, screenParticleVioletCoreOffset_699228},
	{screenParticleBlueGlowOffset_699220, screenParticleBlueCoreOffset_699208},
	{screenParticleGreenGlowOffset_699224, screenParticleGreenCoreOffset_69922C},
	{screenParticleYellowGlowOffset_699218, screenParticleYellowCoreOffset_699210},
	{screenParticleOrangeGlowOffset_69920C, screenParticleOrangeCoreOffset_69921C},
}

func createScreenParticle_431540(paletteIndex, x, y, velocityX, velocityY, verticalAccel int32, radiusPixels, resizeInterval, resizeMode, trailSpawnFlags byte) *ScreenParticle {
	pool := alloc.AsClass(screenParticles.pool_699230)
	if pool == nil || paletteIndex < 0 || int(paletteIndex) >= len(screenParticlePaletteOffsets) {
		return nil
	}
	// GAME.EXE 00431565–004315A3 reads both colors before the call at 004315AA.
	palette := screenParticlePaletteOffsets[paletteIndex]
	glowColor := memmap.Uint32(0x5D4594, palette.glow)
	coreColor := memmap.Uint32(0x5D4594, palette.core)
	particle := (*ScreenParticle)(pool.NewObject())
	if particle == nil {
		particle = screenParticles.tail_699238
		if particle == nil {
			return nil
		}
		unlinkScreenParticle_4316C0(particle)
	}
	particle.PaletteIndex = uint32(paletteIndex)
	particle.GlowColor = glowColor
	particle.CoreColor = coreColor
	particle.VelocityXFixed, particle.VelocityYFixed = uint32(velocityX)<<16, uint32(velocityY)<<16
	particle.PositionXFixed, particle.PositionYFixed = uint32(x)<<16, uint32(y)<<16
	particle.TrailSpawnFlags = particle.TrailSpawnFlags&^0xff | uint32(byte(trailSpawnFlags))
	particle.VerticalAccelFixed = uint32(verticalAccel) << 16
	particle.RadiusAnimation = [4]uint8{uint8(radiusPixels), uint8(resizeInterval), uint8(resizeMode), uint8(resizeInterval)}
	particle.DrawCallback = screenParticleDrawIdentity_489700
	linkScreenParticle_431680(particle)
	if particle.VerticalAccelFixed == 0 && particle.RadiusAnimation[1] == 0 {
		particle.RadiusAnimation[1], particle.RadiusAnimation[2], particle.RadiusAnimation[3] = 3, 2, 3
	}
	return particle
}

func linkScreenParticle_431680(particle *ScreenParticle) {
	head := screenParticles.head_699234
	particle.Next, particle.Previous = head, nil
	if head != nil {
		head.Previous = particle
	} else {
		screenParticles.tail_699238 = particle
	}
	screenParticles.head_699234 = particle
}

func unlinkScreenParticle_4316C0(particle *ScreenParticle) {
	next, previous := particle.Next, particle.Previous
	if particle == screenParticles.tail_699238 {
		screenParticles.tail_699238 = previous
	}
	if next != nil {
		next.Previous = previous
	}
	if previous != nil {
		previous.Next = next
	} else {
		screenParticles.head_699234 = next
	}
}

func freeScreenParticle_431700(particle *ScreenParticle) {
	unlinkScreenParticle_4316C0(particle)
	alloc.AsClass(screenParticles.pool_699230).FreeObjectFirst(unsafe.Pointer(particle))
}

func drawScreenParticles_431720(viewport *noxrender.Viewport) {
	if viewport == nil {
		return
	}
	setViewportClipBounds_430B50(int32(viewport.Screen.Min.X), int32(viewport.Screen.Min.Y), int32(viewport.Screen.Max.X), int32(viewport.Screen.Max.Y))
	for particle := screenParticles.head_699234; particle != nil; {
		GetClient().Cli().GUI.ViewportMarginsDirty_973F78 = 1
		// The draw callback can release or recycle the current particle.
		next := particle.Next
		if particle.DrawCallback == screenParticleDrawIdentity_489700 {
			drawScreenParticle_489700(viewport, particle)
		} else {
			callForeignScreenParticle(particle.DrawCallback, viewport, particle)
		}
		particle = next
	}
}

func drawScreenParticle_489700(viewport *noxrender.Viewport, particle *ScreenParticle) int32 {
	x, y := int32(particle.PositionXFixed>>16), int32(particle.PositionYFixed>>16)
	if x <= 0 || y <= 0 || int(x) >= viewport.Size.X || int(y) >= viewport.Size.Y {
		freeScreenParticle_431700(particle)
		return 0
	}
	position := image.Pt(int(x), int(y))
	renderer := GetClient().R2()
	renderer.DrawGlow_4B6720(position, noxcolor.RGBA5551(particle.GlowColor), int(particle.RadiusAnimation[0]), int(int8(particle.RadiusAnimation[0])))
	renderer.Data().SetColor2(noxcolor.RGBA5551(particle.CoreColor))
	renderer.DrawPoint(position, int(particle.RadiusAnimation[0]>>1), renderer.Data().Color2())

	particle.VelocityYFixed += particle.VerticalAccelFixed
	if particle.RadiusAnimation[1] != 0 {
		particle.RadiusAnimation[1]--
		if particle.RadiusAnimation[1] == 0 {
			if particle.RadiusAnimation[2] == 1 {
				particle.RadiusAnimation[0]++
				if particle.RadiusAnimation[0] >= 4 {
					particle.RadiusAnimation[2] = 2
				}
			} else {
				particle.RadiusAnimation[0]--
				if particle.RadiusAnimation[0] == 0 {
					freeScreenParticle_431700(particle)
					return 0
				}
			}
			particle.RadiusAnimation[1] = particle.RadiusAnimation[3]
		}
	}

	if byte(particle.TrailSpawnFlags) == 1 && commonRandomIntMinMax(0, 10) >= 8 {
		resizeInterval := byte(commonRandomIntMinMax(3, 5))
		radiusPixels := byte(commonRandomIntMinMax(2, 3))
		trailOffsetX := int32(commonRandomIntMinMax(-2, 2))
		createScreenParticle_431540(int32(particle.PaletteIndex), x+trailOffsetX, y, 0, 0, 1, radiusPixels, resizeInterval, 2, 2)
	}
	particle.PositionXFixed += particle.VelocityXFixed
	particle.PositionYFixed += particle.VelocityYFixed
	return 1
}
