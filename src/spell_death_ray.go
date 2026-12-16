package opennox

import (
	"image"
	"math"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"

	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

var (
	spellDRayVioletSpark int
)

// castDeathRay_52D1E0 preserves the signed damage and binary32 radii.
func castDeathRay_52D1E0(spellID spell.ID, _, owner, castingObject *server.Object, target *server.SpellAcceptArg, _ int) int {
	s := noxServer
	if target == nil || castingObject == nil {
		return 0
	}
	rayOrigin := castingObject.Pos()
	targetPosition := target.Pos
	if !s.MapTraceRayThroughNearbyWindows_5374B0(rayOrigin, targetPosition) {
		if castingObject.Class().Has(object.ClassPlayer) && owner.Class().Has(object.ClassPlayer) {
			s.NetInformTextMsg(asObjectS(owner).ControllingPlayer().PlayerIndex(), 0, 2)
		}
		return 0
	}
	damage := server.X87TruncateSignedDWORD419A70(s.Balance.Float32("DeathRayDamage"))
	innerRadius := s.Balance.Float32("DeathRayInRadius")
	outerRadius := s.Balance.Float32("DeathRayOutRadius")
	s.Nox_xxx_mapDamageUnitsAround(targetPosition, outerRadius, innerRadius, int(damage), object.DamageZapRay, owner, nil, false)
	s.SendRayFX_5232F0(netmsg.MSG_FX_DEATH_RAY, rayOrigin.Point(), targetPosition.Point())
	snd := s.Spells.DefByInd(spellID).GetCastSound()
	s.Audio.EventObj(snd, castingObject, 0, 0)
	legacy.Nox_xxx_sMakeScorch_537AF0(targetPosition, 1)
	return 1
}

func (c *Client) clientFXDeathRay(p1, p2 image.Point) {
	if !nox_client_isConnected() {
		return
	}
	dx := p2.X - p1.X
	dy := p2.Y - p1.Y
	dist := int(math.Sqrt(float64(dx*dx+dy*dy))) + 1
	if dist < 0 {
		return
	}
	if spellDRayVioletSpark == 0 {
		spellDRayVioletSpark = c.Things.IndByID("VioletSpark")
	}
	for i := 0; i < dist/2+1; i++ {
		pos := p1.Add(image.Point{
			X: (2 * dx * i) / dist,
			Y: (2 * dy * i) / dist,
		})
		dr := c.LoadAndLinkDrawable_45A360(spellDRayVioletSpark, pos)
		if dr == nil {
			continue
		}
		direction := c.srv.Rand.Other.Int(0, 255)
		speed := c.srv.Rand.Other.Int(1, 200)
		lifetime := c.srv.Rand.Other.Int(20, 40)
		height := c.srv.Rand.Other.Int(15, 30)
		verticalVelocity := c.srv.Rand.Other.Int(-4, 4)
		dr.AngleOrIdleState = byte(direction)
		spark := dr.UnionSpark()
		spark.PositionXFixed12 = uint32(pos.X) << 12
		spark.PositionYFixed12 = uint32(pos.Y) << 12
		spark.Speed = uint32(speed)
		spark.StartFrame = c.srv.Frame()
		spark.ExpireFrame = c.srv.Frame() + uint32(lifetime)
		dr.Elevation = uint16(height)
		dr.VerticalSpeed = int8(verticalVelocity)
		c.Objs.LinkEvictableDrawable_45A110(dr)
	}
}
