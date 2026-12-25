package legacy

import (
	"image"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/server"
)

func DrawShinySpot_4C4F40(viewport *noxrender.Viewport, drawable *client.Drawable) {
	drawShinySpot_4C4F40(viewport, drawable)
}

func DrawDrawableTrails_495BB0(drawable *client.Drawable, viewport *noxrender.Viewport) {
	drawDrawableTrails_495BB0(drawable, viewport)
}

// drawShinySpot_4C4F40 plays a brief shine at the drawable's signed height.
// GAME.EXE PE32 file offset 0x0C4F40.
func drawShinySpot_4C4F40(viewport *noxrender.Viewport, drawable *client.Drawable) int16 {
	const shinySpotAnimationOffset_716FC8 = 0x716FC8 - 0x5D4594
	const shinySpotCenterOffset = 64
	animationCache := memmap.PtrPtr(0x5D4594, shinySpotAnimationOffset_716FC8)
	animationRef := AsImageRefP(*animationCache)
	if animationRef == nil {
		animationRef = Nox_xxx_gLoadAnim("ShinySpot")
		*animationCache = animationRef.C()
	}
	frames := animationRef.Animation().Images()
	frameCount := uint32(len(frames))
	if frameCount == 0 {
		return 0
	}
	period := 8 * frameCount
	animationTick := gameFrame() + drawable.RawNetCode()
	frameIndex := (animationTick % period) >> 1
	if frameIndex < frameCount {
		screen := viewport.ToScreenPos(drawable.Pos())
		spriteDrawOffset := int32(int16(drawable.SpriteZOffset))
		drawPosition := image.Pt(
			int(int32(screen.X)-shinySpotCenterOffset),
			int(int32(screen.Y)-spriteDrawOffset-int32(drawable.Z())-shinySpotCenterOffset),
		)
		render := GetClient().R2()
		render.DrawImageAt(render.GetBag().AsImage(frames[frameIndex]), drawPosition)
	}
	return int16(animationTick / period)
}

func Nox_thing_animate_draw(vp *noxrender.Viewport, dr *client.Drawable) int {
	return int(drawAnimatedSprite_4BBD60(vp, dr))
}

func PlayLowHealthHeartbeat_470DE0() {
	playLowHealthHeartbeat_470DE0()
}

func SpawnPacketLightningSparks_492103(from, to image.Point) {
	first := rayPoint{x: int32(from.X), y: int32(from.Y)}
	last := rayPoint{x: int32(to.X), y: int32(to.Y)}
	spawnLightningSparks_4999D0(int32(legacyWords.blueSparkType_6F981C), &first, &last)
}

func SpawnPacketPlasmaSparks_4920DD(to image.Point) {
	spawnEnergyBoltSparks_499710(int32(to.X), int32(to.Y), 10, int32(legacyWords.blueSparkType_6F981C))
}

func DeferredEscapeRequest_42EBA0() int {
	return int(memmap.Int32(0x5D4594, deferredEscapeRequestOffset_68C718))
}

func Get_nox_thing_glow_orb_draw() unsafe.Pointer {
	return clientDrawHookIDs.glowOrb
}

func Get_nox_thing_glow_orb_move_draw() unsafe.Pointer {
	return clientDrawHookIDs.glowOrbMove
}

func playLowHealthHeartbeat_470DE0() int32 {
	const (
		heartbeatInputSlot             = 4
		heartbeatIntervalOffset_6DEF0C = 1091960 // GAME.EXE 00470E53 stores the interval in frames.
	)
	netcode := clientPlayerNetCode
	health := &clientTubeMeters[0]
	current, maximum := health.current, health.maximum
	if netcode == 0 || current == 0 {
		return int32(netcode)
	}
	threshold := 2 * maximum / 5
	if current >= threshold {
		return int32(maximum) * -858993458
	}
	rate := gameFPS()
	interval := rate/3 + current*((3*rate)>>2)/threshold
	*memmap.PtrUint32(0x5D4594, heartbeatIntervalOffset_6DEF0C) = interval
	if !LegacyInputSlotElapsed_4160F0(heartbeatInputSlot, interval-1) {
		return 0
	}
	volume := 66*(threshold-current)/threshold + 33
	Nox_xxx_clientPlaySoundSpecial_452D80(sound.SoundHeartBeat, int(volume))
	MarkLegacyInputSlotFrame_4160D0(heartbeatInputSlot)
	return heartbeatInputSlot
}

func UpdateCameraPolygonLightingAndAudio_421B80() {
	UpdateCameraPolygonLightingAndAudioInWorld_421B80(nil)
}

func UpdateCameraPolygonLightingAndAudioInWorld_421B80(world *server.Server) {
	localPlayerDrawable := AsDrawableP(*memmap.PtrPtr(0x852978, 8))
	if localPlayerDrawable == nil {
		return
	}
	center := GetClient().Viewport().World.Max
	cameraCenter := [2]int32{int32(center.X), int32(center.Y)}
	previousCameraCenter := *memmap.PtrT[[2]int32](0x5D4594, PreviousCameraCenterXOffset_69A6F8)
	var player *server.Player
	if world != nil {
		player = world.Players.ByNetCode_417040(localPlayerDrawable.NetCode32)
	} else {
		player = lookupPlayerByNetCode417040(localPlayerDrawable.NetCode32)
	}
	if player == nil {
		return
	}
	polygons := mapPolygonsInWorld(world)
	if polygons.recordLimit() > 1 {
		previousPolygonID := player.LocalPolygonID()
		if previousPolygonID != 0xdeadface && cameraCenter == previousCameraCenter {
			return
		}
		if polygon := polygons.findAt(&cameraCenter, previousPolygonID, false); polygon != nil {
			if previousPolygonID != polygon.Index {
				player.SetAudioZone(polygon.AudioZone)
				player.SetLocalPolygonID(polygon.Index)
				GetClient().R2().Data().SetLightColor(noxrender.RGB{
					R: int(polygon.Color[0]), G: int(polygon.Color[1]), B: int(polygon.Color[2]),
				})
			}
			return
		}
	}
	player.SetAudioZone(1)
	player.SetLocalPolygonID(0)
	setRenderLightColor4349C0(ambientMapColorInWorld(world))
}
