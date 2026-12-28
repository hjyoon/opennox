package opennox

import (
	"image"
	"image/color"
	"math"
	"unsafe"

	noxcolor "github.com/opennox/libs/color"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/gsync"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
)

const (
	particlefxObjName       = "Particle"
	particleBounces         = 0x02 // PE32 slot +0x38, tested by 004B00B7.
	particleFollowsDrawable = 0x04 // PE32 slot +0x38, set by 004AFB10.
	particleDrawViaDrawable = 0x08 // PE32 0x0AFD82 tests the low byte at slot +0x38.
)

type partFXes struct {
	r        *NoxRender
	emitters [32]particleEmitter
	pool     gsync.Pool[particleFx]
	byHandle map[unsafe.Pointer]*particleFx

	rand struct {
		u16 uint16
		u32 uint32
	}
}

func (pfx *partFXes) particleForHandle(handle unsafe.Pointer) *particleFx {
	if handle == nil {
		return nil
	}
	return pfx.byHandle[handle]
}

type particleFx struct {
	pfx            *partFXes
	handle         unsafe.Pointer
	image          *noxrender.Image    // PE32 +0x00. Sprite image set by 004AFAF0.
	rendPart       *noxrender.Particle // 1, 4
	followDrawable *client.Drawable    // PE32 +0x08. Set by 004AFB10. Follow the drawable's position deltas.
	spriteDrawable *client.Drawable    // PE32 +0x0C. Sprite created for the particle by 004AFE20.
	spriteViewport *noxrender.Viewport // PE32 +0x10. Set by 004AFB40 before drawing the particle's sprite.
	emitter        *particleEmitter    // PE32 +0x14. Backlink stored by 004AFD19.
	colorWord      uint32              // PE32 +0x18. Packed secondary primitive color.
	colorOverride  color.Color         // Explicit Go color supplied by the caller.
	pos            image.Point         // 7, 28
	z              int                 // 9, 36
	ageTicks       int                 // PE32 +0x28. Incremented by the update callbacks.
	delayTicks     int                 // PE32 +0x2C. Movement delay set by 004AFB90.
	ticksLeft      int                 // PE32 +0x30. Remaining lifetime set by 004AFBA0.
	ticksTotal     int                 // PE32 +0x34. Initial lifetime set by 004AFBA0.
	flags          uint32              // 14, 56
	//bufferInd  int                     // 15, 60
	pointSize              int                    // 16, 64
	horizontalOffset       int                    // PE32 +0x44. Horizontal oscillation offset initialized by 004AEFEA.
	horizontalVelocity     int                    // PE32 +0x48. Velocity of the horizontal oscillation.
	horizontalScale        int                    // PE32 +0x4C. Type 1 horizontal spread increases by 256 per update.
	x16                    int                    // PE32 +0x50. Signed 16.16 world X read by 004AFCD0.
	y16                    int                    // PE32 +0x54. Signed 16.16 world Y read by 004AFCD0.
	z16                    int                    // PE32 +0x58. Signed 16.16 elevation read by 004AFCD0.
	velocityX16            int                    // PE32 +0x5C. 16.16 velocity components set by 004AFBB0.
	velocityY16            int                    // PE32 +0x60.
	velocityZ16            int                    // PE32 +0x64.
	velocityScaleX         int                    // PE32 +0x68. Fixed-point velocity multipliers in 004B0020.
	velocityScaleY         int                    // PE32 +0x6C.
	velocityScaleZ         int                    // PE32 +0x70.
	verticalAcceleration16 int                    // PE32 +0x74. Added to the vertical velocity by 004B0020.
	bounceDamping          int                    // PE32 +0x78. Bounce velocity multiplier set by 004AFC60.
	drawFunc               func(*particleFx)      // 31, 124
	updateFunc             func(*particleFx) bool // 32, 128
	//dieFunc    func(*particleFx) // 33, 132
}

func (p *particleFx) C() unsafe.Pointer {
	if p == nil {
		return nil
	}
	if p.handle == nil {
		p.handle = handles.NewPtr()
		p.pfx.byHandle[p.handle] = p
	}
	return p.handle
}

// freeParticleEffectSlot_4AFA40 clears an active slot and its emitter.
// GAME.EXE PE32 file offset 0x0AFA40. Go also clears the drawable link if this slot owns it.
func (p *particleFx) freeParticleEffectSlot_4AFA40() {
	if p == nil {
		return
	}
	if p.emitter != nil {
		p.emitter.emit = nil
	}
	if p.handle != nil {
		if p.spriteDrawable != nil && p.spriteDrawable.ParticleEffectHandle == p.handle {
			p.spriteDrawable.ParticleEffectHandle = nil
		}
		delete(p.pfx.byHandle, p.handle)
	}
	p.pfx.pool.Put(p)
}

