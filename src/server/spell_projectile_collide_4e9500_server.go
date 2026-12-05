package server

import (
	"unsafe"

	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/sound"
)

// SpellProjectileCollideRuntime4E9500 supplies high-level effects owned by
// the main game runtime. All object and update-data access remains native-width
// inside the server package.
type SpellProjectileCollideRuntime4E9500 struct {
	CheckDirection  func(types.Pointf, int16, types.Pointf) int32
	ChangeOwner     func(*Object, *Object)
	SetPlayerState  func(*Object, PlayerState) bool
	SpellAccept     func(spell.ID, *Object, *Object, *Object, *SpellAcceptArg, int) bool
	DelayedDelete   func(*Object)
	InversionEffect unsafe.Pointer
}

type spellProjectileNativeDeps4E9500 struct {
	runtime          SpellProjectileCollideRuntime4E9500
	randomInt        func(int32, int32) int32
	playerAnimFrames func(int32) (int32, int32)
	audio            func(uint32, *Object)
}

// spellProjectileWallReflect57B810 reproduces the collision-normal reflection
// used by the nil-other branch. The product is evaluated without a binary32
// spill, matching the x87 compare in GAME.EXE.
func spellProjectileWallReflect57B810(collision *types.Pointf, projectile *Object) {
	ReflectVelocityNative57B810(collision, &projectile.HorizontalVelocity)
}

// spellProjectileReflect4E0A70 keeps the original separate x87 operations
// and binary32 stores. Gameplay uses 53-bit precision and rounding toward zero.
func spellProjectileReflect4E0A70(projectile, other *Object) {
	load := objectForceMemory32_52DF80
	store := experienceSpill32TowardZero
	add, subtract := objectForceAdd53_52DF80, objectForceSub53_52DF80
	multiply, divide := objectForceMul53_52DF80, objectForceDiv53_52DF80
	dx := subtract(load(projectile.WorldPosition.X), load(other.WorldPosition.X))
	dy := subtract(load(projectile.WorldPosition.Y), load(other.WorldPosition.Y))
	direction := projectile.FacingDirection + 128
	projectile.FacingDirection = direction

	negativeY := load(store(-dy))
	squared := add(multiply(dy, dy), multiply(dx, dx))
	length := monsterMoveForceSqrtChop53_50D50C(squared)
	denominator := load(store(add(length, float64(float32(0.1)))))
	velocityX, velocityY := load(projectile.HorizontalVelocity.X), load(projectile.HorizontalVelocity.Y)
	projection := divide(add(multiply(dy, velocityY), multiply(dx, velocityX)), denominator)
	parallelX := load(store(divide(multiply(projection, dx), denominator)))
	parallelY := load(store(divide(multiply(projection, dy), denominator)))
	orthogonal := divide(add(multiply(negativeY, velocityX), multiply(dx, velocityY)), denominator)
	orthogonalX := load(store(divide(multiply(orthogonal, negativeY), denominator)))
	orthogonalY := divide(multiply(dx, orthogonal), denominator)
	projectile.HorizontalVelocity.X = store(subtract(orthogonalX, parallelX))
	projectile.HorizontalVelocity.Y = store(subtract(orthogonalY, parallelY))

	if int16(direction) >= 256 {
		projectile.FacingDirection = direction - 256
	}
	projectile.NextPosition = projectile.PreviousPosition
}

// SpellProjectileReflect4E0A70 exposes the native-pointer projectile
// reflection shared by spell collisions and PlayerDamage shield blocks.
func SpellProjectileReflect4E0A70(projectile, other *Object) {
	spellProjectileReflect4E0A70(projectile, other)
}

func spellProjectileInversionNative4FA4F0(
	target, projectile *Object,
	inversionEffect unsafe.Pointer,
) int32 {
	return spellProjectileInversion4FA4F0(target, projectile, spellProjectileInversionHooks4FA4F0[
		*Object,
		*Object,
		*ModifierInitData,
		*ModifierEff,
		unsafe.Pointer,
	]{
		firstItem: func(obj *Object) *Object {
			return obj.InvFirstItem
		},
		loadFlags: func(item *Object) uint32 {
			return uint32(item.ObjFlags)
		},
		loadClass: func(item *Object) uint32 {
			return uint32(item.ObjClass)
		},
		loadInitData: func(item *Object) *ModifierInitData {
			return (*ModifierInitData)(item.InitData)
		},
		loadModifier: func(data *ModifierInitData, slot int) *ModifierEff {
			return data.Modifiers[slot]
		},
		loadDefendCollide: func(modifier *ModifierEff) unsafe.Pointer {
			return modifier.DefendCollide.Callback
		},
		inversionEffect: inversionEffect,
		findParent:      (*Object).FindOwnerChainPlayer,
		loadInversionStrength: func(modifier *ModifierEff) int32 {
			return modifier.DefendCollide.IntArg
		},
		nextItem: func(item *Object) *Object {
			return item.InvNextItem
		},
	})
}

