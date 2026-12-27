package noxrender

import (
	"encoding/binary"
	"image"
	"image/color"
	"math"

	noxcolor "github.com/opennox/libs/color"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type renderParticles struct {
	RenderGlow bool
	byOpts     map[particleOpt]*Particle
}

func (r *renderParticles) initParticles() {
	r.RenderGlow = true
	r.byOpts = make(map[particleOpt]*Particle)
}

func (r *renderParticles) Free() {
	for _, it := range r.byOpts {
		it.Free()
	}
}

type particleOpt struct {
	radius          int   // Original prototype PE32 offset 0.
	edgeIntensity   uint8 // Low byte stored as a DWORD at PE32 offset 4.
	centerIntensity uint8 // Low byte stored as a DWORD at PE32 offset 8.
	color           RGB   // Original prototype PE32 offset 48.
}

// Particle represents a particle prototype that can be drawn multiple times at different positions.
type Particle struct {
	r    *NoxRender
	img  *Image
	opt  particleOpt
	data []byte // 16, 64
}

func (p *Particle) Free() {
	alloc.FreeSlice(p.data)
	p.data = nil
	delete(p.r.Part.byOpts, p.opt)
	p.r = nil
	p.img.Free()
}

func (r *NoxRender) GetOrCreateParticle_4B0680(edgeIntensity, centerIntensity int) *Particle {
	radius := int(r.Data().ParticleRadius())
	opt := particleOpt{
		radius:          radius,
		edgeIntensity:   uint8(edgeIntensity),
		centerIntensity: uint8(centerIntensity),
		color:           r.Data().ParticleColor(),
	}
	if p := r.Part.byOpts[opt]; p != nil {
		return p
	}
	p := &Particle{r: r, opt: opt}
	r.Part.byOpts[opt] = p
	p.img = generateParticleSprite_4B0870(p.opt)
	p.data = p.img.raw
	return p
}

// particleChannelGradient_4B08AF computes the edge value and signed row step
// in 16.16, including a falling gradient when the center is darker.
func particleChannelGradient_4B08AF(channel int, edgeIntensity, centerIntensity uint8, radius int32) (edge16, rowStep int32) {
	edge := int32(byte(int32(edgeIntensity) * int32(channel) >> 8))
	center := int32(byte(int32(centerIntensity) * int32(channel) >> 8))
	return edge << 16, ((center - edge) << 16) / radius
}

// generateParticleSprite_4B0870 writes the RGB565 runs consumed by image type 8.
func generateParticleSprite_4B0870(opt particleOpt) *Image {
	radius := opt.radius
	size := 2*(22*radius*(radius+1)/7+6*radius) + imagePixelHeaderSize
	spriteBytes, _ := alloc.Make([]byte{}, size)
	binary.LittleEndian.PutUint32(spriteBytes[0:4], 2*uint32(radius))  // Width.
	binary.LittleEndian.PutUint32(spriteBytes[4:8], 2*uint32(radius))  // Height.
	binary.LittleEndian.PutUint32(spriteBytes[8:12], uint32(-radius))  // X offset.
	binary.LittleEndian.PutUint32(spriteBytes[12:16], uint32(-radius)) // Y offset.
	remaining := spriteBytes[imagePixelHeaderSize:]

	edgeRedFixed, redRowStep := particleChannelGradient_4B08AF(opt.color.R, opt.edgeIntensity, opt.centerIntensity, int32(radius))
	edgeGreenFixed, greenRowStep := particleChannelGradient_4B08AF(opt.color.G, opt.edgeIntensity, opt.centerIntensity, int32(radius))
	edgeBlueFixed, blueRowStep := particleChannelGradient_4B08AF(opt.color.B, opt.edgeIntensity, opt.centerIntensity, int32(radius))
	rowRed := edgeRedFixed
	rowGreen := edgeGreenFixed
	rowBlue := edgeBlueFixed

	for offsetY := -radius; offsetY < radius; offsetY++ {
		halfWidth := int(math.Sqrt(float64(radius*radius - offsetY*offsetY)))
		if halfWidth < radius {
			remaining[0] = imageRunTransparent
			remaining[1] = byte(radius - halfWidth)
			remaining = remaining[2:]
		}
		if halfWidth != 0 {
			remaining[0] = imageRunPackedColorAlt
			remaining[1] = byte(2 * halfWidth)
			remaining = remaining[2:]

			redPixelStep := rowRed / int32(halfWidth)
			greenPixelStep := rowGreen / int32(halfWidth)
			bluePixelStep := rowBlue / int32(halfWidth)

			red := edgeRedFixed
			green := edgeGreenFixed
			blue := edgeBlueFixed
			for offsetX := -halfWidth; offsetX < halfWidth; offsetX++ {
				col := uint16((red>>16&0xFFF8)<<8 | (green>>16&0xFC)<<3 | blue>>19&0x1F)
				binary.LittleEndian.PutUint16(remaining[:2], col)
				remaining = remaining[2:]
				if offsetX >= 0 {
					red -= redPixelStep
					green -= greenPixelStep
					blue -= bluePixelStep
				} else {
					red += redPixelStep
					green += greenPixelStep
					blue += bluePixelStep
				}
			}
		}
		if halfWidth < radius {
			remaining[0] = imageRunTransparent
			remaining[1] = byte(radius - halfWidth)
			remaining = remaining[2:]
		}
		if offsetY >= 0 {
			rowGreen -= greenRowStep
			rowRed -= redRowStep
			rowBlue -= blueRowStep
		} else {
			rowGreen += greenRowStep
			rowRed += redRowStep
			rowBlue += blueRowStep
		}
	}
	return NewRawImage(8, spriteBytes)
}

// DrawAt draws the cached particle sprite, as in GAME.EXE 004B0820.
func (p *Particle) DrawAt(pos image.Point) {
	p.r.DrawImage16(p.img, pos)
}

func (r *NoxRender) DrawGlow_4B6720(pos image.Point, glowColor color.Color, radius int, brightnessStep int) {
	if !r.Part.RenderGlow {
		return
	}
	rgb := SplitColor(noxcolor.ToRGBA5551Color(glowColor))
	r.Data().SetParticleColor_433F10(RGB{R: int(rgb.R), G: int(rgb.G), B: int(rgb.B)})
	r.Data().SetParticleRadius_434080(radius + 4)
	particle := r.GetOrCreateParticle_4B0680(0, int(32*byte(brightnessStep)))
	particle.DrawAt(pos)
}

func (r *NoxRender) DrawGlowLine_49ED80(brightness int) bool {
	renderData := r.Data()
	end, ok := r.LastPoint(false)
	if !ok {
		return false
	}
	start, ok := r.LastPoint(false)
	if !ok {
		return false
	}
	if renderData.IsAlphaEnabled() {
		r.DrawLineAlpha(start, end, r.Data().Color2())
		return true
	}
	if renderData.Clip() && !r.clipLineToPrimitiveBounds_49F990(&start, &end) {
		return true
	}
	dx := end.X - start.X
	dy := end.Y - start.Y

	stepX := 0
	if dx > 0 {
		stepX = +1
	} else if dx < 0 {
		stepX = -1
		dx = -dx
	}

	stepY := 0
	if dy > 0 {
		stepY = +1
	} else if dy < 0 {
		stepY = -1
		dy = -dy
	}

	particle := r.GetOrCreateParticle_4B0680(0, brightness)
	drawSpacing := particle.opt.radius / 4
	if dx <= dy {
		errorTerm := 2*dx - dy
		particle.DrawAt(start)
		stepsSinceDraw := 0
		for i := dy; i > 0; i-- {
			start.Y += stepY
			if errorTerm >= 0 {
				errorTerm += 2 * (dx - dy)
				start.X += stepX
			} else {
				errorTerm += 2 * dx
			}
			stepsSinceDraw++
			if stepsSinceDraw >= drawSpacing {
				particle.DrawAt(start)
				stepsSinceDraw = 0
			}
		}
	} else {
		errorTerm := 2*dy - dx
		particle.DrawAt(start)
		stepsSinceDraw := 0
		for i := dx; i > 0; i-- {
			start.X += stepX
			if errorTerm >= 0 {
				errorTerm += 2 * (dy - dx)
				start.Y += stepY
			} else {
				errorTerm += 2 * dy
			}
			stepsSinceDraw++
			if stepsSinceDraw >= drawSpacing {
				particle.DrawAt(start)
				stepsSinceDraw = 0
			}
		}
	}
	return true
}