// particleEmitter models an original 24-byte slot in the table at 00714748.
// GAME.EXE 004AFCF0 registers a slot and 004AFDC3 starts the emitter sweep.
type particleEmitter struct {
	emit           func(emitter *particleEmitter) bool // PE32 +0x00.
	spawnCountdown int32                               // PE32 +0x04.
	spawnInterval  int32                               // PE32 +0x08.
	spawnAttempts  int32                               // PE32 +0x0C.
	spawnLimit     int32                               // PE32 +0x10.
	controller     *particleFx                         // PE32 +0x14.
}

func (pfx *partFXes) Init(r *NoxRender) {
	pfx.r = r
	pfx.byHandle = make(map[unsafe.Pointer]*particleFx)
	pfx.rand.u16 = 0x1352
	pfx.rand.u32 = 0x13527438
	for i := range pfx.emitters {
		it := &pfx.emitters[i]
		it.emit = nil
		it.spawnCountdown = 0
		it.spawnInterval = 0
		it.spawnAttempts = 0
	}
}

func (pfx *partFXes) registerParticleEmitter_4AFCF0(emit func(emitter *particleEmitter) bool, controller *particleFx, interval, limit int) int {
	for i := range pfx.emitters {
		it := &pfx.emitters[i]
		if it.emit == nil {
			controller.emitter = it
			*it = particleEmitter{
				emit:           emit,
				spawnCountdown: int32(interval),
				spawnInterval:  int32(interval),
				spawnLimit:     int32(limit),
				controller:     controller,
			}
			return 1
		}
	}
	return 0
}

func (pfx *partFXes) Draw() {
	// First-issued handles follow logical slot order; low-slot reuse keeps
	// its handle. Arena Init/Free occur outside this sweep (video lifecycle).
	var first, last unsafe.Pointer
	for handle := range pfx.byHandle {
		if first == nil || uintptr(handle) < uintptr(first) {
			first = handle
		}
		if last == nil || uintptr(handle) > uintptr(last) {
			last = handle
		}
	}
	if first != nil {
		if particleSparseRange4AFD40(first, last, len(pfx.byHandle)) {
			pfx.drawSparseParticles4AFD40(nil)
		} else {
			frontier := handles.FrontierPtr()
			for handle := first; ; handle = unsafe.Add(handle, unsafe.Alignof(uintptr(0))) {
				if p := pfx.byHandle[handle]; p != nil {
					p.drawAndUpdate_4AFD66()
					// 004AFDA3 reloads capacity after callbacks. New tail slots
					// run now; reactivated slots behind the cursor run next frame.
					if current := handles.FrontierPtr(); current != frontier {
						frontier, last = current, current
						if particleSparseRange4AFD40(handle, last, len(pfx.byHandle)) {
							pfx.drawSparseParticles4AFD40(handle)
							break
						}
					}
				}
				if uintptr(handle) >= uintptr(last) {
					break
				}
			}
		}
	}
	pfx.advanceParticleEmitters_4AFDC3()
}

// drawAndUpdate_4AFD66 dispatches in GAME.EXE order (PE32 0x0AFD66).
// A draw callback may replace the current slot's update callback.
func (p *particleFx) drawAndUpdate_4AFD66() {
	if p.flags&particleDrawViaDrawable == 0 && p.drawFunc != nil {
		p.drawFunc(p)
	}
	if p.updateFunc != nil && !p.updateFunc(p) {
		p.freeParticleEffectSlot_4AFA40()
	}
}

// advanceParticleEmitters_4AFDC3 runs after the particle sweep, even if there
// are no active slots. GAME.EXE PE32 0x0AFDC3.
func (pfx *partFXes) advanceParticleEmitters_4AFDC3() {
	for i := range pfx.emitters {
		it := &pfx.emitters[i]
		if it.emit == nil || it.spawnCountdown != 1 {
			continue
		}
		// 004AFDE8 increments a DWORD and 004AFDEF compares it as signed.
		it.spawnAttempts++
		if it.spawnAttempts <= it.spawnLimit && it.emit(it) {
			it.spawnCountdown = it.spawnInterval
			continue
		}
		controller := it.controller
		it.emit = nil
		controller.freeParticleEffectSlot_4AFA40()
		it.controller = nil
	}
}

