package opennox

import (
	"image"

	"github.com/opennox/opennox/v1/client"
)

// Projectile type indices belong to the client thing table that resolved them.
type projectileTrailTypeCache struct {
	arrow_71514C             int
	weakArrow_715150         int
	fireballSpark_7482A8     int
	manaBomb                 manaBombProjectileTypes
	rayOrbs                  rayOrbTypes
	teleportWakeSpark_7482B8 int
	magic                    magicProjectileTypes
	deathBallSpark_7482D4    int
	deathBallOrb_7482D8      int
}

type projectileTrailRuntime struct {
	typeID   func(string) int
	spawn    func(int, image.Point) *client.Drawable
	activate func(*client.Drawable)
	decay    func(*client.Drawable, int)
	fps      func() uint32
}

func (c *Client) projectileTrailRuntime() projectileTrailRuntime {
	return projectileTrailRuntime{
		typeID:   c.Things.IndByID,
		spawn:    c.LoadAndLinkDrawable_45A360,
		activate: c.Objs.LinkEvictableDrawable_45A110,
		decay:    c.Objs.ScheduleDrawableExpiry_49B950,
		fps:      c.srv.TickRate,
	}
}

func cachedProjectileType(cache *int, name string, lookup func(string) int) int {
	if *cache == 0 {
		*cache = lookup(name)
	}
	return *cache
}

// projectileTrailNeedsSegment_4B7959 uses the low DWORD of the squared
// distance and compares it as signed, as GAME.EXE does at 004B7965.
func projectileTrailNeedsSegment_4B7959(pos image.Point, anchorX, anchorY uint32) bool {
	dx := int32(pos.X) - int32(anchorX)
	dy := int32(pos.Y) - int32(anchorY)
	return dx*dx+dy*dy > 200
}

// spawnProjectileTrail_4B7970 reads the source after each pool operation and
// schedules expiry after activation. A full pool leaves the anchor eligible
// for the next update. GAME.EXE PE32 file offset 0x0B7970.
func (r projectileTrailRuntime) spawnProjectileTrail_4B7970(source *client.Drawable, anchorX, anchorY *uint32, typeID int, lifetimeDivisor uint32) {
	pos := image.Pt(int(int32(*anchorX)), int(int32(*anchorY)))
	tail := r.spawn(typeID, pos)
	if tail == nil {
		return
	}
	tailAnchor := tail.UnionTrail()
	current := source.Pos()
	tailAnchor.AnchorX, tailAnchor.AnchorY = uint32(current.X), uint32(current.Y)
	r.activate(tail)
	current = source.Pos()
	*anchorX, *anchorY = uint32(current.X), uint32(current.Y)
	r.decay(tail, int(r.fps()/lifetimeDivisor))
}
