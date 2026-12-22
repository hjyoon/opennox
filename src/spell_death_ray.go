package opennox

import (
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"

	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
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
