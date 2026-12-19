package opennox

import (
	"encoding/binary"
	"image"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
)

type rayOrbTypes struct {
	charm_7482AC     int
	heal_7482B0      int
	drainMana_7482B4 int
}

type rayOrbRuntime struct {
	typeID func(string) int
	random func(int, int) int
	byCode func(uint32) *client.Drawable
	spawn  func(int, image.Point) *client.Drawable
}

func (c *Client) rayOrbRuntime() rayOrbRuntime {
	return rayOrbRuntime{
		typeID: c.Things.IndByID,
		random: c.srv.Rand.Other.Int,
		byCode: c.Objs.ByNetCode32,
		spawn:  c.LoadAndLinkDrawable_45A360,
	}
}

// Heal and Drain Mana both read their cached type again after projecting the
// spawn position.
func updateDrainHealRay4CD450(vp *noxrender.Viewport, dr *client.Drawable, orbName string, typeID *int, runtime rayOrbRuntime) int {
	cachedProjectileType(typeID, orbName, runtime.typeID)
	if pos, destination, ok := rayOrbRoute_4CD150(vp, dr, true, runtime); ok {
		spawnRayOrb_4CD397(*typeID, pos, destination, runtime)
	}
	return 1
}

func (c *Client) updateHealRay4CD450(vp *noxrender.Viewport, dr *client.Drawable) int {
	return updateDrainHealRay4CD450(vp, dr, "HealOrb", &c.projectileTrailTypes.rayOrbs.heal_7482B0, c.rayOrbRuntime())
}

func (c *Client) updateDrainManaRay4CD690(vp *noxrender.Viewport, dr *client.Drawable) int {
	return updateDrainHealRay4CD450(vp, dr, "DrainManaOrb", &c.projectileTrailTypes.rayOrbs.drainMana_7482B4, c.rayOrbRuntime())
}

// Sample the source and destination in the original order. Endpoint object
// IDs and projected coordinates have DWORD width on every host.
func rayOrbRoute_4CD150(vp *noxrender.Viewport, dr *client.Drawable, fromTarget bool, runtime rayOrbRuntime) (image.Point, uint32, bool) {
	if runtime.random(0, 100) >= 50 {
		return image.Point{}, 0, false
	}
	ray := dr.UnionRay()
	var x, y int32
	var destination uint32
	if ray.UsesNetCodes != 0 {
		source := runtime.byCode(binary.LittleEndian.Uint32(ray.SourceEndpoint[:]))
		target := runtime.byCode(binary.LittleEndian.Uint32(ray.TargetEndpoint[:]))
		if source == nil || target == nil {
			return image.Point{}, 0, false
		}
		spawnAt, destinationAt := target, source
		if !fromTarget {
			spawnAt, destinationAt = source, target
		}
		jitterX := int32(runtime.random(-20, 20))
		x = int32(spawnAt.Pos().X) + jitterX
		jitterY := int32(runtime.random(-20, 20))
		y = int32(spawnAt.Pos().Y) + jitterY
		pos := destinationAt.Pos()
		destination = uint32(uint16(pos.X)) | uint32(uint16(pos.Y))<<16
	} else {
		spawnAt, destinationAt := &ray.TargetEndpoint, &ray.SourceEndpoint
		if !fromTarget {
			spawnAt, destinationAt = destinationAt, spawnAt
		}
		jitterX := int32(runtime.random(-20, 20))
		x = int32(binary.LittleEndian.Uint16(spawnAt[:])) + jitterX
		jitterY := int32(runtime.random(-20, 20))
		y = int32(binary.LittleEndian.Uint16(spawnAt[2:])) + jitterY
		destination = binary.LittleEndian.Uint32(destinationAt[:])
	}

	z := int32(int16(dr.Elevation))
	worldX, worldY := int32(vp.World.Min.X), int32(vp.World.Min.Y)
	viewX, viewY := int32(vp.Screen.Min.X), int32(vp.Screen.Min.Y)
	screenX := x + viewX - worldX
	screenY := y + viewY - worldY - z
	if screenX < 0 {
		x = worldX + viewX + 1
	}
	if screenY < 0 {
		y = worldY + viewY - z + 1
	}
	if screenX >= int32(vp.Size.X) {
		x = int32(vp.Screen.Max.X) + worldX - 1
	}
	if screenY >= int32(vp.Size.Y) {
		y = int32(vp.Screen.Max.Y) + worldY - z - 1
	}
	return image.Pt(int(x), int(y)), destination, true
}

func spawnRayOrb_4CD397(typ int, pos image.Point, destination uint32, runtime rayOrbRuntime) {
	drawable := runtime.spawn(typ, pos)
	if drawable == nil {
		return
	}
	speed := uint32(byte(runtime.random(6, 12)))
	orb := drawable.UnionGlowOrb()
	orb.DestinationXY = destination
	orb.TravelSpeedWord = orb.TravelSpeedWord&0x00ffffff | speed<<24
	radius := uint32(byte(runtime.random(3, 10)))
	orb.RadiusAndFade = orb.RadiusAndFade&^0xff | radius
}
