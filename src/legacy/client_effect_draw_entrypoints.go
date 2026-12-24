package legacy

import (
	"image"

	noxcolor "github.com/opennox/libs/color"

	"github.com/opennox/opennox/v1/client"
)

func SpawnBubbleParticle_499F60(typeID int, pos image.Point, z, radius, interval, mode, fade, extra, lifetime int) {
	spawnBubbleParticle(int32(typeID), int32(pos.X), int32(pos.Y), int16(z), byte(radius), byte(interval),
		byte(mode), byte(fade), byte(extra), int32(lifetime))
}

func Nox_xxx_drawEnergyBolt_499710(x, y, z, typeID int) {
	spawnEnergyBoltSparks_499710(int32(x), int32(y), int16(z), int32(typeID))
}

var bubbleParticleTypes = [...]struct {
	name   string
	center [3]byte
}{
	{"RedBubbleParticle", [3]byte{255, 128, 128}},
	{"WhiteBubbleParticle", [3]byte{255, 255, 255}},
	{"LightBlueBubbleParticle", [3]byte{200, 200, 255}},
	{"OrangeBubbleParticle", [3]byte{255, 100, 50}},
	{"GreenBubbleParticle", [3]byte{64, 255, 64}},
	{"VioletBubbleParticle", [3]byte{255, 100, 255}},
	{"LightVioletBubbleParticle", [3]byte{255, 200, 255}},
	{"YellowBubbleParticle", [3]byte{255, 255, 200}},
}

// bubbleParticleTypeIDs_6FD97C is filled lazily when the red bubble ID is zero.
var bubbleParticleTypeIDs_6FD97C [len(bubbleParticleTypes)]uint32

func spawnBubbleParticle(typeID, x, y int32, z int16, radius, interval, mode, fade, extra byte, lifetime int32) {
	if bubbleParticleTypeIDs_6FD97C[0] == 0 {
		for i, entry := range bubbleParticleTypes {
			bubbleParticleTypeIDs_6FD97C[i] = uint32(GetClient().Cli().Things.IndByID(entry.name))
		}
	}
	d := GetClient().LoadAndLinkDrawable_45A360(int(typeID), image.Pt(int(x), int(y)))
	if d == nil {
		return
	}
	d.Elevation = uint16(z)
	light := d.LightColor
	base := noxcolor.RGB5551Color(byte(light.R), byte(light.G), byte(light.B))
	center := bubbleParticleTypes[2].center
	// The native entry reads the type table after allocation.
	for i := range bubbleParticleTypeIDs_6FD97C {
		if i != 2 && bubbleParticleTypeIDs_6FD97C[i] == uint32(typeID) {
			center = bubbleParticleTypes[i].center
			break
		}
	}
	effect := d.UnionBubble()
	effect.GlowColor = base.Color32()
	effect.CenterColor = noxcolor.RGB5551Color(center[0], center[1], center[2]).Color32()
	effect.Radius = radius
	effect.Phase = client.BubbleGrowing
	effect.RadiusTimer, effect.RadiusInterval = interval, interval
	effect.HeightInterval, effect.HeightTimer = fade, extra
	effect.HeightStep = int8(mode)
	objects := &GetClient().Cli().Objs
	objects.LinkOffscreenCleanupDrawable_49BAB0(d)
	objects.ScheduleDrawableExpiry_49B950(d, int(lifetime))
	objects.LinkEvictableDrawable_45A110(d)
}
