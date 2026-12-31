package noxrender

import (
	"image"
	"image/color"
)

type FadeKey int

const (
	FadeInCinemaKey      = FadeKey(iota) // Original draw callback 0044DE80.
	FadeOutCinemaKey                     // Original draw callback 0044DEE0.
	FadeInScreenKey                      // Original draw callback 0044DD20.
	FadeOutScreenKey                     // Original draw callback 0044DD70.
	FadeClearScreenKey                   // Original draw callback 0044DDC0.
	FadeIncreaseLightKey                 // Original draw callback 0044DDF0.
	FadeDecreaseLightKey                 // Original draw callback 0044DE30.
)

type noxRenderFade struct {
	slots [4]fadeSlot // GAME.EXE 0069F418 stores four entries with a PE32 stride of 0x1C.
}

type fadeFlags int

func (f fadeFlags) Has(mask fadeFlags) bool {
	return f&mask == mask
}
func (f fadeFlags) HasAny(mask fadeFlags) bool {
	return f&mask != 0
}

const (
	fadeActive = fadeFlags(1 << iota)
	fadeKeep
	fadeMenu
)

type fadeSlot struct {
	key             FadeKey   // The original uses the draw callback address as its key.
	flags           fadeFlags // Original PE32 offset 0x00.
	remainingFrames int       // Original PE32 offset 0x04.

	onComplete func()               // Original PE32 offset 0x14.
	drawFrame  func(slot *fadeSlot) // Original PE32 offset 0x18.
}

// FadeReset clears the fade slots as in GAME.EXE 0044D9D0.
func (r *NoxRender) FadeReset() {
	for i := range r.fade.slots {
		r.fade.slots[i].flags = 0
	}
}

// FadeDisable clears the active bit as in GAME.EXE 0044DF70.
func (r *NoxRender) FadeDisable() {
	for i := range r.fade.slots {
		slot := &r.fade.slots[i]
		slot.flags &^= fadeActive
	}
}

// DrawFade updates the requested layer in the order used by GAME.EXE 0044D9F0.
func (r *NoxRender) DrawFade(menuLayer bool) int {
	flags := fadeActive
	if menuLayer {
		flags |= fadeMenu
	}
	const mask = fadeActive | fadeMenu
	for i := range r.fade.slots {
		slot := &r.fade.slots[i]
		if slot.flags&mask != flags {
			continue
		}
		slot.drawFrame(slot)
		if slot.remainingFrames > 0 {
			slot.remainingFrames--
			continue
		}
		if !slot.flags.Has(fadeKeep) {
			slot.flags &= ^flags
			if slot.onComplete != nil {
				slot.onComplete()
			}
		}
	}
	return 0
}

func (r *NoxRender) allocateFadeSlot_44DF50(key FadeKey, durationFrames int, flags fadeFlags) *fadeSlot {
	for i := range r.fade.slots {
		slot := &r.fade.slots[i]
		if !slot.flags.Has(fadeActive) {
			*slot = fadeSlot{
				key:             key,
				remainingFrames: durationFrames,
				flags:           fadeActive | flags,
			}
			return slot
		}
	}
	return nil
}

// StopFade clears the active bit before the completion callback, as at GAME.EXE 0044DF90.
func (r *NoxRender) StopFade(key FadeKey) bool {
	stopped := false
	for i := range r.fade.slots {
		slot := &r.fade.slots[i]
		if slot.flags.Has(fadeActive) && slot.key == key {
			slot.flags &= ^fadeActive
			if slot.onComplete != nil {
				slot.onComplete()
			}
			stopped = true
		}
	}
	return stopped
}

// CheckFade looks up the active fade as in GAME.EXE 0044DFD0.
func (r *NoxRender) CheckFade(key FadeKey) bool {
	for i := range r.fade.slots {
		slot := &r.fade.slots[i]
		if slot.flags.Has(fadeActive) && slot.key == key {
			return true
		}
	}
	return false
}

