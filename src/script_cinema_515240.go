package opennox

import (
	"image/color"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/noxscript"
)

const cinemaObjectTypesOffset_81B14C = 0x81B14C - 0x5D4594

type cinemaObjectTypes struct {
	telekinesisHand uint32    // PE32 offset 0x00 (0081B14C).
	ownedEffects    [6]uint32 // PE32 offsets 0x04–0x1B (0081B150).
	retainedPixie   uint32    // PE32 offset 0x1C (0081B168).
}

func cinemaCachedObjectTypes_81B14C() *cinemaObjectTypes {
	return memmap.PtrT[cinemaObjectTypes](0x5D4594, cinemaObjectTypesOffset_81B14C)
}

// GAME.EXE 00515294 resolves the six eligible world effect types first.
// The seventh lookup identifies the missile type kept at 0051532D.
var cinemaWorldEffectNames_5C35CC = [...]string{
	"ToxicCloud", "SmallToxicCloud", "Meteor", "SmallFist", "MediumFist", "LargeFist",
}

// GAME.EXE 005153C3 through 00515439 passes these spell IDs to 004FEB10.
var cinemaCancelledSpells_5153C3 = [...]spell.ID{
	spell.SPELL_WALL, spell.SPELL_MANA_BOMB, spell.SPELL_LIGHTNING, spell.SPELL_CHAIN_LIGHTNING,
	spell.SPELL_DRAIN_MANA, spell.SPELL_FORCE_OF_NATURE, spell.SPELL_GREATER_HEAL, spell.SPELL_CHANNEL_LIFE,
	spell.SPELL_CHARM, spell.SPELL_BLINK, spell.SPELL_SWAP, spell.SPELL_TURN_UNDEAD, spell.SPELL_PLASMA,
	spell.SPELL_SUMMON_BAT,
}

// setClassicCinemaMode_515240 initializes the hand type before popping the
// raw selector. Exactly one enables the mode. PE32 file offset 0x115240.
func setClassicCinemaMode_515240(vm noxscript.VM) int {
	script := vm.(*noxScript)
	types := script.s.prepareCinemaHandType_515240()
	script.s.applyCinemaMode_515262(script.PopU32() == 1, types)
	return 0
}

func (s *Server) CinemaPlayers(enabled bool) {
	types := s.prepareCinemaHandType_515240()
	s.applyCinemaMode_515262(enabled, types)
}

func (s *Server) prepareCinemaHandType_515240() *cinemaObjectTypes {
	types := cinemaCachedObjectTypes_81B14C()
	if types.telekinesisHand == 0 {
		types.telekinesisHand = uint32(s.Types.IndByID("TelekinesisHand"))
	}
	return types
}

func (s *Server) applyCinemaMode_515262(enabled bool, types *cinemaObjectTypes) {
	const barHeightPercent = 16
	if !enabled {
		if noxClient.r.FadeOutCinema(barHeightPercent, 30, color.Black) {
			setInGameHUDHidden_477530(false)
		}
		for unit := s.Objs.First(); unit != nil; unit = unit.Next() {
			if uint32(unit.TypeInd) == types.telekinesisHand && unit.ObjFlags.Has(object.FlagNoCollide) {
				unit.ObjFlags &^= object.FlagNoCollide
			}
		}
		return
	}

	alreadyFadingIn := noxClient.r.CheckFade(noxrender.FadeInCinemaKey)
	if noxClient.r.FadeInCinema(barHeightPercent, 10, color.Black) {
		setInGameHUDHidden_477530(true)
	}
	if !alreadyFadingIn {
		s.removeCinemaEffects_515294(types)
	}
}

func (s *Server) removeCinemaEffects_515294(types *cinemaObjectTypes) {
	if types.ownedEffects[0] == 0 {
		for i, effectName := range cinemaWorldEffectNames_5C35CC {
			types.ownedEffects[i] = uint32(s.Types.IndByID(effectName))
		}
		types.retainedPixie = uint32(s.Types.IndByID("Pixie"))
	}

	for missile := s.Objs.MissileList; missile != nil; {
		next := missile.Next()
		if uint32(missile.TypeInd) != types.retainedPixie {
			s.DelayedDelete(missile)
		}
		missile = next
	}
	for unit := s.Objs.First(); unit != nil; {
		next := unit.Next()
		if types.isOwnedCinemaEffect_515362(unit) {
			s.DelayedDelete(unit)
		} else {
			if uint32(unit.TypeInd) == types.telekinesisHand && !unit.ObjFlags.Has(object.FlagNoCollide) {
				unit.ObjFlags |= object.FlagNoCollide
			}
			for _, spellID := range cinemaCancelledSpells_5153C3 {
				s.Spells.Dur.CancelFor(spellID, unit)
			}
		}
		unit = next
	}
}

func (types *cinemaObjectTypes) isOwnedCinemaEffect_515362(unit *server.Object) bool {
	if unit.Owner() == nil {
		return false
	}
	typeIndex := uint32(unit.TypeInd)
	for i := range types.ownedEffects {
		if typeIndex == types.ownedEffects[i] {
			return true
		}
	}
	return false
}