func (pfx *partFXes) Free() {
	pfx.byHandle = make(map[unsafe.Pointer]*particleFx)
}

func (pfx *partFXes) allocateParticleSlot_4B01B0() *particleFx {
	if pfx.pool.New == nil {
		pfx.pool.New = pfx.particleSlots4B01B0()
	}
	// Drain free's cache, but 004B01BF chooses the lowest inactive slot.
	pfx.pool.Get()
	p := pfx.pool.New()
	p.pfx = pfx
	// 004B0206 marks every allocated slot active, including a fresh one.
	pfx.byHandle[p.C()] = p
	return p
}

func (p *particleFx) setFollowDrawable_4AFB10(dr *client.Drawable) {
	if dr != nil {
		p.flags |= particleFollowsDrawable
		p.followDrawable = dr
	} else {
		p.flags &^= particleFollowsDrawable
		p.followDrawable = nil
	}
}

// followDrawableDisplacement uses the signed DWORD subtraction at 004AF236
// and 004B0066, including when the previous coordinate is below zero.
func (p *particleFx) followDrawableDisplacement() (x, y int32) {
	dr := p.followDrawable
	if p.flags&particleFollowsDrawable == 0 || dr == nil {
		return 0, 0
	}
	pos := dr.Pos()
	return int32(pos.X) - int32(dr.PreviousPositionX), int32(pos.Y) - int32(dr.PreviousPositionY)
}

func (pfx *partFXes) newParticleEffect_4AF990(pos image.Point, z, dur int, cl color.Color) *particleFx {
	p := pfx.allocateParticleSlot_4B01B0()
	if p == nil {
		return nil
	}
	p.image = nil
	p.rendPart = nil
	p.spriteDrawable = nil
	p.spriteViewport = nil
	p.emitter = nil
	p.colorWord = 0
	p.colorOverride = cl
	if cl == nil {
		// 004AF9B8 snapshots the current draw color after allocating a slot.
		p.colorWord = pfx.r.Data().Color2Packed()
	}
	p.pos = pos
	p.z = z
	p.ageTicks = 0
	p.delayTicks = 0
	p.ticksLeft = dur
	p.ticksTotal = dur
	p.flags = 0
	p.pointSize = 0
	p.x16 = int(int32(pos.X) << 16)
	p.y16 = int(int32(pos.Y) << 16)
	p.z16 = int(int32(z) << 16)
	p.velocityX16 = 0
	p.velocityY16 = 0
	p.velocityZ16 = 0
	p.velocityScaleX = 0
	p.velocityScaleY = 0
	p.velocityScaleZ = 0
	p.verticalAcceleration16 = 0
	p.bounceDamping = 0
	p.drawFunc = drawDefaultParticle_4AFEB0
	p.updateFunc = updateDefaultParticle_4B0020
	return p
}

func drawDefaultParticle_4AFEB0(p *particleFx) {
	pos1 := image.Pt(p.x16>>16, (p.y16>>16)-(p.z16>>16))
	pos2 := viewportWorldToScreen_4739A0(pos1)

	r := p.pfx.r
	if p.image != nil {
		r.DrawImageAt(p.image, pos2)
	}
	if p.rendPart != nil {
		p.rendPart.DrawAt(pos2)
	}
	if dr := p.spriteDrawable; dr != nil && p.spriteViewport != nil {
		prev := dr.Pos()
		dr.SetPos(pos1)
		legacy.CallDrawFunc(dr, p.spriteViewport)
		dr.SetPos(prev)
	}
	if p.pointSize == 0 {
		return
	}
	cl, word := p.colorOverride, p.colorWord
	plot := func(at image.Point) { r.DrawPixel(at, cl) }
	if cl == nil {
		r.Data().SetColor2Packed(word) // 004AFF6D
		plot = func(at image.Point) { r.DrawPixelPacked(at, word) }
	}
	switch p.pointSize {
	case 1:
		plot(pos2)
	case 2:
		plot(pos2)
		plot(pos2.Add(image.Pt(1, 0)))
		plot(pos2.Add(image.Pt(0, 1)))
		plot(pos2.Add(image.Pt(1, 1)))
	case 3:
		plot(pos2.Add(image.Pt(1, 0)))
		plot(pos2.Add(image.Pt(0, 1)))
		plot(pos2.Add(image.Pt(1, 1)))
		plot(pos2.Add(image.Pt(2, 1)))
		plot(pos2.Add(image.Pt(1, 2)))
	default:
		if cl != nil {
			r.DrawPointRad(pos2, p.pointSize/2, cl)
		} else {
			r.DrawPointRadPacked(pos2, p.pointSize/2, word)
		}
	}
}

