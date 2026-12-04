package legacy

import (
	"image"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
)

func DrawShinySpot_4C4F40(vp *noxrender.Viewport, dr *client.Drawable) {
	drawShinySpot_4C4F40(vp, dr)
}

func DrawDrawableTrails_495BB0(dr *client.Drawable, vp *noxrender.Viewport) {
	drawDrawableTrails_495BB0(dr, vp)
}

func drawShinySpot_4C4F40(vp *noxrender.Viewport, dr *client.Drawable) int16 {
	animationCache := memmap.PtrPtr(0x5D4594, 1321524) // GAME.EXE 00716FC8.
	ref := AsImageRefP(*animationCache)
	if ref == nil {
		ref = Nox_xxx_gLoadAnim("ShinySpot")
		*animationCache = ref.C()
	}
	anim := ref.Field24ptr()
	count := uint32(anim.ImagesSz)
	period := 8 * count
	animationTick := gameFrame() + dr.RawNetCode()
	frame := (animationTick % period) >> 1
	if frame < count {
		screen := vp.ToScreenPos(dr.Pos())
		pos := image.Pt(int(int32(screen.X)-64), int(int32(screen.Y)-int32(dr.ZVal2)-int32(dr.Z())-64))
		render := GetClient().R2()
		render.DrawImageAt(render.GetBag().AsImage(anim.Images()[frame]), pos)
	}
	return int16(animationTick / period)
}

func Nox_thing_animate_draw(vp *noxrender.Viewport, dr *client.Drawable) int {
	return int(drawAnimatedThing(vp, dr))
}

func Sub_470DE0() {
	playLowHealthHeartbeat()
}

func Nox_xxx_makeRayLightningParticles_49BDD0(from, to image.Point) {
	first := rayPoint{field_0: int32(from.X), field_4: int32(from.Y)}
	last := rayPoint{field_0: int32(to.X), field_4: int32(to.Y)}
	makeLightningParticles(int32(legacyWords.dword_5d4594_1200776), &first, &last)
}

func Nox_xxx_makeRayPlasmaParticles_49BDD0(to image.Point) {
	spawnEnergyBoltSparks(int32(to.X), int32(to.Y), 10, int32(legacyWords.dword_5d4594_1200776))
}

func Sub_42EBA0() int {
	return int(memmap.Int32(0x5D4594, 754052))
}

func Get_nox_thing_glow_orb_draw() unsafe.Pointer {
	return clientDrawHookIDs.glowOrb
}

func Get_nox_thing_glow_orb_move_draw() unsafe.Pointer {
	return clientDrawHookIDs.glowOrbMove
}

func playLowHealthHeartbeat() int32 {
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
	*memmap.PtrUint32(0x5D4594, 1091960) = interval
	if !InputKeyCheckTimeoutLegacy(4, interval-1) {
		return 0
	}
	volume := 66*(threshold-current)/threshold + 33
	Nox_xxx_clientPlaySoundSpecial_452D80(sound.SoundHeartBeat, int(volume))
	InputSetKeyTimeoutLegacy(4)
	return 4
}

func Nox_xxx_polygonDrawColor_421B80() {
	drawable := AsDrawableP(*memmap.PtrPtr(0x852978, 8))
	if drawable == nil {
		return
	}
	current := GetClient().Viewport().World.Max
	now := [2]int32{int32(current.X), int32(current.Y)}
	previous := *memmap.PtrT[[2]int32](0x5D4594, 811364)
	player := lookupPlayerByNetCode417040(drawable.NetCode32)
	if player == nil {
		return
	}
	if worldWordStorage.next_polygon_index > 1 {
		id := player.LocalPolygonID()
		if id != 0xdeadface && now == previous {
			return
		}
		if polygon := findMapPolygonAt(&now, id, false); polygon != nil {
			if id != polygon.Index {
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
	setRenderLightColor4349C0(ambientMapColor())
}
