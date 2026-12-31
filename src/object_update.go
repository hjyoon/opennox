package opennox

import (
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

var (
	nearbyPixieTypeIndex_833F08 uint32 // GAME.EXE 0053D029 caches the type for the nearby Pixie query.
	spellTimeout                uint32
	resetCountdownPerPhoneme    = false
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
	if s.questGameOverExpired_4F8169(update) {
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
	if legacy.GameFlagsInWorld_40A5B0(unit.Server()).Has(noxflags.GameSuddenDeath) {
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
	s.enforcePlayerCarryCapacity_4F8420(unit)
	if runMovement, movedThisTick, processControls := s.updatePlayerActionState_4F847B(unit); processControls {
		s.processPlayerControls_4F850B(unit, runMovement, movedThisTick)
	}
	if unit.HasEnchant(server.ENCHANT_RUN) && update.State != server.PlayerStateAttack {
		setPlayerState_4FA020(unit, server.PlayerStateRun)
	}
	s.questCheckSecretAreaNative421C70(unit)
	s.abilities.harpoon.updatePlayer4F8100(unit, update)
}

// GAME.EXE 004F817A reads the elimination frame once. 004F81AA compares
// unsigned elapsed frames, keeping the last frame of the grace period usable.
func (s *Server) questGameOverExpired_4F8169(update *server.PlayerUpdateData) bool {
	if !noxflags.HasGame(noxflags.GameModeQuest) {
		return false
	}
	eliminatedAt := update.QuestEliminationFrame
	return eliminatedAt != 0 && update.Player.Index() != server.HostPlayerIndex &&
		s.Frame()-eliminatedAt > s.SecToFrames(server.QuestGameOverWaitSeconds)
}

func (s *Server) processPlayerControls_4F850B(unit *server.Object, runMovement, movedThisTick bool) {
	update := unit.UpdateDataPlayer()
	playerData := update.Player
	orientationOnly := false
	controls := s.Players.Control.Player(playerData.Index())
	if controls.IsEmpty() {
		goto finishControls
	}
	if (update.State == server.PlayerStateWalk || update.State == server.PlayerStateRun) && legacy.HasCurrentPlayerWaypoint_4F9A80(unit) == 0 {
		setPlayerState_4FA020(unit, server.PlayerStateIdle)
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
						setPlayerState_4FA020(unit, server.PlayerStateLowerShield)
					} else {
						if runMovement {
							setPlayerState_4FA020(unit, server.PlayerStateRun)
						} else {
							setPlayerState_4FA020(unit, server.PlayerStateWalk)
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
					setState := setPlayerState_4FA020
					if id != 0 {
						setState = func(unit *server.Object, state server.PlayerState) bool {
							ok := setPlayerState_4FA020(unit, state)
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
					setPlayerState_4FA020(unit, server.PlayerStateIdle)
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
				setPlayerState_4FA020(unit, server.PlayerStateJump)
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
			setPlayerState_4FA020(unit, server.PlayerStateIdle)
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
			setPlayerState_4FA020(unit, server.PlayerStateIdle)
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

// GAME.EXE VA 0x4F8420, PE32 file offset 0x0F8420.
func (s *Server) enforcePlayerCarryCapacity_4F8420(unit *server.Object) {
	s.PlayerInventoryStrength4F8420(unit, server.PlayerInventoryStrengthRuntime4F8420{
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
	world := unit.Server()
	if world == nil {
		world = noxServer.Server
	}
	lifetimeSeconds := legacy.SuddenDeathLifeTimeInWorld_40AA50(world)
	health := unit.HealthData
	if unit.Flags().Has(object.FlagDead) || health == nil || health.Cur == 0 || health.Max == 0 {
		return
	}
	// Q202: skip this tick if either GAME.EXE division (004F9EA5 or
	// 004F9EB1) would trap. Keep the original 32-bit product and phase.
	interval := lifetimeSeconds * world.TickRate() / uint32(health.Max)
	if interval != 0 && world.Frame()%interval == 0 {
		legacy.ApplySuddenDeathDamageInWorld_4F9EBA(world, unit)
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
		returnTimeoutSeconds := s.Balance.Int32("PixieReturnTimeout")
		*memmap.PtrUint32(0x5D4594, pixieReturnTimeoutFramesOffset_833F0C) = s.SecToFrames(int(returnTimeoutSeconds))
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
	if pixie.Flags().Has(object.FlagEnabled) {
		currentFrame := s.Frame()
		lastTargetSearchFrame := pixie.StateFrame // PE32 +0x88, read at GAME.EXE 0053CDB2.
		if currentFrame-lastTargetSearchFrame > s.TickRate()/4 {
			target := s.FindPixieTarget_533570(pixie)
			update.Target = target
			if target == pixie.ObjOwner {
				update.Target = nil
			}
			pixie.StateFrame = s.Frame()
		}
	} else {
		update.Target = nil
	}
	if owner := pixie.ObjOwner; owner != nil && owner.Class().HasAny(object.ClassPlayer) && owner.Flags().HasAny(object.FlagNoUpdate) {
		update.Target = nil
	}
	if target := update.Target; target != nil {
		steerPixieTowardPosition(pixie, target.Pos(), 32)
	} else {
		s.Map.VisitMissilesInCircle_518170(&pixie.WorldPosition, 200.0, func(neighbor *server.Object) {
			if nearbyPixieTypeIndex_833F08 == 0 {
				nearbyPixieTypeIndex_833F08 = uint32(s.Types.IndByID("Pixie"))
			}
			if uint32(neighbor.TypeInd) != nearbyPixieTypeIndex_833F08 {
				return
			}
			if neighbor != pixie && pixie.ObjOwner == neighbor.ObjOwner {
				steerPixieTowardPosition(pixie, neighbor.Pos(), 16)
			}
		})
		if owner := pixie.ObjOwner; owner != nil {
			if s.MapTraceRayThroughNearbyWindows_5374B0(pixie.Pos(), owner.Pos()) {
				steerPixieTowardPosition(pixie, pixie.ObjOwner.Pos(), 25)
			}
		} else if s.MapTraceRayThroughNearbyWindows_5374B0(pixie.Pos(), pixie.ReferencePos) {
			steerPixieTowardPosition(pixie, pixie.ReferencePos, 25)
		}
	}
	direction := pixie.NextFacingDirection.Vec()
	speed := float64(pixie.MovementSpeed)
	pixie.MovementForce.X = legacycrt.Float32TowardZero(float64(direction.X) * speed) // GAME.EXE 0053CF0B.
	pixie.LinearDrag = 0.9
	pixie.MovementForce.Y = legacycrt.Float32TowardZero(float64(direction.Y) * speed) // GAME.EXE 0053CF21.
	// GAME.EXE 0053CF24 skips the owner trace when this phase bit is clear.
	if s.Frame()&8 == 0 {
		return
	}
	if owner := pixie.ObjOwner; owner != nil {
		if s.MapTraceVision(pixie, owner) {
			update.LastOwnerVisibleFrame = s.Frame()
		}
		if s.Frame()-update.LastOwnerVisibleFrame > memmap.Uint32(0x5D4594, pixieReturnTimeoutFramesOffset_833F0C) {
			gameServer.teleportPixieToOwner_4FD050(pixie, pixie.ObjOwner)
			update.LastOwnerVisibleFrame = s.Frame()
		}
	}
}

func steerPixieTowardPosition(pixie *server.Object, targetPosition types.Pointf, turnStep int) {
	// GAME.EXE 0053CE1B and 0053CE28 store the coordinate deltas as DWORDs.
	delta := types.Ptf(
		legacycrt.Float32TowardZero(legacycrt.Add53TowardZero(float64(targetPosition.X), -float64(pixie.WorldPosition.X))),
		legacycrt.Float32TowardZero(legacycrt.Add53TowardZero(float64(targetPosition.Y), -float64(pixie.WorldPosition.Y))),
	)
	server.TurnPixieToward_53CF90(pixie, delta, turnStep)
}

func (s *Server) teleportPixieToOwner_4FD050(pixie *server.Object, owner *server.Object) {
	s.Server.PixieTeleport4FD050(pixie, owner, s.reindexObjectAfterMovement_517970)
}

func (s *Server) teleportOwnedPixies_4FD090(owner *server.Object) {
	s.Server.PixieTeleportAll4FD090(
		owner,
		func() uint32 { return memmap.Uint32(0x5D4594, spellRuntimePixieTypeOffset_753920) },
		s.teleportPixieToOwner_4FD050,
	)
}

// updatePlayerObserver_4E62F0 processes spectator input at PE32 offset 0xE62F0.
func updatePlayerObserver_4E62F0(playerUnit *server.Object) {
	s := serverHostFromWorld(playerUnit.Server())
	if s == nil {
		s = noxServer
	}
	world := s.Server
	update := (*server.PlayerUpdateData)(playerUnit.UpdateData)
	observer := update.Player
	playerObserverPrepare_4E62F0(
		&update.TeleportMarkers,
		playerUnit.NeedSync,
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
			if observedCreature_4DDF30(playerUnit) == nil && !legacy.GameFlagsInWorld_40A5B0(world).Has(noxflags.GameModeQuest) {
				found := playerObserverClosestOwnedMonster_4E6800(playerUnit, &observer.ViewCenterPos, s.Map.EachObjInRect)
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
		if legacy.InternetGameFlag_85B7B0() != 0 && legacy.GameFlagsInWorld_40A5B0(world).Has(noxflags.GameIndividualLadder|noxflags.GameClanLadder) &&
			legacy.AllowsQuestPlayerIdentityInWorld_509CF0(world, observer.WOLLoginName(), observer.PlayerClass(), observer.PrivateTeamID) == 0 {
			s.NetInformTextMsg(observer.PlayerIndex(), server.InformClassChanged, 0)
			control.Active = false
			continue
		}
		if observer.StatusFlags&server.PlayerStatusEliminated != 0 {
			s.PlayerLeaveMonsterObserver(observer)
			control.Active = false
			continue
		}
		if legacy.GameFlagsInWorld_40A5B0(world).Has(noxflags.GameModeQuest) {
			if playerObserverHandleQuest_4E62F0(
				playerUnit,
				update,
				observer,
				control,
				playerObserverQuestHooks_4E62F0{
					loading: func(unit *server.Object) {
						s.NetPriMsgToPlayer(unit, "MainBG.wnd:Loading", 0)
					},
					join: func() uint32 {
						return legacy.QuestCanJoinInWorld_4E4100(world)
					},
					joined: func(unit *server.Object) {
						legacy.RemoveQuestPlayerStateInWorld_4D79C0(world, unit)
					},
					full: func(unit *server.Object) {
						s.NetPriMsgToPlayer(unit, "GeneralPrint:QuestGameFull", 0)
					},
					leaveWarpGate: func(unit *server.Object) {
						legacy.LeaveQuestWarpGateInWorld_4D7480(world, unit)
					},
					leave: s.PlayerLeaveMonsterObserver,
				},
			) {
				continue
			}
		} else if playerObserverMustLeaveForGameState_4E62F0(
			observer,
			func() bool { return legacy.PrivateChatTeamsEnabledInWorld_40A740(world) },
			func() bool { return legacy.GameFlagsInWorld_40A5B0(world).Has(noxflags.GameClanLadder) },
			func() bool { return legacy.HasMatchOpponentsInWorld_40A8A0(world) != 0 },
			func(observer *server.Player) bool {
				return legacy.CheckMatchEntryEligibilityInWorld_40AA70(world, observer) != 0
			},
		) {
			s.PlayerLeaveMonsterObserver(observer)
			control.Active = false
			continue
		}
		if noxflags.HasEngine(noxflags.EngineNoRendering) && playerUnit == s.Players.HostUnit() {
			control.Active = false
			continue
		}
		if observedCreature_4DDF30(playerUnit) == nil {
			legacy.AssignPlayerTeamInWorld_4DF3C0(world, observer)
			legacy.LeaveObserverMode_4E6AA0(observer)
			playerCameraUnlock_4E6040(playerUnit)
			if !legacy.GameFlagsInWorld_40A5B0(world).Has(noxflags.GameModeQuest) {
				spawnPos := s.findPlayerStartPosition_4F7AB0(observer.PlayerUnit)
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
