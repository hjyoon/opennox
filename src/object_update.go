package opennox

import (
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/script"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

var (
	cachedPixieTypeID        int // GAME.EXE 0053D029 caches the type for the nearby Pixie query.
	spellTimeout             uint32
	resetCountdownPerPhoneme = false
)

func init() {
	configBoolPtr("game.extensions.reset_countdown_per_phoneme", "", false, &resetCountdownPerPhoneme)
}

func updatePlayer_4F8100(unit *server.Object) {
	s := noxServer
	update := unit.UpdateDataPlayer()
	health := unit.HealthData
	for i := 0; i < 4; i++ {
		marker := asObjectS(update.TeleportMarkers[i])
		if marker != nil && marker.Flags().Has(object.FlagDestroyed) {
			update.TeleportMarkers[i] = nil
		}
	}
	if unit.Flags().Has(object.FlagDestroyed) {
		return
	}
	if noxflags.HasGame(noxflags.GameModeQuest) && update.TradeSession != nil {
		unit.MovementForce = types.Pointf{}
		unit.HorizontalVelocity = types.Pointf{}
	}
	if noxflags.HasGame(noxflags.GameModeQuest) && update.QuestEliminationFrame != 0 && update.Player.Index() != server.HostPlayerIndex && (s.Frame()-update.QuestEliminationFrame > s.SecToFrames(30)) {
		saveAndDisconnectQuestPlayer_4DCFB0(unit)
		return
	}
	healthLossPermille := 0
	if update.HealthSampleCooldown != 0 {
		update.HealthSampleCooldown--
	} else {
		if update.HealthSampleCur != 0 {
			healthLossPermille = 1000 * (int(update.HealthSampleCur) - int(health.Cur)) / int(update.HealthSampleCur)
		}
		update.HealthSampleCur = health.Cur
		if healthLossPermille > 0 {
			update.HealthSampleCooldown = 7
		}
	}
	if noxflags.HasGame(noxflags.GameSuddenDeath) {
		drainPlayerHealthInSuddenDeath_4F9E70(unit)
	}
	regeneratePlayerVitals_4F9ED0(unit)
	playerData := update.Player
	cameraTarget := playerData.CameraTarget()
	if cameraTarget == nil {
		cameraTarget = playerData.PlayerUnit
	}
	playerData.SetViewCenter(cameraTarget.Pos())
	if update.ElectricZapFrames != 0 {
		update.ElectricZapFrames--
	}
	unit.NeedSync()
	if update.InsufficientManaFrames != 0 {
		update.InsufficientManaFrames--
	}
	if !unit.Flags().Has(object.FlagDead) {
		playerUpdateHurt4F8100(int32(healthLossPermille), playerUpdateHurtHooks4F8100[*server.Player]{
			loadPlayer: func() *server.Player {
				return update.Player
			},
			isFemale: func(player *server.Player) bool {
				return player.Info().IsFemale()
			},
			loadDamageType: func() uint32 {
				return unit.DamageType
			},
			audio: func(id sound.ID) {
				s.Audio.EventObj(id, unit, 0, 0)
			},
		})
		if update.Stamina < 100 {
			update.Stamina += uint8(100 / s.TickRate())
		}
	}
	if update.SpellCastStartFrame != 0 && update.BookCastInProgress == 0 && (s.Frame()-update.SpellCastStartFrame) > spellTimeout {
		s.PlayerSpell(unit) // (manual?) spell casting
		update.SpellCastStartFrame = 0
	}
	s.nox_xxx_playerInventory_4F8420(unit)
	if runMovement, movedThisTick, processControls := s.updatePlayerActionState_4F8100(unit); processControls {
		s.processPlayerControls_4F8100(unit, runMovement, movedThisTick)
	}
	if unit.HasEnchant(server.ENCHANT_RUN) && update.State != server.PlayerStateAttack {
		nox_xxx_playerSetState_4FA020(unit, server.PlayerStateRun)
	}
	s.questCheckSecretAreaNative421C70(unit)
	s.abilities.harpoon.updatePlayer4F8100(unit, update)
}

func (s *Server) updatePlayerActionState_4F8100(unit *server.Object) (runMovement, movedThisTick bool, _ bool) {
	update := unit.UpdateDataPlayer()
	playerData := update.Player
	switch update.State {
	default:
		return runMovement, movedThisTick, true
	case server.PlayerStateWalk, server.PlayerStateRun:
		if legacy.PlayerCanMove_4F9BC0(unit) == 0 {
			return runMovement, movedThisTick, true
		}
		if playerData.InventoryOverweight != 0 {
			if playerData.Info().IsFemale() {
				s.Audio.EventObj(sound.SoundHumanFemaleExertionHeavy, unit, 0, 0)
			} else {
				s.Audio.EventObj(sound.SoundHumanMaleExertionHeavy, unit, 0, 0)
			}
			s.NetInformTextMsg(playerData.PlayerIndex(), 13, 3)
			return runMovement, movedThisTick, true
		}
		movedThisTick = true
		cursorDelta := playerData.CursorPos().Sub(unit.Pos())
		dx := float64(cursorDelta.X)
		dy := float64(cursorDelta.Y)
		runMovement = false
		const runCursorDist = 100
		if !(update.State != server.PlayerStateRun && (dy*dy+dx*dx <= runCursorDist*runCursorDist) || s.Abils.HasAbilityExecution_4FC250(unit, server.AbilityTreadLightly)) {
			// switch from walking to running
			runMovement = true
			unit.MovementSpeed *= 2
			frameCount, frameDelay := s.PlayerAnimFrames(6)
			runAnimationClock := int(unit.NetCode) + int(noxServer.Frame())
			runFrame := runAnimationClock / (frameDelay + 1) % frameCount
			if !(runFrame <= ((runAnimationClock-1)/(frameDelay+1)%frameCount) || runFrame != 2 && runFrame != 8) {
				tiles := legacy.FloorTileDefinitions_8632E0()
				if ti := legacy.Nox_xxx_tileNFromPoint_411160(unit.Pos()); ti >= 0 && ti < len(tiles) {
					// emit sound based on the tile material
					switch tiles[ti].FootstepMaterial {
					case 2:
						// nop
					case 8:
						s.Audio.EventObj(sound.SoundRunOnWood, unit, 0, 0)
					case 64:
						s.Audio.EventObj(sound.SoundRunOnDirt, unit, 0, 0)
					case 128:
						s.Audio.EventObj(sound.SoundRunOnWater, unit, 0, 0)
					case 0x400:
						s.Audio.EventObj(sound.SoundRunOnSnow, unit, 0, 0)
					case 0x800:
						s.Audio.EventObj(sound.SoundRunOnMud, unit, 0, 0)
					case 0x4000:
						// nop
					default:
						s.Audio.EventObj(sound.SoundRunOnStone, unit, 0, 0)
					}
				}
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
			frameCount, frameDelay := s.PlayerAnimFrames(4)
			walkAnimationClock := int(unit.NetCode) + int(noxServer.Frame())
			previousWalkFrame := (walkAnimationClock - 1) / (frameDelay + 1) % frameCount
			walkFrame := walkAnimationClock / (frameDelay + 1) % frameCount
			if (!s.Abils.HasAbilityExecution_4FC250(unit, server.AbilityTreadLightly) || runMovement) && walkFrame != previousWalkFrame && (walkFrame == 3 || walkFrame == 9) {
				tiles := legacy.FloorTileDefinitions_8632E0()
				if ti := legacy.Nox_xxx_tileNFromPoint_411160(unit.Pos()); ti >= 0 && ti < len(tiles) {
					switch tiles[ti].FootstepMaterial {
					case 2:
						// nop
					case 8:
						s.Audio.EventObj(sound.SoundWalkOnWood, unit, 0, 0)
					case 64:
						s.Audio.EventObj(sound.SoundWalkOnDirt, unit, 0, 0)
					case 128:
						s.Audio.EventObj(sound.SoundWalkOnWater, unit, 0, 0)
					case 0x400:
						s.Audio.EventObj(sound.SoundWalkOnSnow, unit, 0, 0)
					case 0x800:
						s.Audio.EventObj(sound.SoundWalkOnMud, unit, 0, 0)
					case 0x4000:
						// nop
					default:
						s.Audio.EventObj(sound.SoundWalkOnStone, unit, 0, 0)
					}
				}
			}
		}
		return runMovement, movedThisTick, true
	case server.PlayerStateAttack:
		if legacy.UpdateWeaponAttack_538960(unit) == 0 {
			if playerData.WeaponEquip&4 != 0 {
				nox_xxx_playerSetState_4FA020(unit, server.PlayerStateBowRecovery)
				unit.StateFrame = s.Frame()
			} else {
				nox_xxx_playerSetState_4FA020(unit, server.PlayerStateIdle)
				playerData.UnarmedAttackAnimationWord &^= 0xff
			}
		}
		return runMovement, movedThisTick, true
	case server.PlayerStateCastSpell:
		frameCount, frameDelay := s.PlayerAnimFrames(21)
		update.AnimationFrame = uint8((int(s.Frame()) - int(unit.StateFrame)) / (frameDelay + 1))
		if int(update.AnimationFrame) >= frameCount {
			update.AnimationFrame = uint8(frameCount - 1)
		}
		return runMovement, movedThisTick, true
	case server.PlayerStateDying:
		if (int(s.Frame()) - int(unit.StateFrame)) > int(s.TickRate()) {
			nox_xxx_playerSetState_4FA020(unit, server.PlayerStateDead)
			update.MovementFlags &^= 0x20
			unit.StateFrame = s.Frame()
			unit.ObjFlags |= object.FlagShort | object.FlagAllowOverlap
			unit.HorizontalVelocity = types.Pointf{}
			unit.MovementForce = types.Pointf{}
			unit.ExternalAccel = types.Pointf{}
			s.CallOnPlayerDeath(unit.ControllingPlayer(), nil) // TODO: set the killer
			s.scriptOnEvent(script.EventPlayerDeath)
		}
		return runMovement, movedThisTick, false
	case server.PlayerStateDead:
		if (int(s.Frame()) - int(unit.StateFrame)) <= int(s.TickRate())/2 {
			return runMovement, movedThisTick, false
		}
		eliminationDeathLimit := int(legacy.GameModeScoreLimit_40A020(1024))
		if !noxflags.HasGame(noxflags.GameModeElimination) || (eliminationDeathLimit <= 0) || (int(playerData.DeathCount) < eliminationDeathLimit) {
			if noxflags.HasGame(noxflags.GameOnline) && (playerData.StatusFlags&1 == 0) {
				controls := s.Players.Control.Player(playerData.Index())
				for event := controls.First(); event != nil; event = controls.Next() {
					if event.Code == player.CCAction {
						controls.Reset()
						legacy.Nox_xxx_playerRespawn_4F7EF0(unit)
						return runMovement, movedThisTick, true
					}
				}
			}
			if legacy.ServerNoRespawnRule_40A5F0() == 0 {
				return runMovement, movedThisTick, false
			}
			legacy.Nox_xxx_playerRespawn_4F7EF0(unit)
			return runMovement, movedThisTick, true
		}
		if playerData.StatusFlags&1 != 0 {
			runMovement = playerData.CameraTarget() != nil
			playerData.CameraUnlock()
			for _, candidateUnit := range s.Players.ListUnits() {
				candidatePlayer := s.Players.ByID(int(candidateUnit.NetCode))
				if !candidateUnit.Flags().Has(object.FlagDead) && candidatePlayer.StatusFlags&server.PlayerStatusObserver == 0 {
					playerData.CameraToggle(candidateUnit)
				}
			}
		} else {
			legacy.SetPlayerStatus_4174F0(playerData, server.PlayerStatusEliminated)
			s.PlayerGoObserver(playerData, false, false)
			playerData.CameraUnlock()
			s.retargetObserversWatchingObject_4E60A0(unit)
			if s.PlayerFollowLastTarget4F9E10(unit, server.PlayerFollowLastTargetRuntime4F9E10{
				CameraFollow: togglePlayerCameraTarget_4E6060,
			}) == 0 {
				for _, candidateUnit := range s.Players.ListUnits() {
					candidatePlayer := s.Players.ByID(int(candidateUnit.NetCode))
					if !candidateUnit.Flags().Has(object.FlagDead) && (candidatePlayer.StatusFlags&1 == 0) {
						playerData.CameraToggle(candidateUnit)
					}
				}
			}
		}
		return runMovement, movedThisTick, false
	case server.PlayerStateChannelSpell:
		update.AnimationFrame = 0
		return runMovement, movedThisTick, true
	case server.PlayerStateJump:
		frameCount, frameDelay := s.PlayerAnimFrames(3)
		jumpFrame := (int(s.Frame()) - int(unit.StateFrame)) / (frameDelay + 1)

		harpooned := false
		for _, candidateUnit := range s.Players.ListUnits() {
			candidateUpdate := candidateUnit.UpdateDataPlayer()
			if candidateUpdate.HarpoonTarget == unit {
				harpooned = true
				break
			}
		}
		if !harpooned {
			unit.MovementForce = unit.FacingDirection.Vec().Mul(2 * unit.MovementSpeed)
		}
		if jumpFrame >= frameCount {
			// stop hovering after a jump?
			nox_xxx_playerSetState_4FA020(unit, server.PlayerStateWalk)
			unit.ObjFlags &= 0xFFFFBFFF
			unit.StateFrame = s.Frame()
		}
		runMovement = frameDelay != 0
		return runMovement, movedThisTick, false
	case server.PlayerStateIdle:
		unit.ObjFlags &= 0xFFFFBFFE
		if legacy.HasCurrentPlayerWaypoint_4F9A80(unit) != 0 {
			nox_xxx_playerSetState_4FA020(unit, server.PlayerStateWalk)
		}
		if noxflags.HasGame(noxflags.GameModeChat) || (playerData.ArmorEquip&0x3000000 == 0) || legacy.Nox_xxx_monsterTestBlockShield_533E70(unit) == 0 &&
			(int(s.Frame())-int(unit.StateFrame)) <= int(s.TickRate())/4 {
			return runMovement, movedThisTick, true
		}
		nox_xxx_playerSetState_4FA020(unit, server.PlayerStateRaiseShield)
		update.AnimationFrame = 0
		return runMovement, movedThisTick, true
	case server.PlayerStateBowRecovery:
		frameCount, _ := s.PlayerAnimFrames(33)
		update.AnimationFrame = uint8(frameCount - 1)
		if int(s.Frame())-int(unit.StateFrame) > int(s.TickRate()) {
			nox_xxx_playerSetState_4FA020(unit, server.PlayerStateIdle)
		}
		return runMovement, movedThisTick, true
	case server.PlayerStateRaiseShield:
		frameCount, frameDelay := s.PlayerAnimFrames(40)
		update.AnimationFrame = uint8((int(s.Frame()) - int(unit.StateFrame)) / (frameDelay + 1))
		if int(update.AnimationFrame) >= frameCount {
			nox_xxx_playerSetState_4FA020(unit, server.PlayerStateShieldRaised)
			update.AnimationFrame = uint8(frameCount - 1)
		}
		return runMovement, movedThisTick, true
	case server.PlayerStateShieldRaised:
		frameCount, _ := s.PlayerAnimFrames(40)
		update.AnimationFrame = uint8(frameCount - 1)
		return runMovement, movedThisTick, true
	case server.PlayerStateLowerShield:
		frameCount, frameDelay := s.PlayerAnimFrames(40)
		loweringFrame := frameCount - (int(s.Frame())-int(unit.StateFrame))/(frameDelay+1)
		if loweringFrame >= frameCount {
			update.AnimationFrame = uint8(frameCount - 1)
		} else {
			if loweringFrame <= 0 {
				loweringFrame = 0
				nox_xxx_playerSetState_4FA020(unit, server.PlayerStateIdle)
			}
			update.AnimationFrame = uint8(loweringFrame)
		}
		return runMovement, movedThisTick, true
	case server.PlayerStateGreatSwordBlockLeft:
		frameCount, frameDelay := s.PlayerAnimFrames(48)
		update.AnimationFrame = uint8((int(s.Frame()) - int(unit.StateFrame)) / (frameDelay + 1))
		if int(update.AnimationFrame) >= frameCount {
			nox_xxx_playerSetState_4FA020(unit, server.PlayerStateIdle)
		}
		return runMovement, movedThisTick, true
	case server.PlayerStateGreatSwordBlockRight:
		frameCount, frameDelay := s.PlayerAnimFrames(49)
		update.AnimationFrame = uint8((int(s.Frame()) - int(unit.StateFrame)) / (frameDelay + 1))
		if int(update.AnimationFrame) >= frameCount {
			nox_xxx_playerSetState_4FA020(unit, server.PlayerStateIdle)
		}
		return runMovement, movedThisTick, true
	case server.PlayerStateGreatSwordParry:
		frameCount, frameDelay := s.PlayerAnimFrames(47)
		update.AnimationFrame = uint8((int(s.Frame()) - int(unit.StateFrame)) / (frameDelay + 1))
		if int(update.AnimationFrame) >= frameCount {
			nox_xxx_playerSetState_4FA020(unit, server.PlayerStateIdle)
		}
		return runMovement, movedThisTick, true
	case server.PlayerStateStaffBlock:
		frameCount, frameDelay := s.PlayerAnimFrames(30)
		update.AnimationFrame = uint8((int(s.Frame()) - int(unit.StateFrame)) / (frameDelay + 1))
		if int(update.AnimationFrame) >= frameCount {
			nox_xxx_playerSetState_4FA020(unit, server.PlayerStateIdle)
		}
		return runMovement, movedThisTick, true
	case server.PlayerStateChannelWeaponSpell:
		frameCount, _ := s.PlayerAnimFrames(31)
		update.AnimationFrame = uint8(frameCount - 1)
		return runMovement, movedThisTick, true
	case server.PlayerStateElectricZap:
		frameCount, frameDelay := s.PlayerAnimFrames(50)
		update.AnimationFrame = uint8((int(s.Frame()) - int(unit.StateFrame)) / (frameDelay + 1))
		if int(update.AnimationFrame) >= frameCount {
			nox_xxx_playerSetState_4FA020(unit, server.PlayerStateIdle)
		}
		return runMovement, movedThisTick, true
	case server.PlayerStateTalk:
		frameCount, frameDelay := s.PlayerAnimFrames(19)
		update.AnimationFrame = uint8((int(s.Frame()) - int(unit.StateFrame)) / (frameDelay + 1))
		if int(update.AnimationFrame) >= frameCount {
			nox_xxx_playerSetState_4FA020(unit, server.PlayerStateIdle)
		}
		return runMovement, movedThisTick, true
	case server.PlayerStateShakeFist:
		frameCount, frameDelay := s.PlayerAnimFrames(20)
		update.AnimationFrame = uint8((int(s.Frame()) - int(unit.StateFrame)) / (frameDelay + 1))
		if int(update.AnimationFrame) >= frameCount {
			nox_xxx_playerSetState_4FA020(unit, server.PlayerStateIdle)
		}
		return runMovement, movedThisTick, true
	case server.PlayerStateLaugh:
		frameCount, frameDelay := s.PlayerAnimFrames(15)
		update.AnimationFrame = uint8((int(s.Frame()) - int(unit.StateFrame)) / (frameDelay + 1))
		if int(update.AnimationFrame) >= frameCount {
			nox_xxx_playerSetState_4FA020(unit, server.PlayerStateIdle)
		}
		return runMovement, movedThisTick, true
	case server.PlayerStatePointStart:
		frameCount, frameDelay := s.PlayerAnimFrames(16)
		update.AnimationFrame = uint8((int(s.Frame()) - int(unit.StateFrame)) / (frameDelay + 1))
		if int(update.AnimationFrame) >= frameCount/2 {
			nox_xxx_playerSetState_4FA020(unit, server.PlayerStatePoint)
			update.AnimationFrame = uint8(frameCount / 2)
		}
		return runMovement, movedThisTick, true
	case server.PlayerStatePoint:
		frameCount, _ := s.PlayerAnimFrames(16)
		update.AnimationFrame = uint8(frameCount / 2)
		if (int(s.Frame()) - int(unit.StateFrame)) > 0x14 {
			nox_xxx_playerSetState_4FA020(unit, server.PlayerStatePointEnd)
			update.AnimationFrame = uint8(frameCount / 2)
		}
		return runMovement, movedThisTick, true
	case server.PlayerStatePointEnd:
		frameCount, frameDelay := s.PlayerAnimFrames(16)
		update.AnimationFrame = uint8(frameCount/2 + (int(s.Frame())-int(unit.StateFrame))/(frameDelay+1))
		if int(update.AnimationFrame) >= frameCount {
			nox_xxx_playerSetState_4FA020(unit, server.PlayerStateIdle)
		}
		return runMovement, movedThisTick, true
	case server.PlayerStateRecoil:
		frameCount, frameDelay := s.PlayerAnimFrames(52)
		update.AnimationFrame = uint8((int(s.Frame()) - int(unit.StateFrame)) / (frameDelay + 1))
		if int(update.AnimationFrame) >= frameCount {
			nox_xxx_playerSetState_4FA020(unit, server.PlayerStateIdle)
			update.RecoilStartFrame = 0
		}
		return runMovement, movedThisTick, true
	case server.PlayerStateHarpoonThrow:
		frameCount, _ := s.PlayerAnimFrames(54)
		update.AnimationFrame = uint8(frameCount / 2)
		if (int(s.Frame()) - int(unit.StateFrame)) > 0x14 {
			nox_xxx_playerSetState_4FA020(unit, server.PlayerStateHarpoonRecovery)
			update.AnimationFrame = uint8(frameCount / 2)
		}
		return runMovement, movedThisTick, true
	case server.PlayerStateHarpoonRecovery:
		frameCount, frameDelay := s.PlayerAnimFrames(54)
		update.AnimationFrame = uint8(frameCount/2 + (int(s.Frame())-int(unit.StateFrame))/(frameDelay+1))
		if int(update.AnimationFrame) >= frameCount {
			nox_xxx_playerSetState_4FA020(unit, server.PlayerStateIdle)
		}
		return runMovement, movedThisTick, true
	}
}

func (s *Server) processPlayerControls_4F8100(unit *server.Object, runMovement, movedThisTick bool) {
	update := unit.UpdateDataPlayer()
	playerData := update.Player
	orientationOnly := false
	controls := s.Players.Control.Player(playerData.Index())
	if controls.IsEmpty() {
		goto finishControls
	}
	if (update.State == server.PlayerStateWalk || update.State == server.PlayerStateRun) && legacy.HasCurrentPlayerWaypoint_4F9A80(unit) == 0 {
		nox_xxx_playerSetState_4FA020(unit, server.PlayerStateIdle)
		unit.StateFrame = s.Frame()
	}
	update.MovementFlags &^= 0x2 | 0x4 | 0x8 | 0x10
	if playerData.StatusFlags&3 != 0 {
		goto finishControls
	}
	orientationOnly = s.Spells.Dur.SpellDurationDuplicate4FEE50(int32(spell.SPELL_FORCE_OF_NATURE), unit) != 0
	for event := controls.First(); event != nil; event = controls.Next() {
		if orientationOnly && event.Code != player.CCOrientation {
			continue
		}
		switch event.Code {
		case player.CCOrientation:
			if !unit.HasEnchant(server.ENCHANT_FREEZE) &&
				(!noxflags.HasGame(noxflags.GameModeQuest) || update.TradeSession == nil) &&
				!s.Abils.HasAbilityExecution_4FC250(unit, server.AbilityBerserk) {
				unit.NextFacingDirection = server.Dir16(event.Uint16())
			}
		case player.CCMoveForward, player.CCMoveBackward, player.CCMoveLeft, player.CCMoveRight:
			id := controls.TakeTraceID()
			result := ""
			if legacy.PlayerCanMove_4F9BC0(unit) != 0 {
				s.Spells.Dur.SpellDurationCancelSelected4FEE90(unit)
				if !s.Abils.HasAbilityExecution_4FC250(unit, server.AbilityBerserk) &&
					(update.State != server.PlayerStateAttack || (playerData.WeaponEquip&0x47F0000 != 0) && s.PlayerActionState4FA2B0(unit) != 29) {
					if update.State == server.PlayerStateShieldRaised {
						nox_xxx_playerSetState_4FA020(unit, server.PlayerStateLowerShield)
					} else {
						if runMovement {
							nox_xxx_playerSetState_4FA020(unit, server.PlayerStateRun)
						} else {
							nox_xxx_playerSetState_4FA020(unit, server.PlayerStateWalk)
						}
						if event.Uint8()&2 != 0 {
							update.MovementFlags |= 0x1
						} else {
							update.MovementFlags &^= 0x1
						}
						switch event.Code {
						case player.CCMoveForward:
							update.MovementFlags |= 0x8
						case player.CCMoveBackward:
							update.MovementFlags |= 0x10
						case player.CCMoveLeft:
							update.MovementFlags |= 0x4
						case player.CCMoveRight:
							update.MovementFlags |= 0x2
						}
						unit.StateFrame = s.Frame()
						result = "movement_applied"
					}
				}
			}
			s.observeMouseControl(id, event.Code, result)
		case player.CCAction:
			id := controls.TakeTraceID()
			result := ""
			if legacy.PlayerCanAttack_4F9C40(unit) != 0 {
				if !noxflags.HasGame(noxflags.GameModeChat) && legacy.ReleaseHeldGameBall_4F7DF0(unit) == 0 {
					setState := nox_xxx_playerSetState_4FA020
					if id != 0 {
						setState = func(unit *server.Object, state server.PlayerState) bool {
							ok := nox_xxx_playerSetState_4FA020(unit, state)
							if ok && state == server.PlayerStateAttack {
								result = "attack_state_accepted"
							}
							return ok
						}
					}
					s.PlayerInputAttack4F9C70(unit, server.PlayerInputAttackRuntime4F9C70{
						SetState: setState,
						BuffOff: func(unit *server.Object, buff int32) int32 {
							return s.SpellBuffOff4FF5B0(unit, buff, server.SpellBuffOffRuntime4FF5B0{
								ResetPlayerProtection: func(player *server.Player, flags uint32) {
									legacy.Nox_xxx_playerResetProtectionCRC_56F7D0(player.ProtUnitBuffs, int(flags))
								},
							})
						},
					})
				}
				if update.State == server.PlayerStateChannelSpell {
					nox_xxx_playerSetState_4FA020(unit, server.PlayerStateIdle)
				}
			}
			s.observeMouseControl(id, event.Code, result)
		case player.CCJump:
			if legacy.PlayerCanMove_4F9BC0(unit) == 0 || s.Abils.HasAbilityExecution_4FC250(unit, server.AbilityBerserk) ||
				s.Abils.IsAbilityEffectActive(unit, server.AbilityWarcry) {
				break
			}
			s.Spells.Dur.SpellDurationCancelSelected4FEE90(unit)
			if playerData.InventoryOverweight != 0 {
				if playerData.Info().IsFemale() {
					s.Audio.EventObj(sound.SoundHumanFemaleExertionHeavy, unit, 0, 0)
				} else {
					s.Audio.EventObj(sound.SoundHumanMaleExertionHeavy, unit, 0, 0)
				}
				s.NetInformTextMsg(playerData.PlayerIndex(), 13, 3)
			} else if legacy.SpendPlayerStamina_4F7D30(unit, 90) != 0 {
				if unit.HasEnchant(server.ENCHANT_CONFUSED) {
					unit.NextFacingDirection = s.PlayerConfusedDirection4F7A40(unit)
				}
				unit.ObjFlags |= 0x4000
				nox_xxx_playerSetState_4FA020(unit, server.PlayerStateJump)
				unit.StateFrame = s.Frame()
				return
			}
		case player.CCSpellGestureUp, player.CCSpellGestureDown,
			player.CCSpellGestureLeft, player.CCSpellGestureRight,
			player.CCSpellGestureUpperRight, player.CCSpellGestureUpperLeft,
			player.CCSpellGestureLowerRight, player.CCSpellGestureLowerLeft:
			// If the appropriate flag is set, reset countdown for manual casting
			// every phoneme press
			unit.PlayerActionPhoneme(event.Code, resetCountdownPerPhoneme)
		case player.CCSpellPatternEnd:
			nox_xxx_playerSetState_4FA020(unit, server.PlayerStateIdle)
			if !noxflags.HasGame(noxflags.GameModeChat) {
				if update.SpellCastStartFrame != 0 {
					s.PlayerSpell(unit)
					update.SpellCastStartFrame = 0
				} else {
					spellTarget := s.getObjectFromNetCode(int(event.Uint32()))
					legacy.CastOldestPreparedSpell_4FB0E0(unit, spellTarget)
				}
			}
		case player.CCCastQueuedSpell:
			nox_xxx_playerSetState_4FA020(unit, server.PlayerStateIdle)
			if !noxflags.HasGame(noxflags.GameModeChat) {
				if update.SpellCastStartFrame != 0 {
					s.PlayerSpell(unit)
					update.SpellCastStartFrame = 0
				}
				update.SpellTargetX = playerData.CursorVec.X
				update.SpellTargetY = playerData.CursorVec.Y
				spellTarget := s.getObjectFromNetCode(int(event.Uint32()))
				legacy.CastOldestPreparedSpell_4FB0E0(unit, spellTarget)
			}
		case player.CCCastMostRecentSpell:
			if !noxflags.HasGame(noxflags.GameModeChat) {
				if update.SpellCastStartFrame != 0 {
					s.PlayerSpell(unit)
					update.SpellCastStartFrame = 0
				}
				update.SpellTargetX = playerData.CursorVec.X
				update.SpellTargetY = playerData.CursorVec.Y
				spellTarget := s.getObjectFromNetCode(int(event.Uint32()))
				legacy.CastNewestPreparedSpell_4FB1D0(unit, spellTarget)
			}
		}
	}

finishControls:
	if movedThisTick && update.State != server.PlayerStateWalk && update.State != server.PlayerStateRun {
		if s.Abils.HasAbilityExecution_4FC250(unit, server.AbilityTreadLightly) {
			s.abilities.DisableAbility(unit, server.AbilityTreadLightly)
		}
	}
}

func recordPlayerAttribution_4E7540(source, target server.Obj) {
	legacy.RecordPlayerAttribution_4E7540(server.ToObject(source), server.ToObject(target))
}

func (s *Server) nox_xxx_playerInventory_4F8420(u *server.Object) {
	s.PlayerInventoryStrength4F8420(u, server.PlayerInventoryStrengthRuntime4F8420{
		ForceDrop: func(owner, item *server.Object) int32 {
			return int32(legacy.Nox_xxx_invForceDropItem_4ED930(owner, item))
		},
	})
}

func (s *Server) ApplyForce(obj *server.Object, vec types.Pointf, force float64) {
	asObjectS(obj).applyForce(vec, force)
}

func (obj *Object) applyForce(vec types.Pointf, force float64) { // nox_xxx_objectApplyForce_52DF80
	if !server.ApplyObjectForce52DF80(obj.SObj(), vec, float32(force)) {
		return
	}
	if !obj.Class().Has(object.ClassMissile) {
		legacy.QueueObjectCollision_537610(obj.SObj())
	}
}

func drainPlayerHealthInSuddenDeath_4F9E70(unit *server.Object) {
	lifetimeSeconds := memmap.Uint32(0x5D4594, 1392) // 005D4B04, loaded by GAME.EXE 0040AA50.
	health := unit.HealthData
	if !unit.Flags().Has(object.FlagDead) && health != nil && health.Cur != 0 && (noxServer.Frame()%(lifetimeSeconds*noxServer.TickRate()/uint32(health.Max))) == 0 {
		legacy.ApplyDirectDamage_4EE5E0(unit, 1)
	}
}

func regeneratePlayerVitals_4F9ED0(unit *server.Object) {
	s := unit.Server()
	update := unit.UpdateDataPlayer()
	health := unit.HealthData
	if unit.Flags().Has(object.FlagDead) {
		return
	}
	if health != nil && (s.Frame()-unit.DamageFrame) > s.TickRate() {
		if health.Cur < health.Max && health.Max != 0 {
			ticksPerPoint := 300 * s.TickRate() / uint32(health.Max)
			if ticksPerPoint == 0 {
				ticksPerPoint = 1
			}
			if s.Frame()%ticksPerPoint == 0 {
				legacy.AdjustUnitHP_4EE460(unit, 1)
			}
		}
	}
	if update.ManaCur < update.ManaMax && update.ManaMax != 0 {
		ticksPerPoint := 300 * s.TickRate() / uint32(update.ManaMax)
		if ticksPerPoint == 0 {
			ticksPerPoint = 1
		}
		if s.Frame()%ticksPerPoint == 0 {
			legacy.Nox_xxx_playerManaAdd_4EEB80(unit, 1)
		}
	}
}

// GAME.EXE 0053CD59 caches PixieReturnTimeout in simulation frames.
const pixieReturnTimeoutFramesOffset_833F0C = 0x833F0C - 0x5D4594

func updatePixie_53CD20(pixie *server.Object) {
	s := pixie.Server()
	gameServer := noxServer
	update := pixie.UpdateDataPixie()
	if memmap.Uint32(0x5D4594, pixieReturnTimeoutFramesOffset_833F0C) == 0 {
		returnTimeoutSeconds := s.Balance.Float("PixieReturnTimeout")
		*memmap.PtrUint32(0x5D4594, pixieReturnTimeoutFramesOffset_833F0C) = s.SecToFramesF(returnTimeoutSeconds)
	}

	if expirationFrame := update.ExpirationFrame; expirationFrame != 0 && s.Frame() > expirationFrame {
		asObjectS(pixie).Delete()
		return
	}

	if target := update.Target; target != nil {
		if target.Flags().HasAny(object.FlagDestroyed | object.FlagDead) {
			update.Target = nil
		}
	}
	owner := pixie.ObjOwner
	if pixie.Flags().Has(object.FlagEnabled) {
		currentFrame := s.Frame()
		lastTargetSearchFrame := pixie.StateFrame // PE32 +0x88, read at GAME.EXE 0053CDB2.
		if currentFrame-lastTargetSearchFrame > s.TickRate()/4 {
			target := s.FindPixieTarget_533570(pixie)
			update.Target = target
			if target == owner {
				update.Target = nil
			}
			pixie.StateFrame = s.Frame()
		}
	} else {
		update.Target = nil
	}
	if owner != nil && owner.Class().HasAny(object.ClassPlayer) && owner.Flags().HasAny(object.FlagNoUpdate) {
		update.Target = nil
	}
	if target := update.Target; target != nil {
		server.TurnPixieToward_53CF90(pixie, target.Pos().Sub(pixie.Pos()), 32)
	} else {
		s.Map.EachMissileInCircle(pixie.WorldPosition, 200.0, func(neighbor *server.Object) bool {
			if cachedPixieTypeID == 0 {
				cachedPixieTypeID = noxServer.Types.PixieID()
			}
			if int(neighbor.TypeInd) != cachedPixieTypeID {
				return true
			}
			if neighbor != pixie && pixie.ObjOwner == neighbor.ObjOwner {
				server.TurnPixieToward_53CF90(pixie, neighbor.Pos().Sub(pixie.Pos()), 16)
			}
			return true
		})
		if owner != nil {
			pixiePosition, ownerPosition := pixie.Pos(), owner.Pos()
			if s.MapTraceRayThroughNearbyWindows_5374B0(pixiePosition, ownerPosition) {
				server.TurnPixieToward_53CF90(pixie, ownerPosition.Sub(pixiePosition), 25)
			}
		} else {
			pixiePosition, spawnPosition := pixie.Pos(), pixie.ReferencePos
			if s.MapTraceRayThroughNearbyWindows_5374B0(pixiePosition, spawnPosition) {
				server.TurnPixieToward_53CF90(pixie, spawnPosition.Sub(pixiePosition), 25)
			}
		}
	}
	pixie.LinearDrag = 0.9
	pixie.MovementForce = pixie.NextFacingDirection.Vec().Mul(pixie.MovementSpeed)
	if (s.Frame()&8 == 0) && owner != nil {
		if s.MapTraceVision(pixie, owner) {
			update.LastOwnerVisibleFrame = s.Frame()
		}
		if s.Frame()-update.LastOwnerVisibleFrame > memmap.Uint32(0x5D4594, pixieReturnTimeoutFramesOffset_833F0C) {
			gameServer.teleportPixieToOwner_4FD050(pixie, owner)
			update.LastOwnerVisibleFrame = s.Frame()
		}
	}
}

func (s *Server) teleportPixieToOwner_4FD050(pixie *server.Object, owner *server.Object) {
	s.Server.PixieTeleport4FD050(pixie, owner, s.reindexObjectAfterMovement_517970)
}

func (s *Server) teleportOwnedPixies_4FD090(owner *server.Object) {
	s.Server.PixieTeleportAll4FD090(
		owner,
		func() uint32 { return uint32(cachedPixieTypeID) },
		s.teleportPixieToOwner_4FD050,
	)
}

// updatePlayerObserver_4E62F0 processes spectator input at PE32 offset 0xE62F0.
func updatePlayerObserver_4E62F0(playerUnit *server.Object) {
	s := noxServer
	unit := asObjectS(playerUnit)
	update := (*server.PlayerUpdateData)(unit.UpdateData)
	observer := update.Player
	playerObserverPrepare_4E62F0(
		&update.TeleportMarkers,
		unit.NeedSync,
		noxflags.HasEngine(noxflags.EngineReplayRead),
		func() *server.Object { return observer.CameraFollowTarget },
		observer.SetViewCenter,
	)
	controls := s.Players.Control.Player(observer.Index())
	if controls.First() == nil {
		return
	}
	observer.ObserverMovePressed = 0
	for control := controls.First(); control != nil; control = controls.Next() {
		if control.Code == player.CCMoveForward {
			if observer.ObserverFreeCamera == 0 {
				observer.ObserverMovePressed = 1
				if observer.ObserverMoveWasPressed == 0 {
					s.PlayerLeaveMonsterObserver(observer)
				}
				control.Active = false
			} else if observer.ObserverFreeCamera == 1 {
				if pos, ok := playerObserverPanCamera_4E62F0(
					observer.ViewCenter(),
					int32(observer.CursorVec.X),
					int32(observer.CursorVec.Y),
					s.Map.ValidIndexPos,
				); ok {
					observer.SetViewCenter(pos)
				}
			}
			continue
		}
		if control.Code != player.CCAction {
			if control.Code != player.CCJump {
				continue
			}
			if observedCreature_4DDF30(playerUnit) == nil && !noxflags.HasGame(noxflags.GameModeQuest) {
				found := playerObserverClosestOwnedMonster_4E6800(unit.SObj(), &observer.ViewCenterPos, s.Map.EachObjInRect)
				if found != nil && found != observer.CameraFollowTarget {
					togglePlayerCameraTarget_4E6060(observer.PlayerUnit, found)
					observer.ObserverFreeCamera = 0
				} else {
					playerCameraUnlock_4E6040(observer.PlayerUnit)
					observer.ObserverFreeCamera = 1
				}
				continue
			}
		}
		if legacy.InternetGameFlag_85B7B0() != 0 && noxflags.HasGame(noxflags.GameIndividualLadder|noxflags.GameClanLadder) && legacy.AllowsQuestPlayerIdentity_509CF0(observer.WOLLoginName(), observer.PlayerClass(), observer.PrivateTeamID) == 0 {
			s.NetInformTextMsg(observer.PlayerIndex(), 17, 0)
			control.Active = false
			continue
		}
		if observer.StatusFlags&server.PlayerStatusEliminated != 0 {
			s.PlayerLeaveMonsterObserver(observer)
			control.Active = false
			continue
		}
		if noxflags.HasGame(noxflags.GameModeQuest) {
			if playerObserverHandleQuest_4E62F0(
				unit.SObj(),
				update,
				observer,
				control,
				playerObserverQuestHooks_4E62F0{
					loading: func(unit *server.Object) {
						s.NetPriMsgToPlayer(unit, "MainBG.wnd:Loading", 0)
					},
					join: legacy.QuestCanJoin_4E4100,
					joined: func(unit *server.Object) {
						legacy.RemoveQuestPlayerState_4D79C0(unit)
					},
					full: func(unit *server.Object) {
						s.NetPriMsgToPlayer(unit, "GeneralPrint:QuestGameFull", 0)
					},
					leaveWarpGate: func(unit *server.Object) {
						legacy.LeaveQuestWarpGate_4D7480(unit)
					},
					leave: s.PlayerLeaveMonsterObserver,
				},
			) {
				continue
			}
		} else if playerObserverMustLeaveForGameState_4E62F0(
			observer,
			func() bool { return legacy.PrivateChatTeamsEnabled_40A740() != 0 },
			func() bool { return noxflags.HasGame(noxflags.GameClanLadder) },
			func() bool { return legacy.HasMatchOpponents_40A8A0() != 0 },
			func(observer *server.Player) bool { return legacy.CheckMatchEntryEligibility_40AA70(observer) != 0 },
		) {
			s.PlayerLeaveMonsterObserver(observer)
			control.Active = false
			continue
		}
		if noxflags.HasEngine(noxflags.EngineNoRendering) && unit.SObj() == s.Players.HostUnit() {
			control.Active = false
			continue
		}
		if observedCreature_4DDF30(playerUnit) == nil {
			legacy.AssignPlayerTeam_4DF3C0(observer)
			legacy.LeaveObserverMode_4E6AA0(observer)
			playerCameraUnlock_4E6040(unit.SObj())
			if !noxflags.HasGame(noxflags.GameModeQuest) {
				spawnPos := s.nox_xxx_mapFindPlayerStart_4F7AB0(observer.PlayerUnit)
				asObjectS(observer.PlayerUnit).SetPos(spawnPos)
			}
			control.Active = false
			continue
		}
		clearCreatureObservation_4DDEF0(playerUnit)
		control.Active = false
	}
	observer.ObserverMoveWasPressed = observer.ObserverMovePressed
}

func updateProjectileLifetime_53AC10(projectile *server.Object) {
	if (noxServer.Frame() - projectile.LifetimeStartFrame) > 40 {
		projectile.CallCollide(0, 0)
		asObjectS(projectile).Delete()
	}
}
