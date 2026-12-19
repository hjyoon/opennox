package legacy

import (
	"image"
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/legacycrt"
)

func init() {
	client.RegisterDraw("StaticDraw", clientDrawParserIDs.static, client.DrawDataStatic, wrapDrawParse(parseStaticDraw_44C160))
	client.BindDrawGo(clientDrawParserIDs.static, drawStaticThing)
	client.RegisterDraw("StaticRandomDraw", clientDrawParserIDs.staticRandom, client.DrawDataImageList, wrapDrawParse(parseStaticRandomDraw_44BFD0))
	client.BindDrawGo(clientDrawParserIDs.staticRandom, drawStaticRandomThing)
	client.RegisterDraw("AnimateDraw", clientDrawParserIDs.animate, client.DrawDataAnimated, wrapDrawParse(parseAnimatedDraw_44B390))
	client.BindDrawGo(clientDrawParserIDs.animate, drawAnimatedSprite_4BBD60)
	client.RegisterDraw("ConditionalAnimateDraw", clientDrawParserIDs.conditional, client.DrawDataConditional, wrapDrawParse(parseConditionalDraw_44B560))
	client.BindDrawGo(clientDrawParserIDs.conditional, drawConditionalAnimation_4BC930)
	client.RegisterDraw("SlaveDraw", clientDrawParserIDs.slave, client.DrawDataImageList, wrapDrawParse(parseSlaveDraw_44C120))
	client.BindDrawGo(clientDrawParserIDs.slave, drawStaticRandomThing)
	client.RegisterDraw("DoorDraw", clientDrawParserIDs.door, client.DrawDataImageList, wrapDrawParse(parseDoorDraw_44C0F0))
	client.BindDrawGo(clientDrawParserIDs.door, drawDoor_4BC9E0)
}

// Drawable captions use signed elevation and the low DWORD from GAME.EXE
// 00566DCC, called at 0049A746 for health numbers and 004B9546 for flag names.
func drawableLabelPosition(viewport *noxrender.Viewport, drawable *client.Drawable) image.Point {
	point := viewport.ToScreenPos(drawable.Pos())
	height := legacycrt.TruncateSignedQWORDLow(float64(drawable.ZSizeMax))
	return image.Pt(int(int32(point.X)), int(int32(point.Y)-int32(int16(drawable.Elevation))-height))
}

func drawStaticThing(viewport *noxrender.Viewport, drawable *client.Drawable) int32 {
	data := (*staticDrawRecord)(drawable.DrawData)
	if data != nil && (!drawable.Class().Has(object.ClassReadable) || drawable.Flags().Has(object.FlagEnabled)) {
		drawSpriteWithWorldLight_4C4770(viewport, drawable, data.image)
	}
	return 1
}

func drawStaticRandomThing(viewport *noxrender.Viewport, drawable *client.Drawable) int32 {
	data := (*randomDrawRecord)(drawable.DrawData)
	if sprite, ok := data.frameImage(drawable.AnimationFrame); ok {
		drawSpriteWithWorldLight_4C4770(viewport, drawable, sprite)
	}
	return 1
}

