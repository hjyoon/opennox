package server

const (
	playerSpellStaffMask_4FA337 = uint32(0x047F0000)
	staffStrikeUseFlag          = uint8(0x02) // GAME.EXE 004FA34A reads the use data for the staff strike/blast choice.
	playerCarriedFlagEquipBit   = uint32(1 << 0)
	playerGreatSwordEquipBit    = uint32(1 << 10)
)

// playerActionStateHooks4FA2B0 exposes every observable load and call in
// GAME.EXE 004FA2B0 without assuming the width or layout of an Object pointer.
type playerActionStateHooks4FA2B0[O, U, P, W, D any] struct {
	loadUpdateData             func(O) U
	loadState                  func(U) uint8
	isAbilityActive            func(O, Ability) bool
	isWarcryActive             func(O, Ability) bool
	loadPlayer                 func(U) P
	loadWeaponEquip            func(P) uint32
	loadEquippedWeapon         func(U) W
	loadWeaponUseData          func(W) D
	loadWeaponFlags            func(D) uint8
	loadUnarmedAttackAnimation func(P) uint8
	weaponAnimation            func(uint32) int32
}

// playerWeaponAnimation4FA280 preserves GAME.EXE 004FA280: it scans weapon
// bits 2 through 26 in ascending order and returns the full table entry for
// the first set bit.
func playerWeaponAnimation4FA280(weaponMask uint32, loadAnimation func(bit int) uint32) int32 {
	for bit := 2; bit < PlayerWeaponCnt; bit++ {
		if weaponMask&(uint32(1)<<bit) != 0 {
			return int32(loadAnimation(bit))
		}
	}
	return PlayerAnimIdle
}

// playerActionState4FA2B0 preserves GAME.EXE 004FA2B0, including ability
// priority, short-circuit order, and conditional pointer dereferences. The
// original function does not validate unit/update/player/weapon/use-data
// pointers, so those fault contracts deliberately remain with the hooks.
func playerActionState4FA2B0[O, U, P, W, D any](
	unit O,
	hooks playerActionStateHooks4FA2B0[O, U, P, W, D],
) int32 {
	update := hooks.loadUpdateData(unit)
	switch PlayerState(hooks.loadState(update)) {
	case PlayerStateWalk:
		return PlayerAnimWalk
	case PlayerStateAttack, PlayerStateBowRecovery, PlayerStateChannelWeaponSpell:
		if hooks.isAbilityActive(unit, AbilityWarcry) && hooks.isWarcryActive(unit, AbilityWarcry) {
			return PlayerAnimWarcry
		}
		if hooks.isAbilityActive(unit, AbilityBerserk) {
			return PlayerAnimBerserkerCharge
		}
		player := hooks.loadPlayer(update)
		weaponMask := hooks.loadWeaponEquip(player)
		if weaponMask&playerSpellStaffMask_4FA337 != 0 {
			weapon := hooks.loadEquippedWeapon(update)
			useData := hooks.loadWeaponUseData(weapon)
			flags := hooks.loadWeaponFlags(useData)
			if flags&staffStrikeUseFlag != 0 {
				return PlayerAnimStaffStrike
			}
			return PlayerAnimStaffSpellBlast
		}
		if weaponMask == 0 || weaponMask == playerCarriedFlagEquipBit {
			if unarmedAnimation := hooks.loadUnarmedAttackAnimation(player); unarmedAnimation != 0 {
				return int32(unarmedAnimation)
			}
		}
		return hooks.weaponAnimation(weaponMask)
	case PlayerStateCastSpell, PlayerStateChannelSpell:
		return PlayerAnimCastSpell
	case PlayerStateDying:
		return PlayerAnimDie
	case PlayerStateDead:
		return PlayerAnimDead
	case PlayerStateRun:
		return PlayerAnimRun
	case PlayerStateJump:
		return PlayerAnimJump
	case PlayerStateIdle:
		player := hooks.loadPlayer(update)
		if hooks.loadWeaponEquip(player)&playerGreatSwordEquipBit != 0 {
			return PlayerAnimGreatSwordIdle
		}
		return PlayerAnimIdle
	case PlayerStateRaiseShield, PlayerStateShieldRaised, PlayerStateLowerShield:
		return PlayerAnimRaiseShield
	case PlayerStateGreatSwordBlockLeft:
		return PlayerAnimGreatSwordBlockRight
	case PlayerStateGreatSwordBlockRight:
		return PlayerAnimGreatSwordBlockDown
	case PlayerStateGreatSwordParry:
		return PlayerAnimGreatSwordBlockLeft
	case PlayerStateStaffBlock:
		return PlayerAnimStaffBlock
	case PlayerStateElectricZap:
		return PlayerAnimElectricZap
	case PlayerStateTalk:
		return PlayerAnimTalk
	case PlayerStateShakeFist:
		return PlayerAnimTaunt
	case PlayerStateLaugh:
		return PlayerAnimLaugh
	case PlayerStatePointStart, PlayerStatePoint, PlayerStatePointEnd:
		return PlayerAnimPoint
	case PlayerStateRecoil:
		return PlayerAnimRecoil
	case PlayerStateHarpoonThrow:
		return PlayerAnimHarpoonThrow
	default:
		return PlayerAnimIdle
	}
}
