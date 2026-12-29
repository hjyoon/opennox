package server

import (
	"github.com/opennox/libs/spell"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

type monsterAutoSpellsKind54C0C0 uint8

const (
	monsterAutoSpellsDefault54C0C0 monsterAutoSpellsKind54C0C0 = iota
	monsterAutoSpellsUrchinShaman54C0C0
	monsterAutoSpellsWizard54C0C0
	monsterAutoSpellsBeholder54C0C0
	monsterAutoSpellsLich54C0C0
	monsterAutoSpellsLichLord54C0C0
	monsterAutoSpellsDemon54C0C0
	monsterAutoSpellsWizardGreen54C0C0
	monsterAutoSpellsWillOWisp54C0C0
)

func setMonsterAutoSpellsInitialized54C0C0(update *MonsterUpdateData) {
	update.UseDefaultSpells = update.UseDefaultSpells&^0xff | 1
}

// monsterAutoSpells54C0C0 preserves the type-specific writes from
// GAME.EXE 0054C0C0..0054C474 using the native MonsterUpdateData layout.
// The original writes only the low byte of UseDefaultSpells and returns a short whose
// incidental value differs between branches, so both details stay explicit.
func monsterAutoSpells54C0C0(
	typeInd uint16,
	kind monsterAutoSpellsKind54C0C0,
	update *MonsterUpdateData,
	tickRate func() uint32,
	isQuest func() bool,
) uint16 {
	ret := typeInd
	switch kind {
	case monsterAutoSpellsUrchinShaman54C0C0:
		update.SpellPower = 2
		update.SpellFlags[spell.SPELL_INVERSION] = 0x08000000
		update.InversionCooldownMin = 0
		update.InversionCooldownMax = uint16(tickRate() >> 1)
		update.SpellFlags[spell.SPELL_CONFUSE] = 0x20000000
		update.OffensiveSpellCooldownMin = uint16(3 * tickRate())
		maxOffensiveRate := tickRate()
		update.RelatedSpellCooldownMin = 0
		update.OffensiveSpellCooldownMax = uint16(5 * maxOffensiveRate)
		update.SpellFlags[spell.SPELL_PIXIE_SWARM] = 0x40000000
		update.SpellFlags[spell.SPELL_METEOR] = 0x40000000
		maxRelatedRate := tickRate()
		update.SpellFlags[spell.SPELL_PUSH] = 0x80000000
		update.RelatedSpellCooldownMax = uint16(3 * maxRelatedRate)
		update.RetreatSpellCooldownMin = uint16(tickRate())
		lastRate := tickRate()
		setMonsterAutoSpellsInitialized54C0C0(update)
		update.RetreatSpellCooldownMax = uint16(3 * lastRate)
		return uint16(lastRate)
	case monsterAutoSpellsWizard54C0C0:
		update.SpellPower = 3
		update.SpellFlags[spell.SPELL_COUNTERSPELL] = 0x08000000
		update.SpellFlags[spell.SPELL_INVERSION] = 0x08000000
		update.SpellFlags[spell.SPELL_INVISIBILITY] = 0x10000000
		update.SpellFlags[spell.SPELL_SLOW] = 0x20000000
		update.SpellFlags[spell.SPELL_FIREBALL] = 0x40000000
		update.SpellFlags[spell.SPELL_MAGIC_MISSILE] = 0x40000000
		update.SpellFlags[spell.SPELL_CHAIN_LIGHTNING] = 0x40000000
		update.SpellFlags[spell.SPELL_LIGHTNING] = 0x40000000
		update.SpellFlags[spell.SPELL_BLINK] = 0x80000000
		ret = 0
	case monsterAutoSpellsBeholder54C0C0:
		update.SpellPower = 3
		update.SpellFlags[spell.SPELL_LIGHTNING] = 0x40000000
		if !isQuest() {
			update.SpellFlags[spell.SPELL_BLINK] = 0x80000000
			ret = 0
		} else {
			ret = 1
		}
	case monsterAutoSpellsLich54C0C0:
		update.SpellPower = 3
		update.SpellFlags[spell.SPELL_COUNTERSPELL] = 0x08000000
		update.SpellFlags[spell.SPELL_INVERSION] = 0x08000000
		update.SpellFlags[spell.SPELL_SHOCK] = 0x10000000
		update.SpellFlags[spell.SPELL_SLOW] = 0x20000000
		update.SpellFlags[spell.SPELL_FUMBLE] = 0x20000000
		update.SpellFlags[spell.SPELL_INVISIBILITY] = 0x80000000
		update.SpellFlags[spell.SPELL_FIREBALL] = 0x40000000
		update.SpellFlags[spell.SPELL_CHAIN_LIGHTNING] = 0x40000000
		update.SpellFlags[spell.SPELL_LIGHTNING] = 0x40000000
		ret = 0
	case monsterAutoSpellsLichLord54C0C0:
		update.SpellPower = 3
		update.SpellFlags[spell.SPELL_COUNTERSPELL] = 0x08000000
		update.SpellFlags[spell.SPELL_INVERSION] = 0x08000000
		update.SpellFlags[spell.SPELL_SHOCK] = 0x10000000
		update.RelatedSpellCooldownMin = uint16(3 * tickRate())
		lastRate := tickRate()
		update.SpellFlags[spell.SPELL_FORCE_OF_NATURE] = 0x40000000
		update.SpellFlags[spell.SPELL_INVISIBILITY] = 0x80000000
		setMonsterAutoSpellsInitialized54C0C0(update)
		update.RelatedSpellCooldownMax = uint16(5 * lastRate)
		return uint16(lastRate)
	case monsterAutoSpellsDemon54C0C0:
		update.SpellPower = 3
		update.SpellFlags[spell.SPELL_COUNTERSPELL] = 0x08000000
		update.SpellFlags[spell.SPELL_STUN] = 0x20000000
		update.SpellFlags[spell.SPELL_FIREBALL] = 0x40000000
		update.SpellFlags[spell.SPELL_CLEANSING_FLAME] = 0x40000000
		update.SpellFlags[spell.SPELL_INVISIBILITY] = 0x80000000
		ret = 0
	case monsterAutoSpellsWizardGreen54C0C0:
		update.SpellPower = 3
		update.SpellFlags[spell.SPELL_INVERSION] = 0x08000000
		update.SpellFlags[spell.SPELL_CONFUSE] = 0x20000000
		update.SpellFlags[spell.SPELL_PIXIE_SWARM] = 0x40000000
		update.SpellFlags[spell.SPELL_POISON] = 0x40000000
		update.SpellFlags[spell.SPELL_MAGIC_MISSILE] = 0x40000000
		update.SpellFlags[spell.SPELL_BLINK] = 0x80000000
		ret = 0
	case monsterAutoSpellsWillOWisp54C0C0:
		update.SpellPower = 3
		update.SpellFlags[spell.SPELL_CHAIN_LIGHTNING] = 0x40000000
	}
	setMonsterAutoSpellsInitialized54C0C0(update)
	return ret
}

func (s *Server) monsterAutoSpellsKind54C0C0(typeInd uint16) monsterAutoSpellsKind54C0C0 {
	match := func(id string) bool {
		ind := s.Types.IndByID(id)
		return ind != 0 && uint16(ind) == typeInd
	}
	switch {
	case match("UrchinShaman"):
		return monsterAutoSpellsUrchinShaman54C0C0
	case match("Wizard"), match("WizardWhite"):
		return monsterAutoSpellsWizard54C0C0
	case match("Beholder"):
		return monsterAutoSpellsBeholder54C0C0
	case match("Lich"):
		return monsterAutoSpellsLich54C0C0
	case match("LichLord"):
		return monsterAutoSpellsLichLord54C0C0
	case match("Demon"):
		return monsterAutoSpellsDemon54C0C0
	case match("WizardGreen"):
		return monsterAutoSpellsWizardGreen54C0C0
	case match("WillOWisp"):
		return monsterAutoSpellsWillOWisp54C0C0
	default:
		return monsterAutoSpellsDefault54C0C0
	}
}

// MonsterAutoSpells54C0C0 binds the restored writes to a native monster
// object. This avoids reading Object.UpdateData at the PE32 +748 slot on
// 64-bit targets.
func (s *Server) MonsterAutoSpells54C0C0(unit *Object) uint16 {
	if unit == nil {
		return 0
	}
	update := unit.UpdateDataMonster()
	typeInd := unit.TypeInd
	return monsterAutoSpells54C0C0(
		typeInd,
		s.monsterAutoSpellsKind54C0C0(typeInd),
		update,
		s.TickRate,
		func() bool { return s.GameFlags.Flags_5D53A4.Has(noxflags.GameModeQuest) },
	)
}
