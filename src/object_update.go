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
	noxPixieObjID            int
	spellTimeout             uint32
	resetCountdownPerPhoneme = false
)

func init() {
	configBoolPtr("game.extensions.reset_countdown_per_phoneme", "", false, &resetCountdownPerPhoneme)
}

func nox_xxx_updatePlayer_4F8100(u *server.Object) {
	s := noxServer
	ud := u.UpdateDataPlayer()
	h := u.HealthData
	for i := 0; i < 4; i++ {
		p := asObjectS(ud.TeleportMarkers[i])
		if p != nil && p.Flags().Has(object.FlagDestroyed) {
			ud.TeleportMarkers[i] = nil
		}
	}
	if u.Flags().Has(object.FlagDestroyed) {
		return
	}
	if noxflags.HasGame(noxflags.GameModeQuest) && ud.TradeSession != nil {
		u.ForceVec = types.Pointf{}
		u.VelVec = types.Pointf{}
	}
	if noxflags.HasGame(noxflags.GameModeQuest) && ud.QuestEliminationFrame != 0 && ud.Player.Index() != server.HostPlayerIndex && (s.Frame()-ud.QuestEliminationFrame > s.SecToFrames(30)) {
		sub_4DCFB0(u)
		return
	}
	v2 := 0
	if ud.HealthSampleCooldown != 0 {
		ud.HealthSampleCooldown--
	} else {
		if ud.HealthSampleCur != 0 {
			v2 = 1000 * (int(ud.HealthSampleCur) - int(h.Cur)) / int(ud.HealthSampleCur)
		}
		ud.HealthSampleCur = h.Cur
		if v2 > 0 {
			ud.HealthSampleCooldown = 7
		}
	}
	if noxflags.HasGame(noxflags.GameSuddenDeath) {
		playerSuddedDeath4F9E70(u)
	}
	sub_4F9ED0(u)
	pl := ud.Player
	u2 := pl.CameraTarget()
	if u2 == nil {
		u2 = pl.PlayerUnit
	}
	pl.SetViewCenter(u2.Pos())
	if ud.ElectricZapFrames != 0 {
		ud.ElectricZapFrames--
	}
	u.NeedSync()
	if ud.Field20_1 != 0 {
		ud.Field20_1--
	}
	if !u.Flags().Has(object.FlagDead) {
		playerUpdateHurt4F8100(int32(v2), playerUpdateHurtHooks4F8100[*server.Player]{
			loadPlayer: func() *server.Player {
				return ud.Player
			},
			isFemale: func(player *server.Player) bool {
				return player.Info().IsFemale()
			},
			loadDamageType: func() uint32 {
				return u.DamageType
			},
			audio: func(id sound.ID) {
				s.Audio.EventObj(id, u, 0, 0)
			},
		})
		if ud.Stamina < 100 {
			ud.Stamina += uint8(100 / s.TickRate())
		}
	}
	if ud.SpellCastStart != 0 && ud.BookCasting == 0 && (s.Frame()-ud.SpellCastStart) > spellTimeout {
		s.PlayerSpell(u) // (manual?) spell casting
		ud.SpellCastStart = 0
	}
	s.nox_xxx_playerInventory_4F8420(u)
	if oa1, ov68, ok := s.unitUpdatePlayerImplA(u); ok {
		s.unitUpdatePlayerImplB(u, oa1, ov68)
	}
	if u.HasEnchant(server.ENCHANT_RUN) && ud.State != server.PlayerState1 {
		nox_xxx_playerSetState_4FA020(u, server.PlayerState5)
	}
	s.questCheckSecretAreaNative421C70(u)
	s.abilities.harpoon.updatePlayer4F8100(u, ud)
}