func muldiv(a, b, c int) int {
	// 004B0020 imports Win32 MulDiv, including its signed SAR rounding
	// quirk for denominator INT_MIN. Keep DWORD inputs on native 64-bit.
	x, y, z := int32(a), int32(b), int32(c)
	abs := func(v int32) uint64 {
		if v < 0 {
			return uint64(-int64(v))
		}
		return uint64(v)
	}
	den := abs(z)
	if den == 0 {
		return -1
	}
	half := uint64(uint32(int32(den) >> 1))
	q := (abs(x)*abs(y) + half) / den
	if q > math.MaxInt32 {
		return -1
	}
	result := int(q)
	if x^y^z < 0 {
		result = -result
	}
	return result
}

func updateDefaultParticle_4B0020(p *particleFx) bool {
	ticksLeft := int32(p.ticksLeft)
	if ticksLeft < 0 {
		return false
	}
	p.ageTicks = int(int32(p.ageTicks) + 1)
	dx, dy := p.followDrawableDisplacement()
	x16 := int32(p.x16) + (dx << 16)
	y16 := int32(p.y16) + (dy << 16)
	z16 := int32(p.z16)
	if delay := int32(p.delayTicks); delay != 0 {
		p.delayTicks = int(delay - 1)
		return true
	}
	velocityX16 := int32(p.velocityX16)
	velocityY16 := int32(p.velocityY16)
	velocityZ16 := int32(p.velocityZ16)
	x16 += velocityX16
	y16 += velocityY16
	z16 += velocityZ16
	const fixedPointOne = 1 << 16
	if z16 < 0 {
		if p.flags&particleBounces != 0 {
			z16 -= velocityZ16
			velocityZ16 = -velocityZ16
			if p.bounceDamping != 0 {
				velocityX16 = int32(muldiv(int(velocityX16), p.bounceDamping, fixedPointOne))
				velocityY16 = int32(muldiv(int(velocityY16), p.bounceDamping, fixedPointOne))
				velocityZ16 = int32(muldiv(int(velocityZ16), p.bounceDamping, fixedPointOne))
			}
		} else {
			z16 = 0
			velocityZ16 = 0
		}
	}

	if p.velocityScaleX != 0 {
		velocityX16 = int32(muldiv(int(velocityX16), p.velocityScaleX, fixedPointOne))
	}
	if p.velocityScaleY != 0 {
		velocityY16 = int32(muldiv(int(velocityY16), p.velocityScaleY, fixedPointOne))
	}
	if p.velocityScaleZ != 0 {
		velocityZ16 = int32(muldiv(int(velocityZ16), p.velocityScaleZ, fixedPointOne))
	}
	ticksLeft--
	p.ticksLeft = int(ticksLeft)
	if ticksLeft < 0 {
		return false
	}
	p.x16, p.y16, p.z16 = int(x16), int(y16), int(z16)
	p.velocityX16, p.velocityY16 = int(velocityX16), int(velocityY16)
	p.velocityZ16 = int(int32(p.verticalAcceleration16) + velocityZ16)
	return true
}

func (p *particleFx) setParticleBounce_4AFC60(damping int, enabled bool) {
	if enabled {
		p.flags |= particleBounces
	} else {
		p.flags &^= particleBounces
	}
	p.bounceDamping = damping
}

func (pfx *partFXes) emitYellowTrailParticle_4AF4C0(t *particleEmitter) bool {
	dr := t.controller.followDrawable
	pos := dr.Pos()
	pfx.r.Data().SetColor2Packed(legacy.Get_nox_color_yellow_2589772())
	y := pfx.particleRandInt_48C5E0(pos.Y-2, pos.Y+2)
	x := pfx.particleRandInt_48C5E0(pos.X-2, pos.X+2)
	p := pfx.newParticleEffect_4AF990(image.Pt(x, y), 2, 10, nil)
	if p == nil {
		return false
	}
	p.attachParticleDrawable_4AFE20(particlefxObjName)
	p.rendPart = t.controller.rendPart
	p.pointSize = 1
	p.verticalAcceleration16 = math.MinInt16
	p.setParticleBounce_4AFC60(45875, true)
	p.velocityX16 = int(pfx.particleRandU16_48C610())
	p.velocityY16 = int(pfx.particleRandU16_48C610())
	p.velocityZ16 = int(pfx.particleRandU16_48C610())
	return true
}

