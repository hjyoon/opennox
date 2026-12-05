package server

import (
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"
)

const (
	itemCancelWandClass4FEB60        = uint32(object.ClassWand)
	itemCancelLightningStaff4FEB60   = uint32(object.WeaponStaffLightning)
	itemCancelOblivionOrbStaff4FEB60 = uint32(object.WeaponStaffOblivionOrb)
	itemCancelChainLightning4FEB60   = int32(spell.SPELL_CHAIN_LIGHTNING)
	itemCancelPlasma4FEB60           = int32(spell.SPELL_PLASMA)
)

// ItemCancelDurSpellsHooks4FEB60 exposes every observable argument and item
// field load plus both cancellation callbacks in GAME.EXE 004FEB60. Item and
// object tokens remain native-width values rather than inheriting PE32 pointer
// truncation.
type ItemCancelDurSpellsHooks4FEB60[Item, Object any] struct {
	LoadItemArg  func() Item
	LoadClass    func(Item) uint32
	LoadSubclass func(Item) uint32
	LoadOwnerArg func() Object
	Cancel       func(int32, Object)
}

// ItemCancelDurSpells4FEB60 preserves GAME.EXE 004FEB60's exact access and
// callback order. The item is dereferenced without a nil guard. Its class is
// tested before either subclass or owner is loaded. Wands snapshot subclass
// for Chain Lightning, cache the owner once, then reload the live subclass
// after the first callback before deciding whether to cancel Plasma. A nil
// owner remains a valid identity forwarded to the cancellation routine.
func ItemCancelDurSpells4FEB60[Item, Object any](h ItemCancelDurSpellsHooks4FEB60[Item, Object]) {
	item := h.LoadItemArg()
	if h.LoadClass(item)&itemCancelWandClass4FEB60 == 0 {
		return
	}

	wandSubclass := h.LoadSubclass(item)
	owner := h.LoadOwnerArg()
	if wandSubclass&itemCancelLightningStaff4FEB60 != 0 {
		h.Cancel(itemCancelChainLightning4FEB60, owner)
	}
	if h.LoadSubclass(item)&itemCancelOblivionOrbStaff4FEB60 != 0 {
		h.Cancel(itemCancelPlasma4FEB60, owner)
	}
}
