package opennox

import (
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/things"

	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/server"
)

func dispelMissile_52BC90(missile *server.Object) {
	obj := asObjectS(missile)
	s := missile.Server()
	if !missile.SubClass().AsMissile().Has(object.MissileMissileCounterSpell) {
		return
	}
	if missile.Flags().Has(object.FlagDestroyed) {
		return
	}
	s.SendPointFX_522FF0(netmsg.MSG_FX_COUNTERSPELL_EXPLOSION, missile.WorldPosition)
	switch int(missile.TypeInd) {
	case s.Types.MagicID():
		obj.Delete()
	case s.Types.DeathBallID():
		spawnDeathBallFragments_52BD30(missile)
		obj.Delete()
	default:
		missile.CallCollide(0, 0)
		if !missile.Flags().Has(object.FlagDestroyed) {
			obj.Delete()
		}
	}
}

// GAME.EXE 0052BBD2 uses the fourth argument's PE32 position at +0x38.
func castCounterspell_52BBB0(spellID spell.ID, source, owner, castingObject *server.Object, arg *server.SpellAcceptArg, level int) int {
	s := noxServer
	radius := s.Balance.Float32("CounterspellRange")
	radiusSquared := float64(radius) * float64(radius)
	def := s.Spells.DefByInd(spellID)
	s.Map.EachMissileInCircle(castingObject.WorldPosition, radius, func(missile *server.Object) bool {
		dispelMissile_52BC90(missile)
		return true
	})
	for record := s.Spells.Dur.ListHead_753954; record != nil; record = record.Next {
		durationSpell := spell.ID(record.Spell)
		if s.Spells.HasFlags(durationSpell, things.SpellCanCounter) &&
			(record.StateFlags&server.DurationSpellCastFromWand == 0 || durationSpell == spell.SPELL_CHAIN_LIGHTNING) {
			// 0052BC0B–0052BC28 retains the coordinate differences and squared distance in x87.
			dx := legacycrt.Add53TowardZero(float64(record.CastOrigin.X), -float64(castingObject.WorldPosition.X))
			dy := legacycrt.Add53TowardZero(float64(record.CastOrigin.Y), -float64(castingObject.WorldPosition.Y))
			square := legacycrt.Add53TowardZero(legacycrt.Mul53TowardZero(dy, dy), legacycrt.Mul53TowardZero(dx, dx))
			if square <= radiusSquared {
				s.Spells.Dur.CancelSpell(record)
			}
		}
	}
	s.Map.EachObjInCircle(castingObject.WorldPosition, radius, func(target *server.Object) bool {
		s.dispelCounterspellBuffs_52BDB0(target, castingObject)
		return true
	})
	s.Audio.EventObj(def.GetCastSound(), castingObject, 0, 0)
	return 1
}

// GAME.EXE passes this callback to the object circle scan at 0052BC4E.
func (s *Server) dispelCounterspellBuffs_52BDB0(target, castingObject *server.Object) {
	if target == castingObject || target.ObjFlags&(object.FlagDestroyed|object.FlagDead) != 0 {
		return
	}
	sentDispelEffect := false
	for enchant := server.EnchantID(0); enchant < 32; enchant++ {
		if !target.HasEnchant(enchant) || target.EnchantDur(enchant) == 0 {
			continue
		}
		enchantSpell := enchant.Spell()
		if enchantSpell == 0 || !s.Spells.HasFlags(enchantSpell, things.SpellCanCounter) {
			continue
		}
		if !sentDispelEffect {
			s.SendPointFX_522FF0(netmsg.MSG_FX_COUNTERSPELL_EXPLOSION, target.WorldPosition)
			sentDispelEffect = true
		}
		asObjectS(target).DisableEnchant(enchant)
	}
}

// GAME.EXE 0052BE7D assigns the previous owner as the new target.
func reflectSpellMissile_52BE40(missile, reflector *server.Object) {
	if !missile.Class().Has(object.ClassMissile) || !missile.SubClass().AsMissile().Has(object.MissileMagic) {
		return
	}
	s := missile.Server()
	update := missile.UpdateDataMissile()
	if spell.ID(update.SpellID) == spell.SPELL_SWAP {
		dispelMissile_52BC90(missile)
	} else if update.Target == reflector {
		update.Target = update.Owner
		update.Owner = reflector
		missile.SetOwner(nil)
		missile.SetOwner(reflector)
		missile.LifetimeStartFrame = s.Frame()
		s.Audio.EventObj(sound.SoundInversionCast, reflector, 0, 0)
	}
}
