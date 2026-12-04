package server

import (
	"github.com/opennox/libs/spell"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

type spellManaChargeNativeDeps4FCF90 struct {
	loadGodMode   func() bool
	summonCost    func(int32, *Object) int32
	spellManaCost func(int32, int32) int32
	subtractMana  func(*Object, int32)
	loadTickRate  func() uint32
}

func spellManaChargeNative4FCF90(
	unit *Object,
	spellID int32,
	costType int32,
	deps spellManaChargeNativeDeps4FCF90,
) int32 {
	return spellManaCharge4FCF90(spellManaChargeHooks4FCF90[*Object, *PlayerUpdateData]{
		loadUnitArg: func() *Object {
			return unit
		},
		loadClassLow: func(unit *Object) uint8 {
			return uint8(unit.ObjClass)
		},
		loadUpdateData: func(unit *Object) *PlayerUpdateData {
			return (*PlayerUpdateData)(unit.UpdateData)
		},
		loadSpellArg: func() int32 {
			return spellID
		},
		loadGodMode: deps.loadGodMode,
		loadCostTypeArg: func() int32 {
			return costType
		},
		summonCost:    deps.summonCost,
		spellManaCost: deps.spellManaCost,
		loadCurrentMana: func(update *PlayerUpdateData) uint16 {
			return update.ManaCur
		},
		subtractMana: deps.subtractMana,
		storeInsufficientManaCost: func(update *PlayerUpdateData, value uint16) {
			update.InsufficientManaCost = value
		},
		loadTickRate: deps.loadTickRate,
		storeInsufficientManaFrames: func(update *PlayerUpdateData, value uint16) {
			update.InsufficientManaFrames = value
		},
	})
}

func spellManaChargeServerDeps4FCF90(
	s *Server,
	subtractMana func(*Object, int32),
) spellManaChargeNativeDeps4FCF90 {
	return spellManaChargeNativeDeps4FCF90{
		loadGodMode: func() bool {
			return noxflags.HasEngine(noxflags.EngineGodMode)
		},
		// sub_500CA0 rechecks the live Player bit even though 004FCF90
		// already gated the cached unit before calling it.
		summonCost: SummonManaCost500CA0,
		spellManaCost: func(spellID, costType int32) int32 {
			return int32(s.Spells.ManaCost(spell.ID(spellID), int(costType)))
		},
		subtractMana: subtractMana,
		loadTickRate: s.TickRate,
	}
}

// SpellManaCharge4FCF90 binds GAME.EXE 004FCF90 to native Object and player
// update layouts. subtractMana owns the still-separate 004EEBF0 service; its
// return value is intentionally discarded, as in the original caller.
//
//go:noinline
func (s *Server) SpellManaCharge4FCF90(
	unit *Object,
	spellID int32,
	costType int32,
	subtractMana func(*Object, int32),
) int32 {
	return spellManaChargeNative4FCF90(
		unit,
		spellID,
		costType,
		spellManaChargeServerDeps4FCF90(s, subtractMana),
	)
}