func (p *particleFx) attachParticleDrawable_4AFE20(typ string) {
	c := noxClient
	id := c.Things.IndByID(typ)
	dr := c.LoadAndLinkDrawable_45A360(id, image.Pt(p.x16>>16, p.y16>>16))
	if dr != nil {
		p.spriteDrawable = dr
		dr.ParticleEffectHandle = p.C()
		c.Objs.ScheduleDrawableExpiry_49B950(dr, p.ticksTotal)
		c.Objs.LinkEvictableDrawable_45A110(dr)
	}
	p.flags |= particleDrawViaDrawable
}

func drawParticleDrawable_4AFE80(_ *noxrender.Viewport, dr *client.Drawable) int {
	if dr == nil || noxClient == nil || noxClient.r == nil {
		return 1
	}
	p := noxClient.r.partfx.particleForHandle(dr.ParticleEffectHandle)
	if p == nil {
		return 1
	}
	dr.WorldPosition.X = p.x16 >> 16
	dr.WorldPosition.Y = p.y16 >> 16
	if p.drawFunc != nil {
		p.drawFunc(p)
	}
	return 1
}

func (pfx *partFXes) emitFadingParticle_4AF600(t *particleEmitter) bool {
	p := pfx.newParticleEffect_4AF990(image.Point{}, 0, 5, nil)
	if p == nil {
		return false
	}
	p.spriteViewport = t.controller.spriteViewport
	p.setFollowDrawable_4AFB10(t.controller.spriteDrawable)
	p.drawFunc = func(p *particleFx) {
		d := pfx.r.Data()
		d.SetAlphaEnabled(true)
		d.SetAlpha(byte(0xff * p.ticksLeft / p.ticksTotal))
		drawDefaultParticle_4AFEB0(p)
		d.SetAlphaEnabled(false)
	}
	return true
}

// sampleSourcePixels_4AF690 counts the opaque runs, then samples them in row
// order. GAME.EXE reads four DWORDs and skips one byte at PE32 0x0AF6B2–0x0AF6DB.
func (fx *spriteParticleEffect) sampleSourcePixels_4AF690(emit func(image.Point)) {
	const spriteHeaderBytes = 17
	pixels := fx.sourceImage.Pixdata()
	if len(pixels) < spriteHeaderBytes {
		return
	}
	offset, size, _ := fx.sourceImage.Meta()
	if size.X <= 0 || size.Y <= 0 {
		return
	}
	runs := pixels[spriteHeaderBytes:]
	var opaquePixels int32
	if !walkParticleSpriteRuns_4AF6F5(runs, size, func(_, _, count int) {
		opaquePixels += int32(count)
	}) {
		return
	}
	originX, originY := int32(fx.imageOrigin.X)+int32(offset.X), int32(fx.imageOrigin.Y)+int32(offset.Y)
	requested := int32(fx.count)
	accumulator := requested
	walkParticleSpriteRuns_4AF6F5(runs, size, func(x, y, count int) {
		for pixel := range count {
			accumulator += requested
			if accumulator >= opaquePixels {
				accumulator -= opaquePixels
				emit(image.Pt(int(originX+int32(x+pixel)), int(originY+int32(y))))
			}
		}
	})
}

// walkParticleSpriteRuns_4AF6F5 follows the run tables at PE32 0x0AF860 and
// 0x0AF878. Unknown opcodes consume the run length without advancing the
// sample column. A truncated stream stops before any particles are emitted.
func walkParticleSpriteRuns_4AF6F5(runs []byte, size image.Point, visit func(x, y, count int)) bool {
	for y := range size.Y {
		x := 0
		for remaining := size.X; remaining > 0; {
			if len(runs) < 2 {
				return false
			}
			opcode, count := runs[0]&0xF, int(runs[1])
			runs = runs[2:]
			remaining -= count
			var bytesPerPixel int
			switch opcode {
			case 1:
				x += count
			case 4:
				bytesPerPixel = 1
			case 2, 5, 6:
				bytesPerPixel = 2
			}
			if bytesPerPixel != 0 {
				payloadBytes := bytesPerPixel * count
				if len(runs) < payloadBytes {
					return false
				}
				runs = runs[payloadBytes:]
				visit(x, y, count)
				x += count
			}
		}
	}
	return true
}

