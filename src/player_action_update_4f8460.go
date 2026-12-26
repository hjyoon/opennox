package opennox

import (
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/script"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

// updatePlayerActionState_4F8100 is the action-state portion of the original
// inner update at GAME.EXE 004F8460, PE32 offset 0x0F8460. The caller processes
// queued controls only when the state permits it.
func (s *Server) updatePlayerActionState_4F8100(unit *server.Object) (runMovement, movedThisTick, processControls bool) {
	update := unit.UpdateDataPlayer()
	switch update.State {
	case server.PlayerStateWalk, server.PlayerStateRun:
		runMovement, movedThisTick = s.advancePlayerMovement_4F8BC6(unit, update, update.Player)
		return runMovement, movedThisTick, true
	case server.PlayerStateAttack:
		if legacy.UpdateWeaponAttack_538960(unit) == 0 {
			// 004F8818 and 004F8847 reload the player after each callback.
			if update.Player.WeaponEquip&uint32(object.WeaponBow) != 0 {
				setPlayerState_4FA020(unit, server.PlayerStateBowRecovery)
				unit.StateFrame = s.Frame()
			} else {
				setPlayerState_4FA020(unit, server.PlayerStateIdle)
				update.Player.UnarmedAttackAnimationWord &^= 0xff
			}
		}
	case server.PlayerStateCastSpell:
		frameCount, frameDelay := s.PlayerAnimFrames(server.PlayerAnimCastSpell)
		update.AnimationFrame = uint8(s.playerActionAnimationFrame_4F8746(unit, frameDelay))
		if int(update.AnimationFrame) >= frameCount {
			update.AnimationFrame = uint8(frameCount - 1)
		}
	case server.PlayerStateDying:
		s.advanceDyingPlayer_4F8FA3(unit, update)
		return false, false, false
	case server.PlayerStateDead:
		runMovement, processControls = s.advanceDeadPlayer_4F904E(unit, update.Player)
		return runMovement, false, processControls
	case server.PlayerStateChannelSpell:
		update.AnimationFrame = 0
	case server.PlayerStateJump:
		s.advancePlayerJump_4F923E(unit)
		return false, false, false
	case server.PlayerStateIdle:
		unit.ObjFlags &^= object.FlagBelow | object.FlagAirborne
		if legacy.HasCurrentPlayerWaypoint_4F9A80(unit) != 0 {
			setPlayerState_4FA020(unit, server.PlayerStateWalk)
		}
		if noxflags.HasGame(noxflags.GameModeChat) || (update.Player.ArmorEquip&0x3000000 == 0) || legacy.Nox_xxx_monsterTestBlockShield_533E70(unit) == 0 &&
			s.Frame()-unit.StateFrame <= s.TickRate()/4 {
			return false, false, true
		}
		setPlayerState_4FA020(unit, server.PlayerStateRaiseShield)
		update.AnimationFrame = 0
	case server.PlayerStateBowRecovery:
		frameCount, _ := s.PlayerAnimFrames(server.PlayerAnimShootBow)
		update.AnimationFrame = uint8(frameCount - 1)
		if s.Frame()-unit.StateFrame > s.TickRate() {
			setPlayerState_4FA020(unit, server.PlayerStateIdle)
		}
	case server.PlayerStateRaiseShield:
		frameCount, frameDelay := s.PlayerAnimFrames(server.PlayerAnimRaiseShield)
		update.AnimationFrame = uint8(s.playerActionAnimationFrame_4F8746(unit, frameDelay))
		if int(update.AnimationFrame) >= frameCount {
			setPlayerState_4FA020(unit, server.PlayerStateShieldRaised)
			update.AnimationFrame = uint8(frameCount - 1)
		}
	case server.PlayerStateShieldRaised:
		frameCount, _ := s.PlayerAnimFrames(server.PlayerAnimRaiseShield)
		update.AnimationFrame = uint8(frameCount - 1)
	case server.PlayerStateLowerShield:
		frameCount, frameDelay := s.PlayerAnimFrames(server.PlayerAnimRaiseShield)
		// The unsigned DIV at 004F87CF feeds a signed DWORD subtraction and comparison.
		loweringFrame := int32(frameCount) - int32(s.playerActionAnimationFrame_4F8746(unit, frameDelay))
		if loweringFrame >= int32(frameCount) {
			update.AnimationFrame = uint8(frameCount - 1)
		} else {
			if loweringFrame <= 0 {
				loweringFrame = 0
				setPlayerState_4FA020(unit, server.PlayerStateIdle)
			}
			update.AnimationFrame = uint8(loweringFrame)
		}
	case server.PlayerStateGreatSwordBlockLeft:
		s.advancePlayerAnimationToIdle_4F8460(unit, update, server.PlayerAnimGreatSwordBlockRight)
	case server.PlayerStateGreatSwordBlockRight:
		s.advancePlayerAnimationToIdle_4F8460(unit, update, server.PlayerAnimGreatSwordBlockDown)
	case server.PlayerStateGreatSwordParry:
		s.advancePlayerAnimationToIdle_4F8460(unit, update, server.PlayerAnimGreatSwordBlockLeft)
	case server.PlayerStateStaffBlock:
		s.advancePlayerAnimationToIdle_4F8460(unit, update, server.PlayerAnimStaffBlock)
	case server.PlayerStateChannelWeaponSpell:
		frameCount, _ := s.PlayerAnimFrames(server.PlayerAnimStaffSpellBlast)
		update.AnimationFrame = uint8(frameCount - 1)
	case server.PlayerStateElectricZap:
		s.advancePlayerAnimationToIdle_4F8460(unit, update, server.PlayerAnimElectricZap)
	case server.PlayerStateTalk:
		s.advancePlayerAnimationToIdle_4F8460(unit, update, server.PlayerAnimTalk)
	case server.PlayerStateShakeFist:
		s.advancePlayerAnimationToIdle_4F8460(unit, update, server.PlayerAnimTaunt)
	case server.PlayerStateLaugh:
		s.advancePlayerAnimationToIdle_4F8460(unit, update, server.PlayerAnimLaugh)
	case server.PlayerStatePointStart:
		frameCount, frameDelay := s.PlayerAnimFrames(server.PlayerAnimPoint)
		update.AnimationFrame = uint8(s.playerActionAnimationFrame_4F8746(unit, frameDelay))
		if int(update.AnimationFrame) >= frameCount/2 {
			setPlayerState_4FA020(unit, server.PlayerStatePoint)
			update.AnimationFrame = uint8(frameCount / 2)
		}
	case server.PlayerStatePoint:
		frameCount, _ := s.PlayerAnimFrames(server.PlayerAnimPoint)
		update.AnimationFrame = uint8(frameCount / 2)
		if s.Frame()-unit.StateFrame > 20 {
			setPlayerState_4FA020(unit, server.PlayerStatePointEnd)
			update.AnimationFrame = uint8(frameCount / 2)
		}
	case server.PlayerStatePointEnd:
		frameCount, frameDelay := s.PlayerAnimFrames(server.PlayerAnimPoint)
		update.AnimationFrame = uint8(frameCount/2) + uint8(s.playerActionAnimationFrame_4F8746(unit, frameDelay))
		if int(update.AnimationFrame) >= frameCount {
			setPlayerState_4FA020(unit, server.PlayerStateIdle)
		}
	case server.PlayerStateRecoil:
		frameCount, frameDelay := s.PlayerAnimFrames(server.PlayerAnimRecoil)
		update.AnimationFrame = uint8(s.playerActionAnimationFrame_4F8746(unit, frameDelay))
		if int(update.AnimationFrame) >= frameCount {
			setPlayerState_4FA020(unit, server.PlayerStateIdle)
			update.RecoilStartFrame = 0
		}
	case server.PlayerStateHarpoonThrow:
		frameCount, _ := s.PlayerAnimFrames(server.PlayerAnimHarpoonThrow)
		update.AnimationFrame = uint8(frameCount / 2)
		if s.Frame()-unit.StateFrame > 20 {
			setPlayerState_4FA020(unit, server.PlayerStateHarpoonRecovery)
			update.AnimationFrame = uint8(frameCount / 2)
		}
	case server.PlayerStateHarpoonRecovery:
		frameCount, frameDelay := s.PlayerAnimFrames(server.PlayerAnimHarpoonThrow)
		update.AnimationFrame = uint8(frameCount/2) + uint8(s.playerActionAnimationFrame_4F8746(unit, frameDelay))
		if int(update.AnimationFrame) >= frameCount {
			setPlayerState_4FA020(unit, server.PlayerStateIdle)
		}
	}
	return false, false, true
}

// GAME.EXE 004F8746 and the other state branches subtract and divide as
// unsigned DWORDs. Each state applies its own byte or signed DWORD comparison.
func (s *Server) playerActionAnimationFrame_4F8746(unit *server.Object, frameDelay int) uint32 {
	elapsedFrames := s.Frame() - unit.StateFrame
	return elapsedFrames / (uint32(frameDelay) + 1)
}

// advancePlayerMovement_4F8BC6 follows the walk/run entry at PE32 offset 0x0F8BC6.
func (s *Server) advancePlayerMovement_4F8BC6(unit *server.Object, update *server.PlayerUpdateData, playerData *server.Player) (runMovement, movedThisTick bool) {
	if legacy.PlayerCanMove_4F9BC0(unit) == 0 {
		return runMovement, movedThisTick
	}
	if playerData.InventoryOverweight != 0 {
		if playerData.Info().IsFemale() {
			s.Audio.EventObj(sound.SoundHumanFemaleExertionHeavy, unit, 0, 0)
		} else {
			s.Audio.EventObj(sound.SoundHumanMaleExertionHeavy, unit, 0, 0)
		}
		s.NetInformTextMsg(playerData.PlayerIndex(), 13, 3)
		return runMovement, movedThisTick
	}
	movedThisTick = true
	if (update.State == server.PlayerStateRun || cursorBeyondRunDistance_4F8C4B(playerData.CursorVec, unit.Pos())) &&
		!s.Abils.HasAbilityExecution_4FC250(unit, server.AbilityTreadLightly) {
		runMovement = true
		unit.MovementSpeed *= 2
		frameCount, frameDelay := s.PlayerAnimFrames(server.PlayerAnimRun)
		runAnimationClock := int(unit.NetCode) + int(noxServer.Frame())
		runFrame := runAnimationClock / (frameDelay + 1) % frameCount
		if !(runFrame <= ((runAnimationClock-1)/(frameDelay+1)%frameCount) || runFrame != 2 && runFrame != 8) {
			s.playPlayerFootstep_4F8460(unit, true)
		}
		if s.Rand.Logic.IntClamp(0, 100) <= 1 {
			s.Audio.EventObj(sound.SoundHumanMaleExertionLight, unit, 0, 0)
		}
	}
	if legacy.AdvancePlayerTowardWaypoint_4F9AB0(unit) == 0 {
		if unit.HasEnchant(server.ENCHANT_CONFUSED) {
			unit.NextFacingDirection = s.PlayerConfusedDirection4F7A40(unit)
		}
		// update force based on direction, speed, etc
		unit.MovementForce = unit.MovementForce.Add(unit.NextFacingDirection.Vec().Mul(unit.MovementSpeed))
	}
	if update.State == server.PlayerStateWalk {
		frameCount, frameDelay := s.PlayerAnimFrames(server.PlayerAnimWalk)
		walkAnimationClock := int(unit.NetCode) + int(noxServer.Frame())
		previousWalkFrame := (walkAnimationClock - 1) / (frameDelay + 1) % frameCount
		walkFrame := walkAnimationClock / (frameDelay + 1) % frameCount
		if (!s.Abils.HasAbilityExecution_4FC250(unit, server.AbilityTreadLightly) || runMovement) && walkFrame != previousWalkFrame && (walkFrame == 3 || walkFrame == 9) {
			s.playPlayerFootstep_4F8460(unit, false)
		}
	}
	return runMovement, movedThisTick
}

func (s *Server) playPlayerFootstep_4F8460(unit *server.Object, running bool) {
	tiles := s.FloorTiles.Active()
	tileIndex := legacy.FloorTileAtPointInWorld_411160(s.Server, unit.Pos())
	if tileIndex < 0 || tileIndex >= len(tiles) {
		return
	}
	var walkSound, runSound sound.ID
	switch tiles[tileIndex].FootstepMaterial {
	case 2, 0x4000:
		return
	case 8:
		walkSound, runSound = sound.SoundWalkOnWood, sound.SoundRunOnWood
	case 64:
		walkSound, runSound = sound.SoundWalkOnDirt, sound.SoundRunOnDirt
	case 128:
		walkSound, runSound = sound.SoundWalkOnWater, sound.SoundRunOnWater
	case 0x400:
		walkSound, runSound = sound.SoundWalkOnSnow, sound.SoundRunOnSnow
	case 0x800:
		walkSound, runSound = sound.SoundWalkOnMud, sound.SoundRunOnMud
	default:
		walkSound, runSound = sound.SoundWalkOnStone, sound.SoundRunOnStone
	}
	soundID := walkSound
	if running {
		soundID = runSound
	}
	s.Audio.EventObj(soundID, unit, 0, 0)
}

func (s *Server) advancePlayerAnimationToIdle_4F8460(unit *server.Object, update *server.PlayerUpdateData, animation int) {
	frameCount, frameDelay := s.PlayerAnimFrames(animation)
	update.AnimationFrame = uint8(s.playerActionAnimationFrame_4F8746(unit, frameDelay))
	if int(update.AnimationFrame) >= frameCount {
		setPlayerState_4FA020(unit, server.PlayerStateIdle)
	}
}

// advanceDyingPlayer_4F8FA3 advances the death animation at PE32 offset 0x0F8FA3.
func (s *Server) advanceDyingPlayer_4F8FA3(unit *server.Object, update *server.PlayerUpdateData) {
	if s.Frame()-unit.StateFrame > s.TickRate() {
		setPlayerState_4FA020(unit, server.PlayerStateDead)
		update.MovementFlags &^= 0x20
		unit.StateFrame = s.Frame()
		unit.ObjFlags |= object.FlagShort | object.FlagAllowOverlap
		unit.HorizontalVelocity = types.Pointf{}
		unit.MovementForce = types.Pointf{}
		unit.ExternalAccel = types.Pointf{}
		s.CallOnPlayerDeath(unit.ControllingPlayer(), nil) // TODO: set the killer
		s.scriptOnEvent(script.EventPlayerDeath)
	}
}

// advanceDeadPlayer_4F904E handles respawn and spectator selection at PE32 offset 0x0F904E.
func (s *Server) advanceDeadPlayer_4F904E(unit *server.Object, playerData *server.Player) (runMovement, processControls bool) {
	if s.Frame()-unit.StateFrame <= s.TickRate()/2 {
		return runMovement, false
	}
	if !s.playerReachedEliminationDeathLimit_4F906B(playerData) {
		if noxflags.HasGame(noxflags.GameOnline) && playerData.StatusFlags&server.PlayerStatusObserver == 0 {
			controls := s.Players.Control.Player(playerData.Index())
			for event := controls.First(); event != nil; event = controls.Next() {
				if event.Code == player.CCAction {
					controls.Reset()
					legacy.Nox_xxx_playerRespawn_4F7EF0(unit)
					return runMovement, true
				}
			}
		}
		if legacy.AutoRespawnRuleInWorld_40A5F0(s.Server) == 0 {
			return runMovement, false
		}
		legacy.Nox_xxx_playerRespawn_4F7EF0(unit)
		return runMovement, true
	}
	if playerData.StatusFlags&server.PlayerStatusObserver != 0 {
		runMovement = playerData.CameraTarget() != nil
		playerCameraUnlock_4E6040(unit)
		s.selectEliminationCameraTargets_4F90F0(unit)
	} else {
		legacy.SetPlayerStatus_4174F0(playerData, server.PlayerStatusEliminated)
		s.PlayerGoObserver(unit.ControllingPlayer(), false, false)
		playerCameraUnlock_4E6040(unit)
		s.retargetObserversWatchingObject_4E60A0(unit)
		if s.PlayerFollowLastTarget4F9E10(unit, server.PlayerFollowLastTargetRuntime4F9E10{
			CameraFollow: togglePlayerCameraTarget_4E6060,
		}) == 0 {
			s.selectEliminationCameraTargets_4F90F0(unit)
		}
	}
	return runMovement, false
}

// GAME.EXE 004F909C sign-extends the WORD limit before the signed death count comparison.
func (s *Server) playerReachedEliminationDeathLimit_4F906B(playerData *server.Player) bool {
	if !noxflags.HasGame(noxflags.GameModeElimination) {
		return false
	}
	deathLimit := int32(legacy.GameModeScoreLimitInWorld_40A020(s.Server, uint16(noxflags.GameModeElimination)))
	return deathLimit > 0 && int32(playerData.DeathCount) >= deathLimit
}

// The camera callback precedes the next live player lookup at 004F912A and 004F918D.
func (s *Server) selectEliminationCameraTargets_4F90F0(observer *server.Object) {
	for candidate := s.Players.FirstUnit(); candidate != nil; candidate = s.NextPlayerUnit4DA7F0(candidate) {
		playerData := s.Players.ByID(int(candidate.NetCode))
		if !candidate.Flags().Has(object.FlagDead) && playerData.StatusFlags&server.PlayerStatusObserver == 0 {
			togglePlayerCameraTarget_4E6060(observer, candidate)
		}
	}
}

// advancePlayerJump_4F923E advances the jump state at PE32 offset 0x0F923E.
func (s *Server) advancePlayerJump_4F923E(unit *server.Object) {
	frameCount, frameDelay := s.PlayerAnimFrames(server.PlayerAnimJump)
	jumpFrame := s.playerActionAnimationFrame_4F8746(unit, frameDelay)

	harpooned := false
	for candidateUnit := s.Players.FirstUnit(); candidateUnit != nil; candidateUnit = s.NextPlayerUnit4DA7F0(candidateUnit) {
		candidateUpdate := candidateUnit.UpdateDataPlayer()
		if candidateUpdate.HarpoonTarget == unit {
			harpooned = true
			break
		}
	}
	if !harpooned {
		unit.MovementForce = unit.FacingDirection.Vec().Mul(2 * unit.MovementSpeed)
	}
	// GAME.EXE 004F92B7 compares the full quotient as a signed DWORD.
	if int32(jumpFrame) >= int32(frameCount) {
		setPlayerState_4FA020(unit, server.PlayerStateWalk)
		unit.ObjFlags &^= object.FlagAirborne
		unit.StateFrame = s.Frame()
	}
}