func (s *Server) unitUpdatePlayerImplA(u *server.Object) (a1, v68 bool, _ bool) {
	ud := u.UpdateDataPlayer()
	pl := ud.Player
	switch ud.State {
	default:
		return a1, v68, true
	case server.PlayerState0, server.PlayerState5:
		if legacy.PlayerCanMove_4F9BC0(u) == 0 {
			return a1, v68, true
		}
		if pl.InventoryOverweight != 0 {
			if pl.Info().IsFemale() {
				s.Audio.EventObj(sound.SoundHumanFemaleExertionHeavy, u, 0, 0)
			} else {
				s.Audio.EventObj(sound.SoundHumanMaleExertionHeavy, u, 0, 0)
			}
			s.NetInformTextMsg(pl.PlayerIndex(), 13, 3)
			return a1, v68, true
		}
		v68 = true
		dp := pl.CursorPos().Sub(u.Pos())
		dx := float64(dp.X)
		dy := float64(dp.Y)
		a1 = false
		const runCursorDist = 100
		if !(ud.State != server.PlayerState5 && (dy*dy+dx*dx <= runCursorDist*runCursorDist) || s.Abils.IsActive(u, server.AbilityTreadLightly)) {
			// switch from walking to running
			a1 = true
			u.SpeedCur *= 2
			v67, v69 := s.PlayerAnimFrames(6)
			v25a := int(u.NetCode) + int(noxServer.Frame())
			v25 := v25a / (v69 + 1) % v67
			if !(v25 <= ((v25a-1)/(v69+1)%v67) || v25 != 2 && v25 != 8) {
				tiles := legacy.Get_nox_tile_defs_arr()
				if ti := legacy.Nox_xxx_tileNFromPoint_411160(u.Pos()); ti >= 0 && ti < len(tiles) {
					// emit sound based on the tile material
					switch tiles[ti].Field36 {
					case 2:
						// nop
					case 8:
						s.Audio.EventObj(sound.SoundRunOnWood, u, 0, 0)
					case 64:
						s.Audio.EventObj(sound.SoundRunOnDirt, u, 0, 0)
					case 128:
						s.Audio.EventObj(sound.SoundRunOnWater, u, 0, 0)
					case 0x400:
						s.Audio.EventObj(sound.SoundRunOnSnow, u, 0, 0)
					case 0x800:
						s.Audio.EventObj(sound.SoundRunOnMud, u, 0, 0)
					case 0x4000:
						// nop
					default:
						s.Audio.EventObj(sound.SoundRunOnStone, u, 0, 0)
					}
				}
			}
			if s.Rand.Logic.IntClamp(0, 100) <= 1 {
				s.Audio.EventObj(sound.SoundHumanMaleExertionLight, u, 0, 0)
			}
		}
		if legacy.Sub_4F9AB0(u) == 0 {
			if u.HasEnchant(server.ENCHANT_CONFUSED) {
				u.Direction2 = s.PlayerConfusedDirection4F7A40(u)
			}
			// update force based on direction, speed, etc
			u.ForceVec = u.ForceVec.Add(u.Direction2.Vec().Mul(u.SpeedCur))
		}
		if ud.State == server.PlayerState0 {
			v67, v69 := s.PlayerAnimFrames(4)
			v31 := int(u.NetCode) + int(noxServer.Frame())
			v32 := (v31 - 1) / (v69 + 1) % v67
			v33 := v31 / (v69 + 1) % v67
			if (!s.Abils.IsActive(u, server.AbilityTreadLightly) || a1) && v33 != v32 && (v33 == 3 || v33 == 9) {
				tiles := legacy.Get_nox_tile_defs_arr()
				if ti := legacy.Nox_xxx_tileNFromPoint_411160(u.Pos()); ti >= 0 && ti < len(tiles) {
					switch tiles[ti].Field36 {
					case 2:
						// nop
					case 8:
						s.Audio.EventObj(sound.SoundWalkOnWood, u, 0, 0)
					case 64:
						s.Audio.EventObj(sound.SoundWalkOnDirt, u, 0, 0)
					case 128:
						s.Audio.EventObj(sound.SoundWalkOnWater, u, 0, 0)
					case 0x400:
						s.Audio.EventObj(sound.SoundWalkOnSnow, u, 0, 0)
					case 0x800:
						s.Audio.EventObj(sound.SoundWalkOnMud, u, 0, 0)
					case 0x4000:
						// nop
					default:
						s.Audio.EventObj(sound.SoundWalkOnStone, u, 0, 0)
					}
				}
			}
		}
		return a1, v68, true
	case server.PlayerState1:
		if legacy.UpdateWeaponAttack_538960(u) == 0 {
			if pl.WeaponEquip&4 != 0 {
				nox_xxx_playerSetState_4FA020(u, server.PlayerState14)
				u.StateFrame = s.Frame()
			} else {
				nox_xxx_playerSetState_4FA020(u, server.PlayerState13)
				pl.UnarmedAttackAnimationWord &^= 0xff
			}
		}
		return a1, v68, true
	case server.PlayerState2:
		v67, v69 := s.PlayerAnimFrames(21)
		ud.AnimationFrame = uint8((int(s.Frame()) - int(u.StateFrame)) / (v69 + 1))
		if int(ud.AnimationFrame) >= v67 {
			ud.AnimationFrame = uint8(v67 - 1)
		}
		return a1, v68, true
	case server.PlayerState3:
		if (int(s.Frame()) - int(u.StateFrame)) > int(s.TickRate()) {
			nox_xxx_playerSetState_4FA020(u, server.PlayerState4)
			ud.MovementFlags &^= 0x20
			u.StateFrame = s.Frame()
			u.ObjFlags |= object.FlagShort | object.FlagAllowOverlap
			u.VelVec = types.Pointf{}
			u.ForceVec = types.Pointf{}
			u.ExternalAccel = types.Pointf{}
			s.CallOnPlayerDeath(u.ControllingPlayer(), nil) // TODO: set the killer
			s.scriptOnEvent(script.EventPlayerDeath)
		}
		return a1, v68, false
	case server.PlayerState4:
		if (int(s.Frame()) - int(u.StateFrame)) <= int(s.TickRate())/2 {
			return a1, v68, false
		}
		v41 := int(legacy.GameModeScoreLimit_40A020(1024))
		if !noxflags.HasGame(noxflags.GameModeElimination) || (v41 <= 0) || (int(pl.DeathCount) < v41) {
			if noxflags.HasGame(noxflags.GameOnline) && (pl.StatusFlags&1 == 0) {
				cb := s.Players.Control.Player(pl.Index())
				for it := cb.First(); it != nil; it = cb.Next() {
					if it.Code == player.CCAction {
						cb.Reset()
						legacy.Nox_xxx_playerRespawn_4F7EF0(u)
						return a1, v68, true
					}
				}
			}
			if legacy.Nox_server_doPlayersAutoRespawn_40A5F0() == 0 {
				return a1, v68, false
			}
			legacy.Nox_xxx_playerRespawn_4F7EF0(u)
			return a1, v68, true
		}
		if pl.StatusFlags&1 != 0 {
			a1 = pl.CameraTarget() != nil
			pl.CameraUnlock()
			for _, it := range s.Players.ListUnits() {
				pl2 := s.Players.ByID(int(it.NetCode))
				if !it.Flags().Has(object.FlagDead) && (pl2.StatusFlags&1 == 0) {
					pl.CameraToggle(it)
				}
			}
		} else {
			legacy.Nox_xxx_netNeedTimestampStatus_4174F0(pl, 32)
			s.PlayerGoObserver(pl, false, false)
			pl.CameraUnlock()
			s.nox_xxx_playerLeaveObsByObserved_4E60A0(u)
			if s.PlayerFollowLastTarget4F9E10(u, server.PlayerFollowLastTargetRuntime4F9E10{
				CameraFollow: playerCameraFollow_4E6060,
			}) == 0 {
				for _, it := range s.Players.ListUnits() {
					pl2 := s.Players.ByID(int(it.NetCode))
					if !it.Flags().Has(object.FlagDead) && (pl2.StatusFlags&1 == 0) {
						pl.CameraToggle(it)
					}
				}
			}
		}
		return a1, v68, false
	case server.PlayerState10:
		ud.AnimationFrame = 0
		return a1, v68, true
	case server.PlayerState12:
		v67, v69 := s.PlayerAnimFrames(3)
		v49 := (int(s.Frame()) - int(u.StateFrame)) / (v69 + 1)

		found := false
		for _, it := range s.Players.ListUnits() {
			ud2 := it.UpdateDataPlayer()
			if ud2.HarpoonTarg == u {
				found = true
				break
			}
		}
		if !found {
			u.ForceVec = u.Direction1.Vec().Mul(2 * u.SpeedCur)
		}
		if v49 >= v67 {
			// stop hovering after a jump?
			nox_xxx_playerSetState_4FA020(u, server.PlayerState0)
			u.ObjFlags &= 0xFFFFBFFF
			u.StateFrame = s.Frame()
		}
		a1 = v69 != 0
		return a1, v68, false
	case server.PlayerState13:
		u.ObjFlags &= 0xFFFFBFFE
		if legacy.Sub_4F9A80(u) != 0 {
			nox_xxx_playerSetState_4FA020(u, server.PlayerState0)
		}
		if noxflags.HasGame(noxflags.GameModeChat) || (pl.ArmorEquip&0x3000000 == 0) || legacy.Nox_xxx_monsterTestBlockShield_533E70(u) == 0 &&
			(int(s.Frame())-int(u.StateFrame)) <= int(s.TickRate())/4 {
			return a1, v68, true
		}
		nox_xxx_playerSetState_4FA020(u, server.PlayerState15)
		ud.AnimationFrame = 0
		return a1, v68, true
	case server.PlayerState14:
		v69, _ := s.PlayerAnimFrames(33)
		ud.AnimationFrame = uint8(v69 - 1)
		if int(s.Frame())-int(u.StateFrame) > int(s.TickRate()) {
			nox_xxx_playerSetState_4FA020(u, server.PlayerState13)
		}
		return a1, v68, true
	case server.PlayerState15:
		v67, v69 := s.PlayerAnimFrames(40)
		ud.AnimationFrame = uint8((int(s.Frame()) - int(u.StateFrame)) / (v69 + 1))
		if int(ud.AnimationFrame) >= v67 {
			nox_xxx_playerSetState_4FA020(u, server.PlayerState16)
			ud.AnimationFrame = uint8(v67 - 1)
		}
		return a1, v68, true
	case server.PlayerState16:
		v69, _ := s.PlayerAnimFrames(40)
		ud.AnimationFrame = uint8(v69 - 1)
		return a1, v68, true
	case server.PlayerState17:
		v67, v69 := s.PlayerAnimFrames(40)
		v11 := v67 - (int(s.Frame())-int(u.StateFrame))/(v69+1)
		if v11 >= v67 {
			ud.AnimationFrame = uint8(v67 - 1)
		} else {
			if v11 <= 0 {
				v11 = 0
				nox_xxx_playerSetState_4FA020(u, server.PlayerState13)
			}
			ud.AnimationFrame = uint8(v11)
		}
		return a1, v68, true
	case server.PlayerState18:
		v67, v69 := s.PlayerAnimFrames(48)
		ud.AnimationFrame = uint8((int(s.Frame()) - int(u.StateFrame)) / (v69 + 1))
		if int(ud.AnimationFrame) >= v67 {
			nox_xxx_playerSetState_4FA020(u, server.PlayerState13)
		}
		return a1, v68, true
	case server.PlayerState19:
		v67, v69 := s.PlayerAnimFrames(49)
		ud.AnimationFrame = uint8((int(s.Frame()) - int(u.StateFrame)) / (v69 + 1))
		if int(ud.AnimationFrame) >= v67 {
			nox_xxx_playerSetState_4FA020(u, server.PlayerState13)
		}
		return a1, v68, true
	case server.PlayerState20:
		v67, v69 := s.PlayerAnimFrames(47)
		ud.AnimationFrame = uint8((int(s.Frame()) - int(u.StateFrame)) / (v69 + 1))
		if int(ud.AnimationFrame) >= v67 {
			nox_xxx_playerSetState_4FA020(u, server.PlayerState13)
		}
		return a1, v68, true
	case server.PlayerState21:
		v69, v67 := s.PlayerAnimFrames(30)
		ud.AnimationFrame = uint8((int(s.Frame()) - int(u.StateFrame)) / (v67 + 1))
		if int(ud.AnimationFrame) >= v69 {
			nox_xxx_playerSetState_4FA020(u, server.PlayerState13)
		}
		return a1, v68, true
	case server.PlayerState22:
		v69, _ := s.PlayerAnimFrames(31)
		ud.AnimationFrame = uint8(v69 - 1)
		return a1, v68, true
	case server.PlayerState23:
		v67, v69 := s.PlayerAnimFrames(50)
		ud.AnimationFrame = uint8((int(s.Frame()) - int(u.StateFrame)) / (v69 + 1))
		if int(ud.AnimationFrame) >= v67 {
			nox_xxx_playerSetState_4FA020(u, server.PlayerState13)
		}
		return a1, v68, true
	case server.PlayerState24:
		v67, v69 := s.PlayerAnimFrames(19)
		ud.AnimationFrame = uint8((int(s.Frame()) - int(u.StateFrame)) / (v69 + 1))
		if int(ud.AnimationFrame) >= v67 {
			nox_xxx_playerSetState_4FA020(u, server.PlayerState13)
		}
		return a1, v68, true
	case server.PlayerStateShakeFist:
		v67, v69 := s.PlayerAnimFrames(20)
		ud.AnimationFrame = uint8((int(s.Frame()) - int(u.StateFrame)) / (v69 + 1))
		if int(ud.AnimationFrame) >= v67 {
			nox_xxx_playerSetState_4FA020(u, server.PlayerState13)
		}
		return a1, v68, true
	case server.PlayerStateLaugh:
		v67, v69 := s.PlayerAnimFrames(15)
		ud.AnimationFrame = uint8((int(s.Frame()) - int(u.StateFrame)) / (v69 + 1))
		if int(ud.AnimationFrame) >= v67 {
			nox_xxx_playerSetState_4FA020(u, server.PlayerState13)
		}
		return a1, v68, true
	case server.PlayerState27:
		v67, v69 := s.PlayerAnimFrames(16)
		ud.AnimationFrame = uint8((int(s.Frame()) - int(u.StateFrame)) / (v69 + 1))
		if int(ud.AnimationFrame) >= v67/2 {
			nox_xxx_playerSetState_4FA020(u, server.PlayerStatePoint)
			ud.AnimationFrame = uint8(v67 / 2)
		}
		return a1, v68, true
	case server.PlayerStatePoint:
		v67, _ := s.PlayerAnimFrames(16)
		ud.AnimationFrame = uint8(v67 / 2)
		if (int(s.Frame()) - int(u.StateFrame)) > 0x14 {
			nox_xxx_playerSetState_4FA020(u, server.PlayerState29)
			ud.AnimationFrame = uint8(v67 / 2)
		}
		return a1, v68, true
	case server.PlayerState29:
		v67, v69 := s.PlayerAnimFrames(16)
		ud.AnimationFrame = uint8(v67/2 + (int(s.Frame())-int(u.StateFrame))/(v69+1))
		if int(ud.AnimationFrame) >= v67 {
			nox_xxx_playerSetState_4FA020(u, server.PlayerState13)
		}
		return a1, v68, true
	case server.PlayerStateRecoil:
		v67, v69 := s.PlayerAnimFrames(52)
		ud.AnimationFrame = uint8((int(s.Frame()) - int(u.StateFrame)) / (v69 + 1))
		if int(ud.AnimationFrame) >= v67 {
			nox_xxx_playerSetState_4FA020(u, server.PlayerState13)
			ud.RecoilStartFrame = 0
		}
		return a1, v68, true
	case server.PlayerState32:
		v67, _ := s.PlayerAnimFrames(54)
		ud.AnimationFrame = uint8(v67 / 2)
		if (int(s.Frame()) - int(u.StateFrame)) > 0x14 {
			nox_xxx_playerSetState_4FA020(u, server.PlayerState33)
			ud.AnimationFrame = uint8(v67 / 2)
		}
		return a1, v68, true
	case server.PlayerState33:
		v67, v69 := s.PlayerAnimFrames(54)
		ud.AnimationFrame = uint8(v67/2 + (int(s.Frame())-int(u.StateFrame))/(v69+1))
		if int(ud.AnimationFrame) >= v67 {
			nox_xxx_playerSetState_4FA020(u, server.PlayerState13)
		}
		return a1, v68, true
	}
}

