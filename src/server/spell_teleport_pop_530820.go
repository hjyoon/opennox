package server

import (
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/sound"
)

type SpellTeleportPopRuntime530820 struct {
	CoopMode      func() bool
	Frame         func() uint32
	TickRate      func() uint32
	TeleportDelay func(uint32) float64
	RandomIndex   func() int
	NewObject     func(string) *Object
	CreateAt      func(*Object, *Object, types.Pointf)
	Wake          func(*Object, *types.Pointf, *types.Pointf)
	SendPointFX   func(netmsg.Op, types.Pointf)
	CastSound     func(spell.ID) sound.ID
	Audio         func(sound.ID, *Object, int, uint32)
	Teleport      func(*Object, *types.Pointf)
	DelayedDelete func(*Object)
	Attribution   func(*Object, *Object)
}

// SpellTeleportPopCreate530820 is GAME.EXE 00530820's scheduling callback.
func SpellTeleportPopCreate530820(record *DurSpell, rt SpellTeleportPopRuntime530820) int32 {
	if rt.CoopMode() {
		delay := rt.TeleportDelay(record.Level - 1)
		record.ExpirationFrame = rt.Frame() + uint32(X87TruncateSignedDWORD419A70(shapeBoxSpill428270(delay)))
	} else {
		record.ExpirationFrame = rt.Frame() + 1
	}
	return 0
}

// SpellTeleportPopUpdate530880 follows GAME.EXE 00530880. Marker pointers
// are read from the native PlayerUpdateData array; its four charges remain
// packed as bytes in Field39, matching the original fixed-width count field.
//
//go:noinline
func SpellTeleportPopUpdate530880(record *DurSpell, rt SpellTeleportPopRuntime530820) int32 {
	caster, target := record.Caster, record.Target
	if caster == nil || target == nil ||
		caster.ObjFlags.HasAny(object.FlagDead|object.FlagDestroyed) ||
		target.ObjFlags.HasAny(object.FlagDead|object.FlagDestroyed) {
		return 1
	}
	if record.ExpirationFrame-1 != rt.Frame() {
		return 0
	}
	if target.HasEnchant(ENCHANT_ANCHORED) {
		rt.Audio(sound.ID(231), target, 0, 0)
		return 1
	}
	caster = record.Caster
	if caster.ObjClass.Has(object.ClassPlayer) {
		if caster.UpdateData == nil {
			return 1
		}
		data := caster.UpdateDataPlayer()
		var available bool
		for _, marker := range data.TeleportMarkers {
			available = available || marker != nil
		}
		if !available {
			return 1
		}
		// The original saves the departure position before random selection;
		// the wake still receives the current target's live position address.
		origin := record.Target.WorldPosition
		index := rt.RandomIndex()
		for index >= 0 && index < len(data.TeleportMarkers) && data.TeleportMarkers[index] == nil {
			index = rt.RandomIndex()
		}
		if index < 0 || index >= len(data.TeleportMarkers) {
			return 1
		}
		marker := data.TeleportMarkers[index]
		target = record.Target
		if rt.Wake != nil {
			rt.Wake(target, &target.WorldPosition, &marker.WorldPosition)
		} else {
			SpellTeleportCreateWake530560(target, &target.WorldPosition, &marker.WorldPosition, SpellBlinkRuntime530310{
				NewObject: rt.NewObject, CreateAt: rt.CreateAt, Frame: rt.Frame, TickRate: rt.TickRate,
			})
		}
		// GAME.EXE reloads the live marker position after creating the wake.
		rt.Teleport(record.Target, &data.TeleportMarkers[index].WorldPosition)
		if !record.Target.HasEnchant(ENCHANT_INVISIBLE) {
			rt.SendPointFX(netmsg.MSG_FX_TELEPORT, origin)
			rt.SendPointFX(netmsg.MSG_FX_TELEPORT, record.Target.WorldPosition)
		}
		// The audio target is fixed before the spell sound lookup.
		target = record.Target
		castSound := rt.CastSound(spell.ID(record.Spell))
		rt.Audio(castSound, target, 0, 0)
		shift := uint(index * 8)
		charge := byte(data.TeleportMarkerCharges >> shift)
		charge--
		data.TeleportMarkerCharges = data.TeleportMarkerCharges&^(uint32(0xff)<<shift) | uint32(charge)<<shift
		if charge == 0 {
			rt.SendPointFX(netmsg.MSG_FX_BLUE_SPARKS, data.TeleportMarkers[index].WorldPosition)
			rt.DelayedDelete(data.TeleportMarkers[index])
			data.TeleportMarkers[index] = nil
		}
	}
	rt.Attribution(record.Caster, record.Target)
	return 1
}
