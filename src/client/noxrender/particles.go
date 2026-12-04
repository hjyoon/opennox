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
	radius          int // Original prototype PE32 offset 0.
	edgeIntensity   int // Original prototype PE32 offset 4.
	centerIntensity int // Original prototype PE32 offset 8.
	color           RGB // Original prototype PE32 offset 48.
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
		edgeIntensity:   edgeIntensity,
		centerIntensity: centerIntensity,
		color:           r.Data().ParticleColor(),
	}
	if p := r.Part.byOpts[opt]; p != nil {
		return p
	}
	p := &Particle{r: r, opt: opt}
	r.Part.byOpts[opt] = p
	p.img = genParticle(p.opt)
	p.data = p.img.raw
	return p
}

func genParticle(opt particleOpt) *Image {
	radius := opt.radius
	size := 2*(22*radius*(radius+1)/7+6*radius) + 17
	spriteBytes, _ := alloc.Make([]byte{}, size)
	remaining := spriteBytes
	edgeIntensity := opt.edgeIntensity
	centerIntensity := opt.centerIntensity

	binary.LittleEndian.PutUint32(remaining[:4], 2*uint32(radius)) // width
	remaining = remaining[4:]
	binary.LittleEndian.PutUint32(remaining[:4], 2*uint32(radius)) // height
	remaining = remaining[4:]
	binary.LittleEndian.PutUint32(remaining[:4], uint32(-radius)) // X offs
	remaining = remaining[4:]
	binary.LittleEndian.PutUint32(remaining[:4], uint32(-radius)) // Y offs
	remaining = remaining[4:]
	remaining = remaining[1:] // skip

	edgeRed := uint32((edgeIntensity*opt.color.R)&0xffff) >> 8
	edgeGreen := uint32((edgeIntensity*opt.color.G)&0xffff) >> 8
	edgeBlue := uint32((edgeIntensity*opt.color.B)&0xffff) >> 8
	edgeRedFixed := edgeRed << 16
	rowRed := edgeRedFixed
	redRowStep := int((((uint32(centerIntensity*opt.color.R)>>8)&0xFF)-edgeRed)<<16) / radius
	edgeGreenFixed := edgeGreen << 16
	rowGreen := edgeGreenFixed
	greenRowStep := int((((uint32(centerIntensity*opt.color.G)>>8)&0xFF)-edgeGreen)<<16) / radius
	edgeBlueFixed := edgeBlue << 16
	rowBlue := edgeBlueFixed
	blueRowStep := int((((uint32(centerIntensity*opt.color.B)>>8)&0xFF)-edgeBlue)<<16) / radius
	if radius == 0 {
		return NewRawImage(8, spriteBytes)
	}

	for i := 0; i < 2*radius; i++ {
		offsetY := -radius + i
		halfWidth := int(math.Sqrt(float64(radius*radius - offsetY*offsetY)))
		if halfWidth < radius {
			remaining[0] = 1
			remaining[1] = byte(radius - halfWidth)
			remaining = remaining[2:]
		}
		if halfWidth != 0 {
			remaining[0] = 7
			remaining[1] = byte(2 * halfWidth)
			remaining = remaining[2:]

			redPixelStep := rowRed / uint32(halfWidth)
			greenPixelStep := rowGreen / uint32(halfWidth)
			bluePixelStep := rowBlue / uint32(halfWidth)

			red := edgeRedFixed
			green := edgeGreenFixed
			blue := edgeBlueFixed
			for j := 0; j < 2*halfWidth; j++ {
				col := uint16((blue>>19)&0x1F | (8 * ((green>>16)&0xFC | (32 * ((red >> 16) & 0xFFF8)))))
				binary.LittleEndian.PutUint16(remaining[:2], col)
				remaining = remaining[2:]
				if offsetX := -halfWidth + j; offsetX >= 0 {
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
			remaining[0] = 1
			remaining[1] = byte(radius - halfWidth)
			remaining = remaining[2:]
		}
		if offsetY >= 0 {
			rowGreen -= uint32(greenRowStep)
			rowRed -= uint32(redRowStep)
			rowBlue -= uint32(blueRowStep)
		} else {
			rowGreen += uint32(greenRowStep)
			rowRed += uint32(redRowStep)
			rowBlue += uint32(blueRowStep)
		}
	}
	return NewRawImage(8, spriteBytes)
}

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
	if renderData.Clip() && !r.clipToRect2(&start, &end) {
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