func (s *Server) unitUpdatePlayerImplB(u *server.Object, a1, v68 bool) {
	ud := u.UpdateDataPlayer()
	pl := ud.Player
	orientationOnly := false
	cb := s.Players.Control.Player(pl.Index())
	if cb.IsEmpty() {
		goto LABEL_247
	}
	if (ud.State == server.PlayerState0 || ud.State == server.PlayerState5) && legacy.Sub_4F9A80(u) == 0 {
		nox_xxx_playerSetState_4FA020(u, server.PlayerState13)
		u.StateFrame = s.Frame()
	}
	ud.MovementFlags &^= 0x2 | 0x4 | 0x8 | 0x10
	if pl.StatusFlags&3 != 0 {
		goto LABEL_247
	}
	orientationOnly = s.Spells.Dur.SpellDurationDuplicate4FEE50(int32(spell.SPELL_FORCE_OF_NATURE), u) != 0
	for it := cb.First(); it != nil; it = cb.Next() {
		if orientationOnly && it.Code != player.CCOrientation {
			continue
		}
		switch it.Code {
		case player.CCOrientation:
			if !u.HasEnchant(server.ENCHANT_FREEZE) &&
				(!noxflags.HasGame(noxflags.GameModeQuest) || ud.TradeSession == nil) &&
				!s.Abils.IsActive(u, server.AbilityBerserk) {
				u.Direction2 = server.Dir16(it.Uint16())
			}
		case player.CCMoveForward, player.CCMoveBackward, player.CCMoveLeft, player.CCMoveRight:
			if legacy.PlayerCanMove_4F9BC0(u) != 0 {
				s.Spells.Dur.SpellDurationCancelSelected4FEE90(u)
				if !s.Abils.IsActive(u, server.AbilityBerserk) &&
					(ud.State != server.PlayerState1 || (pl.WeaponEquip&0x47F0000 != 0) && s.PlayerActionState4FA2B0(u) != 29) {
					if ud.State == server.PlayerState16 {
						nox_xxx_playerSetState_4FA020(u, server.PlayerState17)
					} else {
						if a1 {
							nox_xxx_playerSetState_4FA020(u, server.PlayerState5)
						} else {
							nox_xxx_playerSetState_4FA020(u, server.PlayerState0)
						}
						if it.Uint8()&2 != 0 {
							ud.MovementFlags |= 0x1
						} else {
							ud.MovementFlags &^= 0x1
						}
						switch it.Code {
						case player.CCMoveForward:
							ud.MovementFlags |= 0x8
						case player.CCMoveBackward:
							ud.MovementFlags |= 0x10
						case player.CCMoveLeft:
							ud.MovementFlags |= 0x4
						case player.CCMoveRight:
							ud.MovementFlags |= 0x2
						}
						u.StateFrame = s.Frame()
					}
				}
			}
		case player.CCAction:
			if legacy.PlayerCanAttack_4F9C40(u) != 0 {
				if !noxflags.HasGame(noxflags.GameModeChat) && legacy.Nox_xxx_checkWinkFlags_4F7DF0(u) == 0 {
					s.PlayerInputAttack4F9C70(u, server.PlayerInputAttackRuntime4F9C70{
						SetState: nox_xxx_playerSetState_4FA020,
						BuffOff: func(unit *server.Object, buff int32) int32 {
							return s.SpellBuffOff4FF5B0(unit, buff, server.SpellBuffOffRuntime4FF5B0{
								ResetPlayerProtection: func(player *server.Player, flags uint32) {
									legacy.Nox_xxx_playerResetProtectionCRC_56F7D0(player.ProtUnitBuffs, int(flags))
								},
							})
						},
					})
				}
				if ud.State == server.PlayerState10 {
					nox_xxx_playerSetState_4FA020(u, server.PlayerState13)
				}
			}
		case player.CCJump:
			if legacy.PlayerCanMove_4F9BC0(u) == 0 || s.Abils.IsActive(u, server.AbilityBerserk) ||
				s.Abils.IsActiveVal(u, server.AbilityWarcry) {
				break
			}
			s.Spells.Dur.SpellDurationCancelSelected4FEE90(u)
			if pl.InventoryOverweight != 0 {
				if pl.Info().IsFemale() {
					s.Audio.EventObj(sound.SoundHumanFemaleExertionHeavy, u, 0, 0)
				} else {
					s.Audio.EventObj(sound.SoundHumanMaleExertionHeavy, u, 0, 0)
				}
				s.NetInformTextMsg(pl.PlayerIndex(), 13, 3)
			} else if legacy.SpendPlayerStamina_4F7D30(u, 90) != 0 {
				if u.HasEnchant(server.ENCHANT_CONFUSED) {
					u.Direction2 = s.PlayerConfusedDirection4F7A40(u)
				}
				u.ObjFlags |= 0x4000
				nox_xxx_playerSetState_4FA020(u, server.PlayerState12)
				u.StateFrame = s.Frame()
				return
			}
		case player.CCSpellGestureUp, player.CCSpellGestureDown,
			player.CCSpellGestureLeft, player.CCSpellGestureRight,
			player.CCSpellGestureUpperRight, player.CCSpellGestureUpperLeft,
			player.CCSpellGestureLowerRight, player.CCSpellGestureLowerLeft:
			// If the appropriate flag is set, reset countdown for manual casting
			// every phoneme press
			u.PlayerActionPhoneme(it.Code, resetCountdownPerPhoneme)
		case player.CCSpellPatternEnd:
			nox_xxx_playerSetState_4FA020(u, server.PlayerState13)
			if !noxflags.HasGame(noxflags.GameModeChat) {
				if ud.SpellCastStart != 0 {
					s.PlayerSpell(u)
					ud.SpellCastStart = 0
				} else {
					targ := s.getObjectFromNetCode(int(it.Uint32()))
					legacy.Nox_xxx_playerDoSchedSpell_4FB0E0(u, targ)
				}
			}
		case player.CCCastQueuedSpell:
			nox_xxx_playerSetState_4FA020(u, server.PlayerState13)
			if !noxflags.HasGame(noxflags.GameModeChat) {
				if ud.SpellCastStart != 0 {
					s.PlayerSpell(u)
					ud.SpellCastStart = 0
				}
				ud.SpellTargetX = pl.CursorVec.X
				ud.SpellTargetY = pl.CursorVec.Y
				targ := s.getObjectFromNetCode(int(it.Uint32()))
				legacy.Nox_xxx_playerDoSchedSpell_4FB0E0(u, targ)
			}
		case player.CCCastMostRecentSpell:
			if !noxflags.HasGame(noxflags.GameModeChat) {
				if ud.SpellCastStart != 0 {
					s.PlayerSpell(u)
					ud.SpellCastStart = 0
				}
				ud.SpellTargetX = pl.CursorVec.X
				ud.SpellTargetY = pl.CursorVec.Y
				targ := s.getObjectFromNetCode(int(it.Uint32()))
				legacy.Nox_xxx_playerDoSchedSpellQueue_4FB1D0(u, targ)
			}
		}
	}

LABEL_247:
	if v68 && ud.State != server.PlayerState0 && ud.State != server.PlayerState5 {
		if s.Abils.IsActive(u, server.AbilityTreadLightly) {
			s.abilities.DisableAbility(u, server.AbilityTreadLightly)
		}
	}
}