type spriteParticleEffect struct {
	drawable     *client.Drawable    // PE32 +0x00.
	sourceImage  *noxrender.Image    // PE32 +0x04.
	viewport     *noxrender.Viewport // PE32 +0x08.
	imageOrigin  image.Point         // PE32 +0x0C.
	count        int                 // PE32 +0x14.
	paletteIndex uint16              // PE32 +0x18, widened from the packet WORD.
	limit        int                 // PE32 +0x1C. Lifetime or spawn limit, depending on the effect.
}

// spawnSpriteParticleEffect_492599 follows the seven effect targets in the
// GAME.EXE dispatch table at 00494614.
func (pfx *partFXes) spawnSpriteParticleEffect_492599(code byte, effect spriteParticleEffect) {
	switch code {
	case 0:
		pfx.spawnSampledOrangeGlows_4AEEA0(&effect)
	case 1:
		pfx.spawnRisingWhiteParticles_4AEF80(&effect)
	case 2:
		pfx.spawnWhiteAndYellowParticles_4AF0F0(&effect)
	case 3:
		pfx.spawnConvergingSpriteGlows_4AF2A0(&effect)
	case 4:
		pfx.spawnSampledWhiteParticles_4AF3D0(&effect)
	case 5:
		pfx.startYellowParticleTrail_4AF450(&effect)
	case 6:
		pfx.startFadingParticleTrail_4AF5A0(&effect)
	}
}

func (fx *spriteParticleEffect) loadSourceImage_4AF8C0(bag *noxrender.RenderSprites) {
	fx.sourceImage = bag.AsImage(noxrender.ImageHandle(fx.drawable.LastDrawnImage))
}

// setSourceImagePosition_4AF890 subtracts the anchor bytes at drawable +0x00
// and +0x01 and the signed offsets at +0x68 and +0x6A. GAME.EXE PE32
// file offset 0x0AF890.
func (fx *spriteParticleEffect) setSourceImagePosition_4AF890() {
	dr := fx.drawable
	anchor := dr.ImageAnchorAndBoundsFlag
	anchorX, anchorY := int32(byte(anchor)), int32(byte(anchor>>8))
	pos := dr.Pos()
	fx.imageOrigin = image.Pt(
		int(int32(pos.X)-anchorX),
		int(int32(pos.Y)-anchorY-int32(int16(dr.SpriteZOffset))-int32(dr.Z())),
	)
}

func (pfx *partFXes) particleRandU16_48C610() uint16 {
	state := pfx.rand.u16
	for i := 0; i < 16; i++ {
		// 0048C61E rotates AX; its carry is the original WORD bit 15.
		carry := state >> 15
		state = rotl16(state, 1)
		if carry != 0 {
			state ^= 0xA
		}
	}
	pfx.rand.u16 = state
	return state
}

func (pfx *partFXes) particleRandInt_48C5E0(minimum, maximum int) int {
	state := pfx.rand.u32
	for remaining := 32; remaining != 0; remaining-- {
		// 0048C5EE rotates EAX and tests its original bit 31 carry.
		carry := state >> 31
		state = rotl(state, 1)
		if carry != 0 {
			state ^= 0xA0A
		}
	}
	pfx.rand.u32 = state
	// SUB/MUL/ADD use ABI32 words; the returned EAX is signed int32.
	low := uint32(minimum)
	span := uint32(maximum) - low
	return int(int32(low + uint32((uint64(span)*uint64(state))>>32)))
}

func (pfx *partFXes) spawnSampledOrangeGlows_4AEEA0(fx *spriteParticleEffect) {
	r := pfx.r
	fx.loadSourceImage_4AF8C0(&r.Bag)
	if fx.sourceImage == nil {
		return
	}
	fx.setSourceImagePosition_4AF890()
	fx.sampleSourcePixels_4AF690(func(pt image.Point) {
		r.Data().SetParticleColor_433F10(noxrender.RGB{
			R: 0xFF, G: 0x80, B: 0x20,
		})
		r.Data().SetParticleRadius_434080(pfx.particleRandInt_48C5E0(2, 3))
		rp := r.GetOrCreateParticle_4B0680(0, 0xFF)
		z := pfx.particleRandInt_48C5E0(0, 40)
		dur := pfx.particleRandInt_48C5E0(0, fx.limit)
		p := pfx.newParticleEffect_4AF990(image.Pt(pt.X, pt.Y+z), z, dur, nil)
		if p == nil {
			return
		}
		p.rendPart = rp
		p.setFollowDrawable_4AFB10(fx.drawable)
		p.delayTicks = 50
		p.velocityX16 = int(pfx.particleRandU16_48C610())
		p.verticalAcceleration16 = math.MinInt16
		p.setParticleBounce_4AFC60(45875, true)
	})
}

