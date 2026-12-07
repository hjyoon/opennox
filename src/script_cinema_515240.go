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

const (
	cinemaCacheBase                = 0x5D4594
	cinemaHandTypeOffset_81B14C    = 0x81B14C - cinemaCacheBase
	cinemaEffectTypesOffset_81B150 = 0x81B150 - cinemaCacheBase
	cinemaPixieTypeOffset_81B168   = 0x81B168 - cinemaCacheBase
)

// GAME.EXE 00515294 resolves the six eligible world effect types first.
// The seventh lookup identifies the missile type kept at 0051532D.
var cinemaEffectTypeNames_5C35CC = [...]string{
	"ToxicCloud", "SmallToxicCloud", "Meteor", "SmallFist", "MediumFist", "LargeFist", "Pixie",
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
	script.s.prepareCinemaHandType_515240()
	script.s.applyCinemaMode_515262(script.PopU32() == 1)
	return 0
}

func (s *Server) CinemaPlayers(enabled bool) {
	s.prepareCinemaHandType_515240()
	s.applyCinemaMode_515262(enabled)
}

func (s *Server) prepareCinemaHandType_515240() {
	handType := memmap.PtrUint32(cinemaCacheBase, cinemaHandTypeOffset_81B14C)
	if *handType == 0 {
		*handType = uint32(s.Types.IndByID("TelekinesisHand"))
	}
}

func (s *Server) applyCinemaMode_515262(enabled bool) {
	const barFraction = 0.16
	if !enabled {
		if noxClient.r.FadeOutCinema(barFraction, 30, color.Black) {
			setInGameHUDHidden_477530(false)
		}
		for unit := s.Objs.First(); unit != nil; unit = unit.Next() {
			if uint32(unit.TypeInd) == memmap.Uint32(cinemaCacheBase, cinemaHandTypeOffset_81B14C) {
				unit.ObjFlags &^= object.FlagNoCollide
			}
		}
		return
	}

	alreadyFadingIn := noxClient.r.CheckFade(noxrender.FadeInCinemaKey)
	if noxClient.r.FadeInCinema(barFraction, 10, color.Black) {
		setInGameHUDHidden_477530(true)
	}
	if !alreadyFadingIn {
		s.removeCinemaEffects_515294()
	}
}

func (s *Server) removeCinemaEffects_515294() {
	if memmap.Uint32(cinemaCacheBase, cinemaEffectTypesOffset_81B150) == 0 {
		for i, effectName := range cinemaEffectTypeNames_5C35CC {
			*memmap.PtrUint32(cinemaCacheBase, cinemaEffectTypesOffset_81B150+4*uintptr(i)) = uint32(s.Types.IndByID(effectName))
		}
	}

	for missile := s.Objs.MissileList; missile != nil; {
		next := missile.Next()
		if uint32(missile.TypeInd) != memmap.Uint32(cinemaCacheBase, cinemaPixieTypeOffset_81B168) {
			s.DelayedDelete(missile)
		}
		missile = next
	}
	for unit := s.Objs.First(); unit != nil; {
		next := unit.Next()
		if removeOwnedCinemaEffect_515362(unit) {
			s.DelayedDelete(unit)
		} else {
			if uint32(unit.TypeInd) == memmap.Uint32(cinemaCacheBase, cinemaHandTypeOffset_81B14C) {
				unit.ObjFlags |= object.FlagNoCollide
			}
			for _, spellID := range cinemaCancelledSpells_5153C3 {
				s.Spells.Dur.CancelFor(spellID, unit)
			}
		}
		unit = next
	}
}

func removeOwnedCinemaEffect_515362(unit *server.Object) bool {
	if unit.Owner() == nil {
		return false
	}
	for effectTypeOffset := uintptr(cinemaEffectTypesOffset_81B150); effectTypeOffset < cinemaPixieTypeOffset_81B168; effectTypeOffset += 4 {
		if uint32(unit.TypeInd) == memmap.Uint32(cinemaCacheBase, effectTypeOffset) {
			return true
		}
	}
	return false
}
