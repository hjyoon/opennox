package server

import (
	"unsafe"

	"github.com/opennox/libs/spell"
)

const playerBotSpellFlagsOffset4FABC0 = unsafe.Offsetof(MonsterUpdateData{}.SpellFlags)

// The original signed index addresses a word at 24*(index+23). Preserve
// every read inside its 2200-byte monster record when native pointer fields
// and AI stack items expand. Pointer-valued slots must compare the full word.
// Indices outside that original record are invalid memory accesses; indexing
// this table faults instead of manufacturing a valid player state.
var playerBotActionWords4FABC0 = [92]struct {
	offset  uintptr
	pointer bool
}{
	0:  {unsafe.Offsetof(MonsterUpdateData{}.CurrentPolygonID) + 0, false},
	1:  {unsafe.Offsetof(MonsterUpdateData{}.DetailedPathPoints) + 12, false},
	2:  {unsafe.Offsetof(MonsterUpdateData{}.DetailedPathPoints) + 36, false},
	3:  {unsafe.Offsetof(MonsterUpdateData{}.DetailedPathPoints) + 60, false},
	4:  {unsafe.Offsetof(MonsterUpdateData{}.DetailedPathPoints) + 84, false},
	5:  {unsafe.Offsetof(MonsterUpdateData{}.DetailedPathPoints) + 108, false},
	6:  {unsafe.Offsetof(MonsterUpdateData{}.DetailedPathPoints) + 132, false},
	7:  {unsafe.Offsetof(MonsterUpdateData{}.DetailedPathPoints) + 156, false},
	8:  {unsafe.Offsetof(MonsterUpdateData{}.DetailedPathPoints) + 180, false},
	9:  {unsafe.Offsetof(MonsterUpdateData{}.DetailedPathPoints) + 204, false},
	10: {unsafe.Offsetof(MonsterUpdateData{}.DetailedPathPoints) + 228, false},
	11: {unsafe.Offsetof(MonsterUpdateData{}.DetailedPathPoints) + 252, false},
	12: {unsafe.Offsetof(MonsterUpdateData{}.ReservedActionWord120) + 0, false},
	13: {unsafe.Offsetof(MonsterUpdateData{}.Waypoints) + 3*unsafe.Sizeof(uintptr(0)), true},
	14: {unsafe.Offsetof(MonsterUpdateData{}.Waypoints) + 9*unsafe.Sizeof(uintptr(0)), true},
	15: {unsafe.Offsetof(MonsterUpdateData{}.Waypoints) + 15*unsafe.Sizeof(uintptr(0)), true},
	16: {unsafe.Offsetof(MonsterUpdateData{}.HomePosition) + 4, false},
	17: {unsafe.Offsetof(MonsterUpdateData{}.HeardSoundScore) + 0, false},
	18: {unsafe.Offsetof(MonsterUpdateData{}.HealthSamples) + 20, false},
	19: {unsafe.Offsetof(MonsterUpdateData{}.HealthSamples) + 44, false},
	20: {unsafe.Offsetof(MonsterUpdateData{}.AnimationFrameCount) + 0, false},
	21: {unsafe.Offsetof(MonsterUpdateData{}.MoveProgressYBits) + 0, false},
	47: {unsafe.Offsetof(MonsterUpdateData{}.Stamina) + 0, false},
	48: {unsafe.Offsetof(MonsterUpdateData{}.SightTargets) + 5*unsafe.Sizeof(uintptr(0)), true},
	49: {unsafe.Offsetof(MonsterUpdateData{}.SightTargets) + 11*unsafe.Sizeof(uintptr(0)), true},
	50: {unsafe.Offsetof(MonsterUpdateData{}.PreviousEnemyNetCode) + 0, false},
	51: {unsafe.Offsetof(MonsterUpdateData{}.ScriptLookingForEnemy) + 0, false},
	52: {unsafe.Offsetof(MonsterUpdateData{}.ScriptIsHit) + 0, false},
	53: {unsafe.Offsetof(MonsterUpdateData{}.ScriptCollision) + 0, false},
	54: {unsafe.Offsetof(MonsterUpdateData{}.ScriptLostEnemy) + 0, false},
	55: {unsafe.Offsetof(MonsterUpdateData{}.SpellAimAccuracy) + 0, false},
	56: {unsafe.Offsetof(MonsterUpdateData{}.ResumeLevel) + 0, false},
	57: {unsafe.Offsetof(MonsterUpdateData{}.EscortTargetName) + 4, false},
	58: {unsafe.Offsetof(MonsterUpdateData{}.EscortTargetName) + 28, false},
	59: {unsafe.Offsetof(MonsterUpdateData{}.EscortTargetName) + 52, false},
	60: {unsafe.Offsetof(MonsterUpdateData{}.StatusFlags) + 0, false},
	61: {unsafe.Offsetof(MonsterUpdateData{}.OffensiveSpellCooldownMin) + 0, false},
	62: {playerBotSpellFlagsOffset4FABC0 + 4*uintptr(spell.SPELL_INVALID), false},
	63: {playerBotSpellFlagsOffset4FABC0 + 4*uintptr(spell.SPELL_CANCEL), false},
	64: {playerBotSpellFlagsOffset4FABC0 + 4*uintptr(spell.SPELL_CONFUSE), false},
	65: {playerBotSpellFlagsOffset4FABC0 + 4*uintptr(spell.SPELL_DETONATE), false},
	66: {playerBotSpellFlagsOffset4FABC0 + 4*uintptr(spell.SPELL_LIGHTNING), false},
	67: {playerBotSpellFlagsOffset4FABC0 + 4*uintptr(spell.SPELL_FORCE_FIELD), false},
	68: {playerBotSpellFlagsOffset4FABC0 + 4*uintptr(spell.SPELL_HASTE), false},
	69: {playerBotSpellFlagsOffset4FABC0 + 4*uintptr(spell.SPELL_LIGHT), false},
	70: {playerBotSpellFlagsOffset4FABC0 + 4*uintptr(spell.SPELL_MARK_3), false},
	71: {playerBotSpellFlagsOffset4FABC0 + 4*uintptr(spell.SPELL_MOONGLOW), false},
	72: {playerBotSpellFlagsOffset4FABC0 + 4*uintptr(spell.SPELL_POISON), false},
	73: {playerBotSpellFlagsOffset4FABC0 + 4*uintptr(spell.SPELL_PUSH), false},
	74: {playerBotSpellFlagsOffset4FABC0 + 4*uintptr(spell.SPELL_SLOW), false},
	75: {playerBotSpellFlagsOffset4FABC0 + 4*uintptr(spell.SPELL_SUMMON_BEHOLDER), false},
	76: {playerBotSpellFlagsOffset4FABC0 + 4*uintptr(spell.SPELL_SUMMON_EMBER_DEMON), false},
	77: {playerBotSpellFlagsOffset4FABC0 + 4*uintptr(spell.SPELL_SUMMON_MIMIC), false},
	78: {playerBotSpellFlagsOffset4FABC0 + 4*uintptr(spell.SPELL_SUMMON_SKELETON), false},
	79: {playerBotSpellFlagsOffset4FABC0 + 4*uintptr(spell.SPELL_SUMMON_TROLL), false},
	80: {playerBotSpellFlagsOffset4FABC0 + 4*uintptr(spell.SPELL_SUMMON_WHITE_WOLF), false},
	81: {playerBotSpellFlagsOffset4FABC0 + 4*uintptr(spell.SPELL_SUMMON_URCHIN_SHAMAN), false},
	82: {playerBotSpellFlagsOffset4FABC0 + 4*uintptr(spell.SPELL_TELEPORT_OTHER_TO_MARK_4), false},
	83: {playerBotSpellFlagsOffset4FABC0 + 4*uintptr(spell.SPELL_TELEPORT_TO_TARGET), false},
	84: {playerBotSpellFlagsOffset4FABC0 + 4*uintptr(spell.SPELL_WALL), false},
	85: {unsafe.Offsetof(MonsterUpdateData{}.SpellPower) + 0, false},
	86: {unsafe.Offsetof(MonsterUpdateData{}.EquippedWeaponPE32) + 0, false},
	87: {unsafe.Offsetof(MonsterUpdateData{}.Color) + 12, false},
	88: {unsafe.Offsetof(MonsterUpdateData{}.DialogPortraitBuf) + 6, false},
	89: {unsafe.Offsetof(MonsterUpdateData{}.DialogPortraitTailWord) + 0, false},
	90: {unsafe.Offsetof(MonsterUpdateData{}.PathTraversalNetCodes) + 20, false},
	91: {unsafe.Offsetof(MonsterUpdateData{}.LastHitCode) + 0, false},
}