// spellProjectilePlayerActionNative4E9500 covers every fixed state mapping in
// GAME.EXE 004FA2B0 plus state 13's great-sword result. The collision path can
// reach state 13 only when SetPlayerState rejects the requested 18..20 state;
// otherwise it reaches the three fixed mappings below.
func spellProjectilePlayerActionNative4E9500(obj *Object) int32 {
	update := (*PlayerUpdateData)(obj.UpdateData)
	switch update.State {
	case PlayerStateWalk:
		return 4
	case PlayerStateCastSpell, PlayerStateChannelSpell:
		return 21
	case PlayerStateDying:
		return 1
	case PlayerStateDead:
		return 2
	case PlayerStateRun:
		return 6
	case PlayerStateJump:
		return 3
	case PlayerStateIdle:
		if update.Player.WeaponEquip&spellProjectileGreatSwordMask4E9500 != 0 {
			return 38
		}
		return 0
	case PlayerStateRaiseShield, PlayerStateShieldRaised, PlayerStateLowerShield:
		return 40
	case PlayerStateGreatSwordBlockLeft:
		return 48
	case PlayerStateGreatSwordBlockRight:
		return 49
	case PlayerStateGreatSwordParry:
		return 47
	case PlayerStateStaffBlock:
		return 30
	case PlayerStateElectricZap:
		return 50
	case PlayerStateTalk:
		return 19
	case PlayerStateShakeFist:
		return 20
	case PlayerStateLaugh:
		return 15
	case PlayerStatePointStart, PlayerStatePoint, PlayerStatePointEnd:
		return 16
	case PlayerStateRecoil:
		return 52
	case PlayerStateHarpoonThrow:
		return 54
	default:
		return 0
	}
}

func spellProjectileCollideNative4E9500(
	projectile, other *Object,
	collision *types.Pointf,
	deps spellProjectileNativeDeps4E9500,
) {
	spellProjectileCollide4E9500(projectile, other, collision, spellProjectileCollideHooks4E9500[
		*Object,
		*SpellProjectileUpdateData,
		*PlayerUpdateData,
		*Player,
		*types.Pointf,
	]{
		loadProjectileUpdate: func(obj *Object) *SpellProjectileUpdateData {
			return (*SpellProjectileUpdateData)(obj.UpdateData)
		},
		wallReflect: spellProjectileWallReflect57B810,
		loadFlags: func(obj *Object) uint32 {
			return uint32(obj.ObjFlags)
		},
		loadClassLow: func(obj *Object) uint8 {
			return uint8(obj.ObjClass)
		},
		loadPlayerUpdate: func(obj *Object) *PlayerUpdateData {
			return (*PlayerUpdateData)(obj.UpdateData)
		},
		loadPlayerState: func(update *PlayerUpdateData) uint8 {
			return uint8(update.State)
		},
		loadDirection: func(obj *Object) int16 {
			return int16(obj.FacingDirection)
		},
		checkPrevious: func(target *Object, direction int32, projectile *Object) int32 {
			return deps.runtime.CheckDirection(target.WorldPosition, int16(direction), projectile.PreviousPosition)
		},
		audio:             deps.audio,
		projectileReflect: spellProjectileReflect4E0A70,
		changeOwner:       deps.runtime.ChangeOwner,
		loadPlayer: func(update *PlayerUpdateData) *Player {
			return update.Player
		},
		loadWeaponEquip: func(player *Player) uint32 {
			return player.WeaponEquip
		},
		randomInt: deps.randomInt,
		setPlayerState: func(obj *Object, state int32) {
			_ = deps.runtime.SetPlayerState(obj, PlayerState(state))
		},
		mapPlayerAction:  spellProjectilePlayerActionNative4E9500,
		playerAnimFrames: deps.playerAnimFrames,
		storeAnimFrame: func(update *PlayerUpdateData, frame uint8) {
			update.AnimationFrame = frame
		},
		checkInversion: func(target, projectile *Object) int32 {
			return spellProjectileInversionNative4FA4F0(target, projectile, deps.runtime.InversionEffect)
		},
		hasEnchant: func(obj *Object, enchant uint32) int32 {
			if obj.HasEnchant(EnchantID(enchant)) {
				return 1
			}
			return 0
		},
		checkCurrent: func(target *Object, direction int32, projectile *Object) int32 {
			return deps.runtime.CheckDirection(target.WorldPosition, int16(direction), projectile.WorldPosition)
		},
		loadTarget: func(update *SpellProjectileUpdateData) *Object {
			return update.Target
		},
		loadLevel: func(update *SpellProjectileUpdateData) int32 {
			return int32(update.Level)
		},
		loadOwner: func(update *SpellProjectileUpdateData) *Object {
			return update.Owner
		},
		loadSource: func(update *SpellProjectileUpdateData) *Object {
			return update.Source
		},
		loadSpell: func(update *SpellProjectileUpdateData) int32 {
			return int32(update.SpellID)
		},
		spellAccept: func(spellID int32, source, owner, projectile, target *Object, level int32) int32 {
			arg := SpellAcceptArg{Obj: target}
			if deps.runtime.SpellAccept(spell.ID(spellID), source, owner, projectile, &arg, int(level)) {
				return 1
			}
			return 0
		},
		delayedDelete: deps.runtime.DelayedDelete,
	})
}

// SpellProjectileCollide4E9500 binds the original collision callback to
// native-width Object, PlayerUpdateData, Player, modifier and spell records.
func (s *Server) SpellProjectileCollide4E9500(
	projectile, other *Object,
	collision *types.Pointf,
	runtime SpellProjectileCollideRuntime4E9500,
) {
	spellProjectileCollideNative4E9500(projectile, other, collision, spellProjectileNativeDeps4E9500{
		runtime: runtime,
		randomInt: func(minimum, maximum int32) int32 {
			return int32(s.Rand.Logic.IntClamp(int(minimum), int(maximum)))
		},
		playerAnimFrames: func(action int32) (int32, int32) {
			first, last := s.PlayerAnimFrames(int(action))
			return int32(first), int32(last)
		},
		audio: func(id uint32, obj *Object) {
			s.Audio.EventObj(sound.ID(id), obj, 0, 0)
		},
	})
}