func particleOffsetAtAngle_4AEDA0(angleIndex, distance int) (offset image.Point) {
	if angleIndex < 0 {
		angleIndex = 0
	} else if angleIndex > 256 {
		angleIndex = 256
	}
	offset.X = (distance * int(memmap.Int32(0x5D4594, legacy.VideoAngleXTableOffset_714324+4*uintptr(angleIndex)))) >> 16
	offset.Y = (distance * int(memmap.Int32(0x5D4594, legacy.VideoAngleYTableOffset_714224+4*uintptr(angleIndex)))) >> 16
	return
}

func (pfx *partFXes) randPoint(minAngle, maxAngle, distance int, origin image.Point) image.Point {
	return particleOffsetAtAngle_4AEDA0(pfx.particleRandInt_48C5E0(minAngle, maxAngle), distance).Add(origin)
}

func (pfx *partFXes) spawnRisingWhiteParticles_4AEF80(fx *spriteParticleEffect) {
	dr := fx.drawable
	pos := dr.Pos()
	pfx.r.Data().SetColor2(nox_color_white_2523948)
	for i := 0; i < fx.count; i++ {
		p := pfx.newParticleEffect_4AF990(pos, 0, 128, nil)
		if p == nil {
			continue
		}
		p.horizontalOffset = pfx.particleRandInt_48C5E0(-256, 256)
		p.horizontalVelocity = 0
		p.horizontalScale = 0
		p.setFollowDrawable_4AFB10(dr)
		p.delayTicks = pfx.particleRandInt_48C5E0(0, 128)
		p.pointSize = 2
		p.velocityY16 = math.MinInt16/2 - int(pfx.particleRandU16_48C610()>>2)
		p.updateFunc = func(fx *particleFx) bool {
			if fx.ticksLeft < 0 {
				return false
			}
			fx.ageTicks++
			if fx.delayTicks != 0 {
				fx.delayTicks--
				return true
			}
			if fx.horizontalOffset >= 0 {
				fx.horizontalVelocity -= 4
			} else {
				fx.horizontalVelocity += 4
			}
			fx.horizontalOffset += fx.horizontalVelocity
			horizontalDisplacement := (fx.horizontalOffset * fx.horizontalScale) >> 2
			fx.horizontalScale += 256
			fx.ticksLeft--
			if fx.ticksLeft < 0 {
				return false
			}
			fx.x16 = (fx.pos.X << 16) + horizontalDisplacement
			fx.y16 += fx.velocityY16
			return true
		}
	}
}

func (pfx *partFXes) spawnWhiteAndYellowParticles_4AF0F0(fx *spriteParticleEffect) {
	fx.loadSourceImage_4AF8C0(&pfx.r.Bag)
	if fx.sourceImage == nil {
		return
	}
	fx.setSourceImagePosition_4AF890()
	off, sz, _ := fx.sourceImage.Meta()
	pos := fx.imageOrigin.Add(off)
	data := pfx.r.Data()
	for remaining := fx.count - 1; remaining >= 0; remaining-- {
		if remaining%2 != 0 {
			data.SetColor2Packed(legacy.Get_nox_color_white_2523948())
		} else {
			data.SetColor2Packed(legacy.Get_nox_color_yellow_2589772())
		}
		y := pos.Y + pfx.particleRandInt_48C5E0(-8, -2)
		x := pfx.particleRandInt_48C5E0(pos.X+sz.X/2, pos.X+sz.X)
		p := pfx.newParticleEffect_4AF990(image.Pt(x, y), 0, fx.limit, nil)
		if p == nil {
			continue
		}
		p.pointSize = 2
		p.setFollowDrawable_4AFB10(fx.drawable)
		p.horizontalOffset = pfx.particleRandInt_48C5E0(-sz.X/2, sz.X/2)
		p.horizontalVelocity = 0
		p.updateFunc = updateOscillatingParticle_4AF200
	}
}

