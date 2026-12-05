package legacy

import (
	"image"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
)

func init() {
	client.RegisterDraw("StaticDraw", clientDrawParserIDs.static, 1, wrapDrawParse(parseStaticDraw))
	client.BindDrawGo(clientDrawParserIDs.static, drawStaticThing)
	client.RegisterDraw("StaticRandomDraw", clientDrawParserIDs.staticRandom, 2, wrapDrawParse(parseStaticRandomDraw))
	client.BindDrawGo(clientDrawParserIDs.staticRandom, drawStaticRandomThing)
	client.RegisterDraw("AnimateDraw", clientDrawParserIDs.animate, 3, wrapDrawParse(parseAnimateDraw))
	client.BindDrawGo(clientDrawParserIDs.animate, drawAnimatedThing)
	client.RegisterDraw("ConditionalAnimateDraw", clientDrawParserIDs.conditional, 4, wrapDrawParse(parseConditionalAnimateDraw))
	client.BindDrawGo(clientDrawParserIDs.conditional, drawConditionalThing)
	client.RegisterDraw("SlaveDraw", clientDrawParserIDs.slave, 2, wrapDrawParse(parseSlaveDraw))
	client.BindDrawGo(clientDrawParserIDs.slave, drawStaticRandomThing)
	client.RegisterDraw("DoorDraw", clientDrawParserIDs.door, 2, wrapDrawParse(parseDoorDraw))
	client.BindDrawGo(clientDrawParserIDs.door, drawDoor_4BC9E0)
}

func drawStaticThing(viewport *noxrender.Viewport, drawable *client.Drawable) int32 {
	data := (*staticDrawRecord)(drawable.DrawData)
	if data != nil && (drawable.ObjClass&0x40000 == 0 || drawable.ObjFlags&0x1000000 != 0) {
		drawSpriteWithWorldLight_4C4770(viewport, drawable, data.image)
	}
	return 1
}

func drawStaticRandomThing(viewport *noxrender.Viewport, drawable *client.Drawable) int32 {
	data := (*randomDrawRecord)(drawable.DrawData)
	if data != nil && data.images != nil && drawable.AnimationFrame < uint32(data.count) {
		image := unsafe.Slice(data.images, int(data.count))[drawable.AnimationFrame]
		drawSpriteWithWorldLight_4C4770(viewport, drawable, image)
	}
	return 1
}

func drawAnimatedThing(viewport *noxrender.Viewport, drawable *client.Drawable) int32 {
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
		frame = min(int32((gameFrame()-uint32(drawable.AnimationStartFrame))/delay), count-1)
	case client.AnimOneShotRemove:
		frame = int32((gameFrame() - uint32(drawable.AnimationStartFrame)) / delay)
		if frame >= count {
			GetClient().DeleteDrawable_45A4E0(drawable)
			return 0
		}
	case client.AnimLoop:
		if drawable.ObjFlags&0x1000000 != 0 {
			frame = int32((gameFrame()+uint32(drawable.NetCode32))/delay) % count
		} else if drawable.ObjClass&0x10000000 != 0 {
			if !noxflags.HasGame(noxflags.GameModeCTF) {
				return 1
			}
			frame = int32((gameFrame()+uint32(drawable.NetCode32))/delay) % count
		}
	case client.AnimLoopAndFade:
		GetClient().R2().Data().SetAlphaEnabled(true)
		frame = int32((gameFrame() - uint32(drawable.AnimationStartFrame)) / delay)
		if frame >= 2*count {
			GetClient().DeleteDrawable_45A4E0(drawable)
			return 0
		}
		GetClient().R2().Data().SetAlpha(byte(-56 - 200*frame/(2*count)))
		frame %= count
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
	if kind == client.AnimLoopAndFade {
		GetClient().R2().Data().SetAlphaEnabled(false)
	}
	return 1
}

func drawConditionalThing(viewport *noxrender.Viewport, drawable *client.Drawable) int32 {
	data := (*conditionalDrawRecord)(drawable.DrawData)
	state := 1
	if drawable.ObjFlags&0x1000000 != 0 {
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
		frame = int32((gameFrame()+uint32(drawable.NetCode32))/delay) % count
	case client.AnimRandom:
		frame = commonRandomIntMinMax(0, count-1)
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

func drawDoor_4BC9E0(viewport *noxrender.Viewport, drawable *client.Drawable) int32 {
	frame := drawable.AngleOrIdleState
	if data := (*randomDrawRecord)(drawable.DrawData); data != nil && data.images != nil && frame < data.count {
		img := unsafe.Slice(data.images, int(data.count))[frame]
		drawSpriteWithWorldLight_4C4770(viewport, drawable, img)
	}
	door := drawable.UnionDoor()
	if !noxflags.HasGame(noxflags.GameModeQuest) || door.LockOverlayState != 1 {
		return 1
	}
	if door.SilverLockSEImage == nil {
		door.SilverLockSWImage = Nox_xxx_gLoadImg("DoorLockSilverSW").C()
		door.SilverLockSEImage = Nox_xxx_gLoadImg("DoorLockSilverSE").C()
		door.GoldLockSWImage = Nox_xxx_gLoadImg("DoorLockGoldSW").C()
		door.GoldLockSEImage = Nox_xxx_gLoadImg("DoorLockGoldSE").C()
	}
	pos := image.Pt(int(int32(drawable.PosVec.X)), int(int32(drawable.PosVec.Y)))
	screen := viewport.ToScreenPos(pos)
	x, y := int32(screen.X)-64, int32(screen.Y)-79
	light := GetClient().SampleWorldLight_469920(pos)
	render := GetClient().R2()
	render.Data().SetColorMultiplication_4345F0(1)
	render.SetColorMultAndIntensityRGB(byte(light[0]), byte(light[1]), byte(light[2]))

	// Read the direction and lock type after the object draw and light setup.
	var west bool
	switch drawable.AngleOrIdleState {
	case 0:
		x, y, west = x-15, y-20, true
	case 8:
		x, y = x+15, y-20
	case 16:
		x, y, west = x+8, y+2, true
	default:
		x, y = x-8, y+2
	}
	img := door.GoldLockSEImage
	if west {
		img = door.GoldLockSWImage
	}
	if door.LockKind == 1 {
		img = door.SilverLockSEImage
		if west {
			img = door.SilverLockSWImage
		}
	}
	render.DrawImageAt(render.GetBag().AsImage(img), image.Pt(int(x), int(y)))
	return 1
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
