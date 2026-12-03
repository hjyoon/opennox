package server

import (
	"unsafe"

	"github.com/opennox/libs/spell"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

type spellManaPreflightNativeDeps4FCEF0 struct {
	loadGodMode     func() int32
	loadCurrentMana func(*Object) uint16
	summonCost      func(int32, *Object) int32
	spellManaCost   func(int32, int32) int32
}

func hasEnoughManaForSpellsNative_4FCEF0(
	caster *Object,
	spellIDs *int32,
	spellCount int32,
	deps spellManaPreflightNativeDeps4FCEF0,
) int32 {
	return hasEnoughManaForSpells_4FCEF0(spellManaPreflightHooks4FCEF0[*Object, *int32]{
		loadUnitArg: func() *Object {
			return caster
		},
		loadSequenceArg: func() *int32 {
			return spellIDs
		},
		loadCountArg: func() int32 {
			return spellCount
		},
		loadGodMode: deps.loadGodMode,
		loadClassLow: func(caster *Object) uint8 {
			return uint8(caster.ObjClass)
		},
		loadCurrentMana: deps.loadCurrentMana,
		loadSpell: func(spellIDs *int32, index int32) int32 {
			return *(*int32)(unsafe.Add(unsafe.Pointer(spellIDs), uintptr(index)*unsafe.Sizeof(*spellIDs)))
		},
		summonCost:    deps.summonCost,
		spellManaCost: deps.spellManaCost,
	})
}

func spellManaPreflightServerDeps4FCEF0(s *Server) spellManaPreflightNativeDeps4FCEF0 {
	return spellManaPreflightNativeDeps4FCEF0{
		loadGodMode: func() int32 {
			if noxflags.HasEngine(noxflags.EngineGodMode) {
				return 1
			}
			return 0
		},
		loadCurrentMana: UnitCurrentMana_4EEC80,
		summonCost:      SummonManaCost500CA0,
		spellManaCost: func(spellID, costType int32) int32 {
			return int32(s.Spells.ManaCost(spell.ID(spellID), int(costType)))
		},
	}
}

// HasEnoughManaForSpells_4FCEF0 checks the caster's mana for the spell sequence.
// spellIDs points at the first signed 32-bit spell ID. The original function
// uses spellCount as the sequence length.
//
//go:noinline
func (s *Server) HasEnoughManaForSpells_4FCEF0(caster *Object, spellIDs *int32, spellCount int32) int32 {
	return hasEnoughManaForSpellsNative_4FCEF0(caster, spellIDs, spellCount, spellManaPreflightServerDeps4FCEF0(s))
}

// Deprecated: Use HasEnoughManaForSpells_4FCEF0.
func (s *Server) SpellManaPreflight4FCEF0(caster *Object, spellIDs *int32, spellCount int32) int32 {
	return s.HasEnoughManaForSpells_4FCEF0(caster, spellIDs, spellCount)
}