// PlayerBotActionToState4FABC0 implements the raw public entry. Selected nil
// records fault before any stores, just as they do in the original function.
func (unit *Object) PlayerBotActionToState4FABC0() byte {
	monster := (*PlayerUpdateData)(unit.UpdateData).BotMonsterUpdate
	index := monster.AIStackIndex
	if index == -1 {
		return byte(PlayerStateIdle)
	}
	var action uintptr
	if index >= 0 && index < 24 {
		action = uintptr(monster.AIStack[index].Action)
	} else {
		slot := playerBotActionWords4FABC0[int(index)+23]
		address := unsafe.Add(unsafe.Pointer(monster), slot.offset)
		if slot.pointer {
			action = *(*uintptr)(address)
		} else {
			action = uintptr(*(*uint32)(address))
		}
	}
	switch action {
	case 7, 8, 10, 13, 29:
		if monster.StatusFlags&0x4000 != 0 {
			return byte(PlayerStateRun)
		}
		return byte(PlayerStateWalk)
	case 9:
		return byte(PlayerStateWalk)
	case 16, 17:
		return byte(PlayerStateAttack)
	case 18, 19, 20:
		return byte(PlayerStateCastSpell)
	case 21, 23:
		return byte(PlayerStateShieldRaised)
	case 22:
		return byte(PlayerStateLowerShield)
	case 24:
		return byte(PlayerStateRun)
	case 30:
		return byte(PlayerStateDying)
	case 31:
		return byte(PlayerStateDead)
	default:
		return byte(PlayerStateIdle)
	}
}