func sub_4E7540(a1, a2 server.Obj) {
	legacy.RecordPlayerAttribution_4E7540(server.ToObject(a1), server.ToObject(a2))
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

func playerSuddedDeath4F9E70(u *server.Object) {
	v1 := memmap.Uint32(0x5D4594, 1392)
	h := u.HealthData
	if !u.Flags().Has(object.FlagDead) && h != nil && h.Cur != 0 && (noxServer.Frame()%(v1*noxServer.TickRate()/uint32(h.Max))) == 0 {
		legacy.ApplyDirectDamage_4EE5E0(u, 1)
	}
}

func sub_4F9ED0(u *server.Object) {
	s := u.Server()
	ud := u.UpdateDataPlayer()
	h := u.HealthData
	if u.Flags().Has(object.FlagDead) {
		return
	}
	if h != nil && (s.Frame()-u.DamageFrame) > s.TickRate() {
		if h.Cur < h.Max && h.Max != 0 {
			div := 300 * s.TickRate() / uint32(h.Max)
			if div == 0 {
				div = 1
			}
			if s.Frame()%div == 0 {
				legacy.AdjustUnitHP_4EE460(u, 1)
			}
		}
	}
	if ud.ManaCur < ud.ManaMax && ud.ManaMax != 0 {
		div := 300 * s.TickRate() / uint32(ud.ManaMax)
		if div == 0 {
			div = 1
		}
		if s.Frame()%div == 0 {
			legacy.Nox_xxx_playerManaAdd_4EEB80(u, 1)
		}
	}
}

func nox_xxx_updatePixie_53CD20(u *server.Object) {
	s := u.Server()
	ss := noxServer
	ud := u.UpdateDataPixie()
	if memmap.Uint32(0x5D4594, 2488696) == 0 {
		dt := s.Balance.Float("PixieReturnTimeout")
		*memmap.PtrUint32(0x5D4594, 2488696) = s.SecToFramesF(dt)
	}

	if deadline := ud.Deadline; deadline != 0 && s.Frame() > deadline {
		asObjectS(u).Delete()
		return
	}

	if targ := ud.Target; targ != nil {
		if targ.Flags().HasAny(object.FlagDestroyed | object.FlagDead) {
			ud.Target = nil
		}
	}
	owner := u.ObjOwner
	if u.Flags().Has(object.FlagEnabled) {
		if s.Frame()-u.StateFrame > s.TickRate()/4 {
			targ := s.PixieFindTarget(u)
			ud.Target = targ
			if targ == owner {
				ud.Target = nil
			}
			u.StateFrame = s.Frame()
		}
	} else {
		ud.Target = nil
	}
	if owner != nil && owner.Class().HasAny(object.ClassPlayer) && owner.Flags().HasAny(object.FlagNoUpdate) {
		ud.Target = nil
	}
	if targ := ud.Target; targ != nil {
		server.PixieIdleAnimate(u, targ.Pos().Sub(u.Pos()), 32)
	} else {
		s.Map.EachMissileInCircle(u.PosVec, 200.0, func(it *server.Object) bool {
			if noxPixieObjID == 0 {
				noxPixieObjID = noxServer.Types.PixieID()
			}
			if int(it.TypeInd) != noxPixieObjID {
				return true
			}
			if it != u && u.ObjOwner == it.ObjOwner {
				server.PixieIdleAnimate(u, it.Pos().Sub(u.Pos()), 16)
			}
			return true
		})
		if owner != nil {
			pos1, pos2 := u.Pos(), owner.Pos()
			if s.MapTraceRay9(pos1, pos2) {
				server.PixieIdleAnimate(u, pos2.Sub(pos1), 25)
			}
		} else {
			pos1, pos2 := u.Pos(), u.ReferencePos
			if s.MapTraceRay9(pos1, pos2) {
				server.PixieIdleAnimate(u, pos2.Sub(pos1), 25)
			}
		}
	}
	u.LinearDrag = 0.9
	u.ForceVec = u.Direction2.Vec().Mul(u.SpeedCur)
	if (s.Frame()&8 == 0) && owner != nil {
		if s.MapTraceVision(u, owner) {
			ud.LastOwnerVisibleFrame = s.Frame()
		}
		if s.Frame()-ud.LastOwnerVisibleFrame > memmap.Uint32(0x5D4594, 2488696) {
			ss.nox_xxx_teleportPixie_4FD050(u, owner)
			ud.LastOwnerVisibleFrame = s.Frame()
		}
	}
}

func (s *Server) nox_xxx_teleportPixie_4FD050(u *server.Object, owner *server.Object) {
	s.Server.PixieTeleport4FD050(u, owner, s.nox_xxx_moveUpdateSpecial_517970)
}

func (s *Server) nox_xxx_teleportAllPixies_4FD090(u *server.Object) {
	s.Server.PixieTeleportAll4FD090(
		u,
		func() uint32 { return uint32(noxPixieObjID) },
		s.nox_xxx_teleportPixie_4FD050,
	)
}

func updatePlayerObserver_4E62F0(playerUnit *server.Object) {
	s := noxServer
	unit := asObjectS(playerUnit)
	update := (*server.PlayerUpdateData)(unit.UpdateData)
	observer := update.Player
	playerObserverPrepare_4E62F0(
		&update.TeleportMarkers,
		unit.NeedSync,
		noxflags.HasEngine(noxflags.EngineReplayRead),
		func() *server.Object { return observer.CameraFollowObj },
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
			if nox_xxx_playerGetPossess_4DDF30(unit.SObj()) == nil && !noxflags.HasGame(noxflags.GameModeQuest) {
				found := playerObserverClosestOwnedMonster_4E6800(unit.SObj(), &observer.ViewCenterPos, s.Map.EachObjInRect)
				if found != nil && found != observer.CameraFollowObj {
					playerCameraFollow_4E6060(observer.PlayerUnit, found)
					observer.ObserverFreeCamera = 0
				} else {
					playerCameraUnlock_4E6040(observer.PlayerUnit)
					observer.ObserverFreeCamera = 1
				}
				continue
			}
		}
		if legacy.InternetGameFlag_85B7B0() != 0 && noxflags.HasGame(noxflags.GameFlag15|noxflags.GameFlag16) && legacy.Sub_509CF0(observer.Field2096(), observer.PlayerClass(), observer.Field2068) == 0 {
			s.NetInformTextMsg(observer.PlayerIndex(), 17, 0)
			control.Active = false
			continue
		}
		if observer.StatusFlags&0x20 != 0 {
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
						legacy.Sub_4D79C0(unit)
					},
					full: func(unit *server.Object) {
						s.NetPriMsgToPlayer(unit, "GeneralPrint:QuestGameFull", 0)
					},
					leaveWarpGate: func(unit *server.Object) {
						legacy.Sub_4D7480(unit)
					},
					leave: s.PlayerLeaveMonsterObserver,
				},
			) {
				continue
			}
		} else if playerObserverMustLeaveForGameState_4E62F0(
			observer,
			func() bool { return legacy.Sub_40A740() != 0 },
			func() bool { return noxflags.HasGame(noxflags.GameFlag16) },
			func() bool { return legacy.Nox_xxx_gamePlayIsAnyPlayers_40A8A0() != 0 },
			func(observer *server.Player) bool { return legacy.Sub_40AA70(observer) != 0 },
		) {
			s.PlayerLeaveMonsterObserver(observer)
			control.Active = false
			continue
		}
		if noxflags.HasEngine(noxflags.EngineNoRendering) && unit.SObj() == s.Players.HostUnit() {
			control.Active = false
			continue
		}
		if nox_xxx_playerGetPossess_4DDF30(unit.SObj()) == nil {
			legacy.Sub_4DF3C0(observer)
			legacy.Nox_xxx_playerLeaveObserver_0_4E6AA0(observer)
			playerCameraUnlock_4E6040(unit.SObj())
			if !noxflags.HasGame(noxflags.GameModeQuest) {
				spawnPos := s.nox_xxx_mapFindPlayerStart_4F7AB0(observer.PlayerUnit)
				asObjectS(observer.PlayerUnit).SetPos(spawnPos)
			}
			control.Active = false
			continue
		}
		nox_xxx_playerObserveClear_4DDEF0(unit.SObj())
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
