package server

import (
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/sound"
)

// SpellSwapRuntime530CA0 supplies the game services used by Swap's duration
// callbacks. The record and objects remain native-width Go pointers.
type SpellSwapRuntime530CA0 struct {
	CoopMode      func() bool
	Frame         func() uint32
	TeleportDelay func(uint32) float64
	CanInteract   func(*Object, *Object) bool
	InformNoLOS   func(*Object)
	SendPointFX   func(netmsg.Op, types.Pointf)
	CastSound     func(spell.ID) sound.ID
	Audio         func(sound.ID, *Object, int, uint32)
	Teleport      func(*Object, types.Pointf)
	Attribution   func(*Object, *Object)
}

// SpellSwapCreate530CA0 follows GAME.EXE 00530CA0, including the glyph and
// untargetable-monster gates and the Coop-only TeleportDelay.
func SpellSwapCreate530CA0(record *DurSpell, rt SpellSwapRuntime530CA0) int32 {
	caster, target := record.Caster, record.Target
	if caster == nil || record.stateFlagsLowByte()&durationSpellAbortUpdate != 0 || target == nil ||
		target.ObjFlags.HasAny(object.FlagDead|object.FlagDestroyed) || caster == target ||
		target.ObjClass.Has(object.ClassMonster) && uint32(target.ObjSubClass)&0x4000 != 0 {
		return 1
	}
	if rt.CoopMode() {
		delay := rt.TeleportDelay(record.Level - 1)
		record.ExpirationFrame = rt.Frame() + uint32(X87TruncateSignedDWORD419A70(shapeBoxSpill428270(delay)))
	} else {
		record.ExpirationFrame = rt.Frame() + 1
	}
	return 0
}

// spellSwapTargetInPlayerBounds530D30 is the inclusive player rectangle test
// used after the ordinary interaction/LOS check. The source stores each
// computed bound as float32 before testing the target's position. Both the
// arithmetic and spill use startup 53-bit precision toward zero.
func spellSwapTargetInPlayerBounds530D30(caster, target *Object) bool {
	if !caster.ObjClass.Has(object.ClassPlayer) {
		return true
	}
	if caster.UpdateData == nil {
		return false
	}
	data := caster.UpdateDataPlayer()
	if data.Player == nil {
		return false
	}
	halfX := float64(data.Player.ViewportHalfWidth)
	halfY := float64(data.Player.ViewportHalfHeight)
	x, y := float64(caster.WorldPosition.X), float64(caster.WorldPosition.Y)
	minX := shapeBoxSpill428270(shapeBoxAdd53_428270(x, -halfX))
	minY := shapeBoxSpill428270(shapeBoxAdd53_428270(y, -halfY))
	maxX := shapeBoxSpill428270(shapeBoxAdd53_428270(x, halfX))
	maxY := shapeBoxSpill428270(shapeBoxAdd53_428270(y, halfY))
	pos := target.WorldPosition
	return pos.X >= minX && pos.X <= maxX && pos.Y >= minY && pos.Y <= maxY
}

// SpellSwapUpdate530D30 follows GAME.EXE 00530D30. The target's old position
// is saved before the first teleport; duration links stay live across services.
//
//go:noinline
func SpellSwapUpdate530D30(record *DurSpell, rt SpellSwapRuntime530CA0) int32 {
	target, caster := record.Target, record.Caster
	if target == nil || caster == nil ||
		target.ObjFlags.HasAny(object.FlagDead|object.FlagDestroyed) ||
		caster.ObjFlags.HasAny(object.FlagDead|object.FlagDestroyed) {
		return 1
	}
	if record.ExpirationFrame-1 != rt.Frame() {
		return 0
	}
	if target.HasEnchant(ENCHANT_ANCHORED) || caster.HasEnchant(ENCHANT_ANCHORED) {
		rt.Audio(sound.ID(231), record.Target, 0, 0)
		rt.Audio(sound.ID(231), record.Caster, 0, 0)
		return 1
	}
	if record.GlyphCastMode == 0 &&
		(!rt.CanInteract(record.Caster, record.Target) || !spellSwapTargetInPlayerBounds530D30(record.Caster, record.Target)) {
		rt.InformNoLOS(record.Caster)
		return 1
	}
	target = record.Target
	targetPos := target.WorldPosition
	rt.Teleport(target, record.Caster.WorldPosition)
	rt.Teleport(record.Caster, targetPos)
	if !record.Target.HasEnchant(ENCHANT_INVISIBLE) && !record.Caster.HasEnchant(ENCHANT_INVISIBLE) {
		rt.SendPointFX(netmsg.MSG_FX_TELEPORT, record.Caster.WorldPosition)
		rt.SendPointFX(netmsg.MSG_FX_TELEPORT, record.Target.WorldPosition)
	}
	// Each audio target is pushed before its corresponding sound lookup.
	play := func(unit *Object) {
		id := rt.CastSound(spell.ID(record.Spell))
		rt.Audio(id, unit, 0, 0)
	}
	play(record.Target)
	play(record.Caster)
	rt.Attribution(record.Caster, record.Target)
	return 1
}