func updateOscillatingParticle_4AF200(p *particleFx) bool {
	ticksLeft := int32(p.ticksLeft)
	if ticksLeft < 0 {
		return false
	}
	p.ageTicks = int(int32(p.ageTicks) + 1)
	if delay := int32(p.delayTicks); delay != 0 {
		p.delayTicks = int(delay - 1)
		return true
	}
	dx, dy := p.followDrawableDisplacement()
	x, y := int32(p.pos.X)+dx, int32(p.pos.Y)+dy
	p.pos = image.Pt(int(x), int(y))
	offset, velocity := int32(p.horizontalOffset), int32(p.horizontalVelocity)
	if offset >= 0 {
		velocity--
	} else {
		velocity++
	}
	offset += velocity
	p.horizontalOffset, p.horizontalVelocity = int(offset), int(velocity)
	ticksLeft--
	p.ticksLeft = int(ticksLeft)
	if ticksLeft < 0 {
		return false
	}
	p.x16 = int((x + offset) << 16)
	p.y16 = int(y << 16)
	return true
}

func (p *particleFx) setVelocityToward_4AFC90(pt image.Point) {
	if p.ticksTotal != 0 {
		p.velocityX16 = ((pt.X - p.pos.X) << 16) / p.ticksTotal
		p.velocityY16 = ((pt.Y - p.pos.Y) << 16) / p.ticksTotal
	}
}

func (pfx *partFXes) spawnConvergingSpriteGlows_4AF2A0(fx *spriteParticleEffect) {
	r := pfx.r
	fx.loadSourceImage_4AF8C0(&r.Bag)
	if fx.sourceImage == nil {
		return
	}
	fx.setSourceImagePosition_4AF890()
	green := noxcolor.RGB5551Color(64, 200, 64)
	blue := noxcolor.RGB5551Color(64, 64, 255)
	fx.sampleSourcePixels_4AF690(func(pt image.Point) {
		cl := green
		if fx.paletteIndex != 0 {
			cl = blue
		}
		c := noxrender.SplitColor(cl)
		r.Data().SetParticleColor_433F10(noxrender.RGB{
			R: int(c.R), G: int(c.G), B: int(c.B),
		})
		r.Data().SetParticleRadius_434080(pfx.particleRandInt_48C5E0(2, 5))
		rp := r.GetOrCreateParticle_4B0680(0, 0xFF)
		pt2 := pfx.randPoint(0, 256, 120, pt)
		p := pfx.newParticleEffect_4AF990(pt2, 0, pfx.particleRandInt_48C5E0(1, fx.limit), nil)
		if p == nil {
			return
		}
		p.attachParticleDrawable_4AFE20(particlefxObjName)
		p.setFollowDrawable_4AFB10(fx.drawable)
		p.rendPart = rp
		p.setVelocityToward_4AFC90(pt)
	})
}

func (pfx *partFXes) spawnSampledWhiteParticles_4AF3D0(fx *spriteParticleEffect) {
	pfx.r.Data().SetColor2(nox_color_white_2523948)
	fx.sampleSourcePixels_4AF690(func(pt image.Point) {
		p := pfx.newParticleEffect_4AF990(pt, 0, pfx.particleRandInt_48C5E0(0, 100), nil)
		p.pointSize = 1
		p.delayTicks = pfx.particleRandInt_48C5E0(0, 64)
		p.velocityY16 = int(pfx.particleRandU16_48C610()) - 6553
	})
}

func (pfx *partFXes) startYellowParticleTrail_4AF450(fx *spriteParticleEffect) {
	r := pfx.r
	r.Data().SetParticleColor_433F10(noxrender.RGB{
		R: 0x32, G: 0x32, B: 0x32,
	})
	r.Data().SetParticleRadius_434080(10)
	rp := r.GetOrCreateParticle_4B0680(0, 0xFF)
	p := pfx.newParticleEffect_4AF990(image.Point{}, 0, math.MaxInt32, nil)
	if p == nil {
		return
	}
	p.setFollowDrawable_4AFB10(fx.drawable)
	p.rendPart = rp
	pfx.registerParticleEmitter_4AFCF0(pfx.emitYellowTrailParticle_4AF4C0, p, 1, fx.limit)
}

func (pfx *partFXes) startFadingParticleTrail_4AF5A0(fx *spriteParticleEffect) {
	p := pfx.newParticleEffect_4AF990(image.Point{}, 0, math.MaxInt32, nil)
	if p == nil {
		return
	}
	p.spriteViewport = fx.viewport
	p.setFollowDrawable_4AFB10(fx.drawable)
	p.drawFunc = nil
	p.updateFunc = nil
	pfx.registerParticleEmitter_4AFCF0(pfx.emitFadingParticle_4AF600, p, 1, 500)
}
