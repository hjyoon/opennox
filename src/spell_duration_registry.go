package opennox

import (
	"unsafe"

	"github.com/opennox/libs/spell"

	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/ccall"
	"github.com/opennox/opennox/v1/server"
)

type durationSpellCallbacks struct {
	create  unsafe.Pointer
	update  unsafe.Pointer
	destroy unsafe.Pointer
}

type durationStepHandler func(*spellsDuration, *server.DurSpell) int32
type durationCleanupHandler func(*spellsDuration, *server.DurSpell)

type durationStep struct {
	address unsafe.Pointer
	run     durationStepHandler
}

type durationCleanup struct {
	address unsafe.Pointer
	run     durationCleanupHandler
}

type durationSpellDefinition struct {
	ids            []spell.ID
	create, update durationStep
	destroy        durationCleanup
}

type durationSpellRegistry struct {
	casts          map[spell.ID]durationSpellCallbacks
	create, update *ccall.Funcs[durationStepHandler]
	destroy        *ccall.Funcs[durationCleanupHandler]
}

func registerDurationSpells(definitions []durationSpellDefinition) durationSpellRegistry {
	registry := durationSpellRegistry{
		casts:   make(map[spell.ID]durationSpellCallbacks),
		create:  ccall.NewFuncs[durationStepHandler](nil),
		update:  ccall.NewFuncs[durationStepHandler](nil),
		destroy: ccall.NewFuncs[durationCleanupHandler](nil),
	}
	for _, definition := range definitions {
		callbacks := durationSpellCallbacks{
			create:  definition.create.address,
			update:  definition.update.address,
			destroy: definition.destroy.address,
		}
		for _, id := range definition.ids {
			registry.casts[id] = callbacks
		}
		if definition.create.run != nil {
			registry.create.Register(callbacks.create, definition.create.run)
		}
		if definition.update.run != nil {
			registry.update.Register(callbacks.update, definition.update.run)
		}
		if definition.destroy.run != nil {
			registry.destroy.Register(callbacks.destroy, definition.destroy.run)
		}
	}
	return registry
}

// durationSpellCallbacksFor_4FD400 supplies the original callback arguments
// (PE32 0x0FD400). Long-lived records keep these addresses and dispatch by
// the callback on the record, including changes made by an earlier callback.
func durationSpellCallbacksFor_4FD400(id spell.ID) (durationSpellCallbacks, bool) {
	callbacks, ok := durationSpells.casts[id]
	return callbacks, ok
}

var durationSpells durationSpellRegistry