// FadeInCinema starts the bars from zero using the canvas height percentage
// and signed 16.16 step at GAME.EXE 0044DC40. PE32 file offset 0x04DC40.
func (r *NoxRender) FadeInCinema(heightPercent int32, durationFrames int, barColor color.Color) bool {
	slot := r.allocateFadeSlot_44DF50(FadeInCinemaKey, durationFrames, fadeKeep)
	if slot == nil {
		return false
	}
	targetHeight := cinemaBarHeight_44DC57(r.PixBuffer().Rect.Dy(), heightPercent)
	heightStep := fixedFadeStep_44DC76(targetHeight, durationFrames)
	var barHeight int32
	slot.drawFrame = func(slot *fadeSlot) {
		if slot.remainingFrames != 0 {
			barHeight += heightStep
		}
		r.drawCinemaBars(int(barHeight>>16), barColor)
	}
	return true
}

// FadeOutCinema applies the signed 16.16 step at GAME.EXE 0044DCA0
// and stops the retained incoming bars on its first frame at 0044DEE0.
func (r *NoxRender) FadeOutCinema(heightPercent int32, durationFrames int, barColor color.Color) bool {
	slot := r.allocateFadeSlot_44DF50(FadeOutCinemaKey, durationFrames, 0)
	if slot == nil {
		return false
	}
	initialBarHeight := cinemaBarHeight_44DC57(r.PixBuffer().Rect.Dy(), heightPercent)
	var (
		barHeight     = initialBarHeight
		heightStep    = fixedFadeStep_44DC76(initialBarHeight, durationFrames)
		stoppedFadeIn = false // Original 0044DEE5 reads the one-time flag at PE32 offset 0x10.
	)
	slot.drawFrame = func(_ *fadeSlot) {
		if !stoppedFadeIn {
			r.StopFade(FadeInCinemaKey)
			stoppedFadeIn = true
		}
		barHeight -= heightStep
		r.drawCinemaBars(int(barHeight>>16), barColor)
	}
	return true
}

// cinemaBarHeight_44DC57 applies the signed PE32 percentage before converting
// the result to 16.16. GAME.EXE 0044DCB7 uses the same calculation for fade-out.
func cinemaBarHeight_44DC57(canvasHeight int, heightPercent int32) int32 {
	return (int32(canvasHeight) * heightPercent / 100) << 16
}

// fixedFadeStep_44DC76 divides the maximum 16.16 value with truncation.
// The first frame is also defined for a zero-frame Go request.
func fixedFadeStep_44DC76(maximum int32, durationFrames int) int32 {
	if duration := int32(durationFrames); duration != 0 {
		return maximum / duration
	}
	return 0
}

func (r *NoxRender) drawCinemaBars(barHeight int, barColor color.Color) {
	pix := r.PixBuffer()
	r.DrawRectFilledOpaque(0, 0, pix.Rect.Dx(), barHeight, barColor)
	r.DrawRectFilledOpaque(0, pix.Rect.Dy()-barHeight, pix.Rect.Dx(), barHeight, barColor)
}

// FadeClearScreen schedules the retained fill at GAME.EXE 0044DA60.
// Its draw callback fills the current canvas, as at 0044DDC0.
func (r *NoxRender) FadeClearScreen(menuLayer bool, fillColor color.Color) bool {
	if r.CheckFade(FadeOutScreenKey) {
		return true
	}
	flags := fadeKeep
	if menuLayer {
		flags |= fadeMenu
	}
	slot := r.allocateFadeSlot_44DF50(FadeClearScreenKey, 0, flags)
	if slot == nil {
		return false
	}
	slot.drawFrame = func(_ *fadeSlot) {
		pix := r.PixBuffer()
		r.DrawRectFilledOpaque(0, 0, pix.Rect.Dx(), pix.Rect.Dy(), fillColor)
	}
	return true
}

// FadeInScreen schedules the darkening fade at GAME.EXE 0044DAB0.
func (r *NoxRender) FadeInScreen(durationFrames int, menuLayer bool, onComplete func()) bool {
	r.StopFade(FadeInScreenKey)
	flags := fadeFlags(0)
	if menuLayer {
		flags |= fadeMenu
	}
	slot := r.allocateFadeSlot_44DF50(FadeInScreenKey, durationFrames, flags)
	if slot == nil {
		return false
	}

	slot.onComplete = onComplete
	levelStep := fixedFadeStep_44DC76(0xff<<16, durationFrames)
	var darkenLevel int32
	slot.drawFrame = func(_ *fadeSlot) {
		darkenAmount := byte(darkenLevel >> 16)
		pix := r.PixBuffer()
		r.darkenScreenRect_49D0F0(pix.Rect, int(darkenAmount))
		darkenLevel += levelStep
	}
	return true
}