// drawAnimatedSprite_4BBD60 selects the frame for the original AnimateDraw.
// GAME.EXE PE32 file offset 0x0BBD60.
func drawAnimatedSprite_4BBD60(viewport *noxrender.Viewport, drawable *client.Drawable) int32 {
	data := (*animatedDrawRecord)(drawable.DrawData)
	if data == nil || data.images == nil || data.frameCount == 0 {
		return 1
	}

	count := int32(data.frameCount)
	delay := uint32(data.frameDelay) + 1
	kind := client.AnimKind(data.animationKind)
	var frame int32
	switch kind {
	case client.AnimOneShot:
		frame = min(int32((gameFrame()-drawable.AnimationStartFrame)/delay), count-1)
	case client.AnimOneShotRemove:
		frame = int32((gameFrame() - drawable.AnimationStartFrame) / delay)
		if frame >= count {
			GetClient().DeleteDrawable_45A4E0(drawable)
			return 0
		}
	case client.AnimLoop:
		if !drawable.Flags().Has(object.FlagEnabled) {
			if !drawable.Class().Has(object.ClassFlag) {
				break
			}
			if !noxflags.HasGame(noxflags.GameModeCTF) {
				return 1
			}
		}
		frame = wrapLegacyAnimationFrame_4BBDEB(int32((gameFrame()+drawable.NetCode32)/delay), count)
	case client.AnimLoopAndFade:
		GetClient().R2().Data().SetAlphaEnabled(true)
		frame = int32((gameFrame() - drawable.AnimationStartFrame) / delay)
		if frame >= 2*count {
			GetClient().DeleteDrawable_45A4E0(drawable)
			return 0
		}
		GetClient().R2().Data().SetAlpha(byte(-56 - 200*frame/(2*count)))
		frame = wrapLegacyAnimationFrame_4BBDEB(frame, count)
	case client.AnimRandom:
		frame = commonRandomIntMinMax(0, count-1)
	case client.AnimSlave:
		frame = int32(drawable.AnimationFrame)
	default:
		return 1
	}
	if frame >= 0 && frame < count {
		drawLegacyAnimationFrame(viewport, drawable, data.images, count, frame)
	}
	// 004BBE0D reads the animation kind again after the sprite draw.
	if client.AnimKind(data.animationKind) == client.AnimLoopAndFade {
		GetClient().R2().Data().SetAlphaEnabled(false)
	}
	return 1
}

// drawConditionalAnimation_4BC930 selects the enabled or disabled record.
// GAME.EXE PE32 file offset 0x0BC930.
func drawConditionalAnimation_4BC930(viewport *noxrender.Viewport, drawable *client.Drawable) int32 {
	data := (*conditionalDrawRecord)(drawable.DrawData)
	state := 1
	if drawable.Flags().Has(object.FlagEnabled) {
		state = 0
	}
	if data == nil || data.images[state] == nil || data.frameCount[state] == 0 {
		return 0
	}
	count := int32(data.frameCount[state])
	var frame int32
	switch client.AnimKind(data.animationKind[state]) {
	case client.AnimLoop:
		delay := uint32(data.frameDelay[state]) + 1
		frame = wrapLegacyAnimationFrame_4BBDEB(int32((gameFrame()+drawable.NetCode32)/delay), count)
	case client.AnimRandom:
		// 004BC990 passes the frame count as the inclusive upper bound.
		frame = commonRandomIntMinMax(0, count)
	case client.AnimSlave:
		frame = int32(drawable.AnimationFrame)
	default:
		return 0
	}
	if frame < 0 || frame >= count {
		return 0
	}
	drawLegacyAnimationFrame(viewport, drawable, data.images[state], count, frame)
	return 1
}

// Both 004BBDEB and 004BC9B0 compare the DWORD quotient as a signed frame
// before taking the remainder.
func wrapLegacyAnimationFrame_4BBDEB(frame, count int32) int32 {
	if frame >= count {
		return frame % count
	}
	return frame
}

func drawLegacyAnimationFrame(viewport *noxrender.Viewport, drawable *client.Drawable, images *noxrender.ImageHandle, count, frame int32) {
	image := unsafe.Slice(images, int(count))[frame]
	drawSpriteWithWorldLight_4C4770(viewport, drawable, image)
}

func Get_nox_thing_static_draw() unsafe.Pointer {
	return clientDrawParserIDs.static
}

func Get_nox_thing_static_random_draw() unsafe.Pointer {
	return clientDrawParserIDs.staticRandom
}

func Get_nox_thing_animate_draw() unsafe.Pointer {
	return clientDrawParserIDs.animate
}

func Nox_thing_slave_draw(viewport *noxrender.Viewport, drawable *client.Drawable) int {
	return int(drawStaticRandomThing(viewport, drawable))
}