func init() {
	durationSpells = registerDurationSpells([]durationSpellDefinition{
		{
			ids: []spell.ID{spell.SPELL_BLINK},
			create: durationStep{legacy.SpellBlinkCreatePointer_530310(), func(sp *spellsDuration, record *server.DurSpell) int32 {
				return sp.s.SpellBlinkCreate530310(record)
			}},
			update: durationStep{legacy.SpellBlinkUpdatePointer_530380(), func(sp *spellsDuration, record *server.DurSpell) int32 {
				return sp.s.SpellBlinkUpdate530380(record)
			}},
		},
		{
			ids: []spell.ID{spell.SPELL_CHANNEL_LIFE},
			update: durationStep{legacy.SpellChannelLifeUpdatePointer_52F460(), func(sp *spellsDuration, record *server.DurSpell) int32 {
				return sp.s.SpellChannelLifeUpdate52F460(record)
			}},
		},
		{
			ids: []spell.ID{spell.SPELL_CHARM},
			create: durationStep{legacy.SpellCharmCreatePointer_5011F0(), func(_ *spellsDuration, record *server.DurSpell) int32 {
				return legacy.CharmStartNative5011F0(record)
			}},
			update: durationStep{legacy.SpellCharmUpdatePointer_5013E0(), func(_ *spellsDuration, record *server.DurSpell) int32 {
				return legacy.CharmFinishNative5013E0(record)
			}},
			destroy: durationCleanup{legacy.SpellCharmDestroyPointer_501690(), func(_ *spellsDuration, record *server.DurSpell) {
				_ = legacy.CharmCancelNative501690(record)
			}},
		},
		{
			ids: []spell.ID{spell.SPELL_TURN_UNDEAD},
			create: durationStep{legacy.SpellTurnUndeadCreatePointer_531310(), func(sp *spellsDuration, record *server.DurSpell) int32 {
				return server.SpellTurnUndeadCreate531310(record, sp.turnUndeadRuntime531310())
			}},
			update: durationStep{legacy.SpellTurnUndeadUpdatePointer_531410(), func(_ *spellsDuration, record *server.DurSpell) int32 {
				return server.SpellTurnUndeadUpdate531410(record)
			}},
			destroy: durationCleanup{legacy.SpellTurnUndeadDestroyPointer_531420(), func(sp *spellsDuration, record *server.DurSpell) {
				server.SpellTurnUndeadDestroy531420(record, sp.turnUndeadRuntime531310())
			}},
		},
		{
			ids: []spell.ID{spell.SPELL_DRAIN_MANA},
			update: durationStep{legacy.SpellDrainManaUpdatePointer_52E210(), func(sp *spellsDuration, record *server.DurSpell) int32 {
				return server.SpellDrainManaUpdate52E210(record, sp.drainManaRuntime52E210())
			}},
		},
		{
			ids: []spell.ID{spell.SPELL_LIGHTNING},
			create: durationStep{legacy.SpellLightningCreatePointer_52E820(), func(sp *spellsDuration, record *server.DurSpell) int32 {
				return server.SpellEnergyBoltCreate52E820(record, sp.energyBoltRuntime52E820())
			}},
			update: durationStep{legacy.SpellLightningUpdatePointer_52E850(), func(sp *spellsDuration, record *server.DurSpell) int32 {
				return server.SpellEnergyBoltUpdate52E850(record, sp.energyBoltRuntime52E820())
			}},
			destroy: durationCleanup{legacy.SpellLightningDestroyPointer_52ED30(), func(_ *spellsDuration, _ *server.DurSpell) {
			}},
		},
		{
			ids: []spell.ID{spell.SPELL_FIREWALK},
			update: durationStep{legacy.SpellFirewalkUpdatePointer_52ED40(), func(sp *spellsDuration, record *server.DurSpell) int32 {
				return sp.s.SpellFirewalkUpdate52ED40(record)
			}},
		},
		{
			ids: []spell.ID{spell.SPELL_FORCE_OF_NATURE},
			create: durationStep{legacy.SpellForceOfNatureCreatePointer_52EF30(), func(sp *spellsDuration, record *server.DurSpell) int32 {
				return sp.s.SpellForceOfNatureCreate52EF30(record)
			}},
			update: durationStep{legacy.SpellForceOfNatureUpdatePointer_52EFD0(), func(sp *spellsDuration, record *server.DurSpell) int32 {
				return sp.s.SpellForceOfNatureUpdate52EFD0(record)
			}},
			destroy: durationCleanup{legacy.SpellForceOfNatureDestroyPointer_52F1D0(), func(sp *spellsDuration, record *server.DurSpell) {
				sp.s.SpellForceOfNatureDestroy52F1D0(record)
			}},
		},
		{
			ids: []spell.ID{spell.SPELL_GREATER_HEAL},
			create: durationStep{legacy.SpellGreaterHealCreatePointer_52F220(), func(sp *spellsDuration, record *server.DurSpell) int32 {
				return sp.s.SpellGreaterHealCreate52F220(record)
			}},
			update: durationStep{legacy.SpellGreaterHealUpdatePointer_52F2E0(), func(sp *spellsDuration, record *server.DurSpell) int32 {
				return sp.s.SpellGreaterHealUpdate52F2E0(record)
			}},
		},
		{
			ids: []spell.ID{spell.SPELL_CHAIN_LIGHTNING},
			create: durationStep{legacy.SpellChainLightningCreatePointer_52F820(), func(sp *spellsDuration, record *server.DurSpell) int32 {
				return sp.s.SpellChainLightningCreate52F820(record)
			}},
			update: durationStep{legacy.SpellChainLightningUpdatePointer_52F8A0(), func(sp *spellsDuration, record *server.DurSpell) int32 {
				return sp.s.SpellChainLightningUpdate52F8A0(record)
			}},
			destroy: durationCleanup{legacy.SpellChainLightningDestroyPointer_530100(), func(sp *spellsDuration, record *server.DurSpell) {
				sp.s.SpellChainLightningDestroy530100(record)
			}},
		},
		{
			ids: []spell.ID{spell.SPELL_SHIELD},
			create: durationStep{legacy.SpellShieldCreatePointer_52F5A0(), func(_ *spellsDuration, record *server.DurSpell) int32 {
				return legacy.SpellShieldCreateNative52F5A0(record)
			}},
			update: durationStep{legacy.SpellShieldUpdatePointer_52F650(), func(_ *spellsDuration, record *server.DurSpell) int32 {
				return legacy.SpellShieldUpdateNative52F650(record)
			}},
			destroy: durationCleanup{legacy.SpellShieldDestroyPointer_52F670(), func(_ *spellsDuration, record *server.DurSpell) {
				legacy.SpellShieldDestroyNative52F670(record)
			}},
		},
		{
			ids: []spell.ID{spell.SPELL_MOONGLOW},
			create: durationStep{legacy.SpellMoonglowCreatePointer_531A00(), func(sp *spellsDuration, record *server.DurSpell) int32 {
				return server.SpellMoonglowCreate531A00(record, sp.moonglowRuntime531A00())
			}},
			destroy: durationCleanup{legacy.SpellMoonglowDestroyPointer_531AF0(), func(sp *spellsDuration, record *server.DurSpell) {
				server.SpellMoonglowDestroy531AF0(record, sp.moonglowRuntime531A00())
				// The PE32 field dies with the duration record even when its target
				// vanished first. Drop the Go sidecar entry in that case as well.
				delete(sp.moonglowVisuals, record)
			}},
		},
		{
			ids: []spell.ID{spell.SPELL_MANA_BOMB},
			create: durationStep{legacy.SpellManaBombCreatePointer_530F90(), func(sp *spellsDuration, record *server.DurSpell) int32 {
				return server.SpellManaBombCreate530F90(record, sp.manaBombRuntime530F90())
			}},
			update: durationStep{legacy.SpellManaBombUpdatePointer_5310C0(), func(sp *spellsDuration, record *server.DurSpell) int32 {
				return server.SpellManaBombUpdate5310C0(record, sp.manaBombRuntime530F90())
			}},
			destroy: durationCleanup{legacy.SpellManaBombDestroyPointer_531290(), func(sp *spellsDuration, record *server.DurSpell) {
				server.SpellManaBombDestroy531290(record, sp.manaBombRuntime530F90())
			}},
		},
		{
			ids: []spell.ID{spell.SPELL_PLASMA},
			create: durationStep{legacy.SpellPlasmaCreatePointer_531580(), func(sp *spellsDuration, record *server.DurSpell) int32 {
				return server.SpellPlasmaCreate531580(record, sp.plasmaRuntime531580())
			}},
			update: durationStep{legacy.SpellPlasmaUpdatePointer_531600(), func(sp *spellsDuration, record *server.DurSpell) int32 {
				return server.SpellPlasmaUpdate531600(record, sp.plasmaRuntime531580())
			}},
			destroy: durationCleanup{legacy.SpellPlasmaDestroyPointer_5319E0(), func(sp *spellsDuration, record *server.DurSpell) {
				server.SpellPlasmaDestroy5319E0(record, sp.plasmaRuntime531580())
			}},
		},
		{
			ids: []spell.ID{spell.SPELL_OVAL_SHIELD},
			create: durationStep{legacy.SpellOvalShieldCreatePointer_531490(), func(sp *spellsDuration, record *server.DurSpell) int32 {
				return sp.s.S().SpellOvalShieldCreate531490(record, ovalShieldRuntime531490())
			}},
			update: durationStep{legacy.SpellOvalShieldUpdatePointer_5314F0(), func(sp *spellsDuration, record *server.DurSpell) int32 {
				return sp.s.S().SpellOvalShieldUpdate5314F0(record)
			}},
			destroy: durationCleanup{legacy.SpellOvalShieldDestroyPointer_531560(), func(sp *spellsDuration, record *server.DurSpell) {
				sp.s.S().SpellOvalShieldDestroy531560(record, ovalShieldRuntime531490())
			}},
		},
		{
			ids: []spell.ID{
				spell.SPELL_SUMMON_BAT,
				spell.SPELL_SUMMON_BLACK_BEAR,
				spell.SPELL_SUMMON_BEAR,
				spell.SPELL_SUMMON_BEHOLDER,
				spell.SPELL_SUMMON_CARNIVOROUS_PLANT,
				spell.SPELL_SUMMON_ALBINO_SPIDER,
				spell.SPELL_SUMMON_SMALL_ALBINO_SPIDER,
				spell.SPELL_SUMMON_EVIL_CHERUB,
				spell.SPELL_SUMMON_EMBER_DEMON,
				spell.SPELL_SUMMON_GHOST,
				spell.SPELL_SUMMON_GIANT_LEECH,
				spell.SPELL_SUMMON_IMP,
				spell.SPELL_SUMMON_MECHANICAL_FLYER,
				spell.SPELL_SUMMON_MECHANICAL_GOLEM,
				spell.SPELL_SUMMON_MIMIC,
				spell.SPELL_SUMMON_OGRE,
				spell.SPELL_SUMMON_OGRE_BRUTE,
				spell.SPELL_SUMMON_OGRE_WARLORD,
				spell.SPELL_SUMMON_SCORPION,
				spell.SPELL_SUMMON_SHADE,
				spell.SPELL_SUMMON_SKELETON,
				spell.SPELL_SUMMON_SKELETON_LORD,
				spell.SPELL_SUMMON_SPIDER,
				spell.SPELL_SUMMON_SMALL_SPIDER,
				spell.SPELL_SUMMON_SPITTING_SPIDER,
				spell.SPELL_SUMMON_STONE_GOLEM,
				spell.SPELL_SUMMON_TROLL,
				spell.SPELL_SUMMON_URCHIN,
				spell.SPELL_SUMMON_WASP,
				spell.SPELL_SUMMON_WILLOWISP,
				spell.SPELL_SUMMON_WOLF,
				spell.SPELL_SUMMON_BLACK_WOLF,
				spell.SPELL_SUMMON_WHITE_WOLF,
				spell.SPELL_SUMMON_ZOMBIE,
				spell.SPELL_SUMMON_VILE_ZOMBIE,
				spell.SPELL_SUMMON_DEMON,
				spell.SPELL_SUMMON_LICH,
				spell.SPELL_SUMMON_DRYAD,
				spell.SPELL_SUMMON_URCHIN_SHAMAN,
			},
			create: durationStep{legacy.SpellSummonCreatePointer_500DA0(), func(_ *spellsDuration, record *server.DurSpell) int32 {
				return legacy.SummonStart500DA0(record)
			}},
			update: durationStep{legacy.SpellSummonUpdatePointer_5010D0(), func(_ *spellsDuration, record *server.DurSpell) int32 {
				return legacy.SummonFinish5010D0(record)
			}},
			destroy: durationCleanup{legacy.SpellSummonDestroyPointer_5011C0(), func(_ *spellsDuration, record *server.DurSpell) {
				legacy.SummonCancel5011C0(record)
			}},
		},
		{
			ids: []spell.ID{spell.SPELL_SWAP},
			create: durationStep{legacy.SpellSwapCreatePointer_530CA0(), func(sp *spellsDuration, record *server.DurSpell) int32 {
				return sp.s.SpellSwapCreate530CA0(record)
			}},
			update: durationStep{legacy.SpellSwapUpdatePointer_530D30(), func(sp *spellsDuration, record *server.DurSpell) int32 {
				return sp.s.SpellSwapUpdate530D30(record)
			}},
		},
		{
			ids: []spell.ID{spell.SPELL_TAG},
			create: durationStep{legacy.SpellTagCreatePointer_530160(), func(sp *spellsDuration, record *server.DurSpell) int32 {
				return sp.s.S().SpellTagCreate530160(record)
			}},
			update: durationStep{legacy.SpellTagUpdatePointer_530250(), func(_ *spellsDuration, record *server.DurSpell) int32 {
				return server.SpellTagUpdate530250(record)
			}},
			destroy: durationCleanup{legacy.SpellTagDestroyPointer_530270(), func(sp *spellsDuration, record *server.DurSpell) {
				sp.s.S().SpellTagDestroy530270(record)
			}},
		},
		{
			ids: []spell.ID{
				spell.SPELL_TELEPORT_OTHER_TO_MARK_1,
				spell.SPELL_TELEPORT_OTHER_TO_MARK_2,
				spell.SPELL_TELEPORT_OTHER_TO_MARK_3,
				spell.SPELL_TELEPORT_OTHER_TO_MARK_4,
				spell.SPELL_TELEPORT_TO_MARK_1,
				spell.SPELL_TELEPORT_TO_MARK_2,
				spell.SPELL_TELEPORT_TO_MARK_3,
				spell.SPELL_TELEPORT_TO_MARK_4,
			},
			create: durationStep{legacy.SpellTeleportToMarkCreatePointer_5305D0(), func(sp *spellsDuration, record *server.DurSpell) int32 {
				return server.SpellTeleportToMarkCreate5305D0(record, sp.teleportToMarkRuntime5305D0())
			}},
			update: durationStep{legacy.SpellTeleportToMarkUpdatePointer_530650(), func(sp *spellsDuration, record *server.DurSpell) int32 {
				return server.SpellTeleportToMarkUpdate530650(record, sp.teleportToMarkRuntime5305D0())
			}},
		},
		{
			ids: []spell.ID{spell.SPELL_TELEPORT_POP},
			create: durationStep{legacy.SpellTeleportPopCreatePointer_530820(), func(sp *spellsDuration, record *server.DurSpell) int32 {
				return server.SpellTeleportPopCreate530820(record, sp.teleportPopRuntime530820())
			}},
			update: durationStep{legacy.SpellTeleportPopUpdatePointer_530880(), func(sp *spellsDuration, record *server.DurSpell) int32 {
				return server.SpellTeleportPopUpdate530880(record, sp.teleportPopRuntime530820())
			}},
		},
		{
			ids: []spell.ID{spell.SPELL_TELEPORT_TO_TARGET},
			create: durationStep{legacy.SpellTeleportToTargetCreatePointer_530A30(), func(sp *spellsDuration, record *server.DurSpell) int32 {
				return server.SpellTeleportToTargetCreate530A30(record, sp.teleportToTargetRuntime530A30())
			}},
			update: durationStep{legacy.SpellTeleportToTargetUpdatePointer_530B70(), func(sp *spellsDuration, record *server.DurSpell) int32 {
				return server.SpellTeleportToTargetUpdate530B70(record, sp.teleportToTargetRuntime530A30())
			}},
		},
		{
			ids: []spell.ID{spell.SPELL_WALL},
			create: durationStep{legacy.SpellWallCreatePointer_4FFA90(), func(_ *spellsDuration, record *server.DurSpell) int32 {
				return int32(legacy.Nox_xxx_spellWallCreate_4FFA90(record))
			}},
			update: durationStep{legacy.SpellWallUpdatePointer_500070(), func(_ *spellsDuration, record *server.DurSpell) int32 {
				return int32(legacy.Nox_xxx_spellWallUpdate_500070(record))
			}},
			destroy: durationCleanup{legacy.SpellWallDestroyPointer_500080(), func(_ *spellsDuration, record *server.DurSpell) {
				legacy.Nox_xxx_spellWallDestroy_500080(record)
			}},
		},
	})
}