// FadeOutScreen schedules the fade from black at GAME.EXE 0044DB30.
func (r *NoxRender) FadeOutScreen(durationFrames int, menuLayer bool, onComplete func()) int {
	r.StopFade(FadeOutScreenKey)
	flags := fadeFlags(0)
	if menuLayer {
		flags |= fadeMenu
	}
	slot := r.allocateFadeSlot_44DF50(FadeOutScreenKey, durationFrames, flags)
	if slot == nil {
		return 0
	}
	slot.onComplete = onComplete
	levelStep := fixedFadeStep_44DC76(0xff<<16, durationFrames)
	var fadeProgress int32
	slot.drawFrame = func(_ *fadeSlot) {
		darkenAmount := 0xff - byte(fadeProgress>>16)
		pix := r.PixBuffer()
		r.darkenScreenRect_49D0F0(pix.Rect, int(darkenAmount))
		fadeProgress += levelStep
	}
	r.StopFade(FadeClearScreenKey)
	return 1
}

func (r *NoxRender) ScheduleIncreasingAdditiveScreenFade_44DBA0(frames int, menu bool, done func()) bool {
	return r.scheduleLightFade(FadeIncreaseLightKey, frames, menu, done)
}

func (r *NoxRender) ScheduleDecreasingAdditiveScreenFade_44DBF0(frames int, menu bool, done func()) bool {
	return r.scheduleLightFade(FadeDecreaseLightKey, frames, menu, done)
}

func (r *NoxRender) scheduleLightFade(key FadeKey, frames int, menu bool, done func()) bool {
	var flags fadeFlags
	if menu {
		flags = fadeMenu
	}
	slot := r.allocateFadeSlot_44DF50(key, frames, flags)
	if slot == nil {
		return false
	}
	slot.onComplete = done
	step := fixedFadeStep_44DC76(0xff<<16, frames)
	var progress int32
	slot.drawFrame = func(_ *fadeSlot) {
		// Both callbacks advance before drawing, including the completion frame.
		progress += step
		amount := int(byte(progress >> 16))
		if key == FadeDecreaseLightKey {
			amount = 255 - amount
		}
		r.Data().SetParticleColor_433F10(RGB{R: amount, G: amount, B: amount})
		r.addColorToRectangle_49D050(r.PixBuffer().Rect)
	}
	return true
}

func (r *NoxRender) addColorToRectangle_49D050(bounds image.Rectangle) {
	data := r.Data()
	if data.Clip() {
		bounds = bounds.Intersect(data.ImageClipBounds())
	}
	if bounds.Empty() {
		return
	}
	add := data.ParticleColor()
	pix := r.PixBuffer()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		row := pix.Row(y)
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			i := x - pix.Rect.Min.X
			rgb := SplitColor16(row[i])
			rgb.R += uint16(add.R)
			rgb.G += uint16(add.G)
			rgb.B += uint16(add.B)
			row[i] = rgb.Saturate().Make16()
		}
	}
}

func (r *NoxRender) darkenScreenRect_49D0F0(bounds image.Rectangle, darkenAmount int) {
	data := r.Data()
	if data.Clip() {
		bounds = bounds.Intersect(data.ImageClipBounds())
		if bounds.Empty() {
			return
		}
	}
	pix := r.PixBuffer()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			pixelIndex := pix.PixOffset(x, y)
			rgb := SplitColor16(pix.Pix[pixelIndex])
			redAfterSubtract := uint64(rgb.R) - uint64(darkenAmount)
			greenAfterSubtract := uint64(rgb.G) - uint64(darkenAmount)
			blueAfterSubtract := uint64(rgb.B) - uint64(darkenAmount)
			rgb.R = uint16(^(redAfterSubtract >> 32) & redAfterSubtract)
			rgb.G = uint16(^(greenAfterSubtract >> 32) & greenAfterSubtract)
			rgb.B = uint16(^(blueAfterSubtract >> 32) & blueAfterSubtract)
			pix.Pix[pixelIndex] = rgb.Make16()
		}
	}
}
