package opennox

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"log/slog"
	"path/filepath"
	"strings"
	"unsafe"

	"github.com/opennox/libs/common"
	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/ifs"
	"github.com/opennox/libs/log"
	"github.com/opennox/libs/noxnet"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/script"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/types"
	"github.com/opennox/nat"
	"github.com/opennox/noxcrypt"

	"github.com/opennox/libs/console"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/cnxz"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

var (
	noxServer *Server
)

func init() {
	legacy.GetServer = func() legacy.Server {
		return noxServer
	}
}

func nox_xxx_checkGameFlagPause_413A50() bool {
	return noxflags.HasGame(noxflags.GamePause)
}

// GAME.EXE 0040A1A0 (PE32 file offset 0xA1A0) expires the enabled timer after its deadline.
func matchTimerExpired_40A1A0() int {
	return bool2int((legacy.GameModeTimeLimitMinutes_40A180(noxflags.GetGame()) != 0 || noxServer.matchCountdownOverride_5D539C) &&
		legacy.MatchTimerEnabled_40A220() != 0 &&
		platformTicks() > memmap.Uint64(0x5D4594, legacy.MatchTimerDeadlineMillisOffset_5D5320))
}

func init() {
	nat.Log = log.New("nat").Logger
	nat.LogUPNP = log.New("nat-upnp").Logger
}

func NewServer(log *slog.Logger, pr console.Printer, sm *strman.StringManager) *Server {
	s := &Server{
		Server: server.New(log, pr, sm),
	}
	s.Server.ExtServer = unsafe.Pointer(s)
	s.Server.CurrentMapFilename_409B30 = legacy.CurrentMapFilename_409B30
	s.NetSendPacketXxx = legacy.QueueImportantPacket_4E5030
	s.NetStr.OnDiscover = nox_xxx_servNetInitialPackets_552A80_discover
	s.NetStr.OnExtPacket = handleGameExPacket_10002680
	s.NetStr.GetMaxPlayers = func() int {
		return s.getServerMaxPlayers()
	}
	s.NetXferLocal = netXferLocal
	s.ObjectByNetCode = s.getObjectFromNetCode
	s.configUnbind = []func(){
		configBoolPtr("network.xor", "NOX_NET_XOR", true, &s.NetStr.Xor),
		configBoolPtr("network.port_forward", "NOX_NET_NAT", true, &s.Server.UseNAT),
		configHiddenBoolPtr("network.debug", "NOX_DEBUG_NET", &s.NetStr.Debug),
	}
	s.initMetrics()
	s.abilities.Init(s)
	s.ai.Init(s)
	s.noxScript.Init(s)
	server.BindObjectUpdateGo("TriggerUpdate", s.updateTriggerNative53B1B0)
	server.BindObjectUpdateGo("ToggleUpdate", s.updateToggleNative53B060)
	server.BindObjectUpdateGo("ElevatorUpdate", s.updateElevatorNative53B5D0)
	server.BindObjectUpdateGo("ElevatorShaftUpdate", s.updateElevatorShaftNative53B380)
	server.BindObjectUpdateGo("SwitchUpdate", s.updateSwitchNative53B320)
	server.BindObjectUpdateGo("TrapDoorUpdate", s.updateTrapDoorNative53DE80)
	s.MapSend.OnEndReceive = legacy.MarkWorldObjectsForPlayerSync_4DE410
	s.Objs.DefaultPickup = pickupDefault_4F31E0
	s.Objs.XFerInvLight = legacy.Get_nox_xxx_XFerInvLight_4F5AA0()
	return s
}

type Server struct {
	*server.Server
	spells          serverSpells
	abilities       serverAbilities
	srvReg          srvReg
	noxScript       noxScript
	ai              aiData
	quest           questServer
	springs         serverSprings
	mapSwitchWPName string
	configUnbind    []func()

	eliminationObserverRulesApplied_74E734 bool // GAME.EXE 0x4D2E31 checks whether the rules were applied.
	matchCountdownOverride_5D539C          bool // GAME.EXE 0040A2EA sets the override and 0040A578 clears it.
}

func (s *Server) Close() {
	s.maybeStopRegister()
	for _, unbind := range s.configUnbind {
		unbind()
	}
	s.configUnbind = nil
	s.Server.Close()
}

func (s *Server) S() *server.Server {
	return s.Server
}

func (s *Server) EliminationObserverRulesApplied_74E734() bool {
	return s.eliminationObserverRulesApplied_74E734
}

// MatchCountdownOverrideActive_40A300 reads the flag used for sudden death and Quest exits.
// GAME.EXE 0040A300 is at PE32 file offset 0xA300.
func (s *Server) MatchCountdownOverrideActive_40A300() bool {
	return s.matchCountdownOverride_5D539C
}

func (s *Server) NoxScriptC() legacy.NoxScript {
	return &s.noxScript
}

func (s *Server) Update() bool {
	defer noxPerfmon.startProfileServer()()
	if !s.Server.Update() {
		if debugMainloop {
			gameLog.Println("gameStateFunc exit")
		}
		return false
	}
	return true
}

// updateWorldObjects_51B100 runs the world object simulation for one tick.
// GAME.EXE PE32 file offset 0x11B100.
func (s *Server) updateWorldObjects_51B100() {
	s.applyPlayerEquipmentAndUpdateCursorTargets_51B107()
	s.updateUpdatableObjectsAndQueueCollisions_51B13B()
	s.updateMissilesAndCommitMovement_51B3C8()
	s.resolveQueuedObjectCollisions_511850()
	s.commitUnitMovementAndTickStatuses_51B43F()
	legacy.UpdateSecretWallMotion_51B5D8()
	legacy.ProcessObjectDecay_511750()
	legacy.Nox_server_checkVictory_509A60()
}

// resolveQueuedObjectCollisions_511850 integrates velocity and doors in five
// substeps, then drains the collision queue. GAME.EXE PE32 offset 0x111850.
func (s *Server) resolveQueuedObjectCollisions_511850() {
	legacy.Nox_xxx_allocHitArray_5486D0()
	for range 5 {
		legacy.Nox_xxx_updateObjectsVelocity_5118A0(0.2)
		legacy.UpdateQueuedDoors_548B60()
	}
	for legacy.PendingCollisionHeadWord_833EB0() != 0 {
		obj := legacy.PopPendingCollision_537700()
		if !obj.Class().Has(object.ClassDoor) {
			s.Objs.AddToUpdatable(obj)
		}
	}
	legacy.Nox_xxx_collide_548740()
}

// commitUnitMovementAndTickStatuses_51B43F walks the updatable list after
// collisions. GAME.EXE PE32 file offset 0x11B43F starts this pass.
func (s *Server) commitUnitMovementAndTickStatuses_51B43F() {
	for obj := s.Objs.UpdatableList; obj != nil; obj = obj.UpdatableNext {
		obj.CommitMovementAndRefreshSpeed_51B453()
		if (obj.SlowStacks != 0 || obj.PoisonLevel != 0) && int16(obj.StatusTimer) > 0 {
			obj.StatusTimer--
			if obj.StatusTimer == 0 {
				if obj.SlowStacks != 0 {
					obj.SlowStacks--
				}
				if obj.PoisonLevel != 0 && !obj.Flags().Has(object.FlagDead) {
					legacy.UpdatePoison_4EE8F0(obj, 1)
				}
				obj.StatusTimer = 1000
			}
		}
		legacy.UpdateUnitBuffs_4FF620(obj)
		if poisonLevel := obj.PoisonLevel; poisonLevel != 0 {
			if h := obj.HealthData; h != nil && h.Max > 0 && h.Cur > 0 {
				dmg := 1
				if noxflags.HasGame(noxflags.GameModeQuest) {
					dmg += 1
				}
				if h.PoisonAppliedFrame == 0 || (noxServer.Frame()-h.PoisonAppliedFrame) > 60 {
					if poisonLevel > 8 || noxServer.Frame()%uint32(128>>(poisonLevel-1)) == 0 {
						obj.CallDamage(nil, nil, dmg, object.DamagePoison)
					}
				}
			}
		}
	}
}

func (s *Server) nox_xxx_updateServer_4D2DA0(ticks uint64) {
	if legacy.WOLReconnectScheduled_655510() == 1 && s.Frame() == uint32(legacy.WOLReconnectAttemptFrame_655518()) {
		legacy.AttemptWOLReconnect_41E390()
	}
	legacy.CheckMatchTimeLimit_5096F0()
	if noxflags.HasGame(noxflags.GameRoundEnded) {
		return
	}
	if noxflags.HasGame(noxflags.GameOnline) {
		legacy.ProcessBanExpirations_416720()
		if !noxflags.HasGame(noxflags.GameModeChat) && legacy.ServerSettingFlagEnabled_409F40(legacy.ServerRuleCamperAlarm) != 0 {
			s.Players.Camper.Update()
		}
	}
	if noxflags.HasGame(noxflags.GameModeElimination) {
		if legacy.EliminationGraceElapsed_40AA00() != 0 {
			if !s.eliminationObserverRulesApplied_74E734 {
				s.applyEliminationObserverRules_4D2FF0()
			}
		} else {
			s.eliminationObserverRulesApplied_74E734 = false
		}
		if !noxflags.HasGame(noxflags.GameSuddenDeath) && !s.matchCountdownOverride_5D539C {
			for player := s.Players.First(); player != nil; player = s.Players.Next(player) {
				if int(player.DeathCount) > 0 {
					if legacy.EliminationGraceElapsed_40AA00() == 0 {
						break
					}
					if noxflags.HasGamePlay(noxflags.GameplayUseTeams) {
						if s.Teams.Count() >= legacy.SuddenDeathPlayerThreshold_40AA40() {
							break
						}
						for team := s.Teams.First(); team != nil; team = s.Teams.Next(team) {
							if legacy.Nox_xxx_countNonEliminatedPlayersInTeam_40A830(team) == 1 {
								s.StartMatchCountdownOverride_40A2A0(int(s.Balance.Float("SuddenDeathCountdown")), "Settings.c:SuddenDeathImminent")
								break
							}
						}
					} else {
						if legacy.CountRoundParticipants_40A770() < legacy.SuddenDeathPlayerThreshold_40AA40() {
							s.StartMatchCountdownOverride_40A2A0(int(s.Balance.Float("SuddenDeathCountdown")), "Settings.c:SuddenDeathImminent")
						}
					}
					break
				}
			}
		}
	}
	if legacy.LatencyCompensationReportPending_40A6B0() != 0 {
		settings := getServerSettings()
		s.NetPrintCompToAll(int(*(*uint32)(unsafe.Pointer(&settings.LatencyCompensationMode))))
		legacy.SetLatencyCompensationReportPending_40A6A0(0)
	}
	if (ticks - *memmap.PtrUint64(0x5D4594, 1548692)) > 0x1F4 {
		legacy.Nox_xxx_netReportAllLatency_4D3050()
		*memmap.PtrUint64(0x5D4594, 1548692) = ticks
	}
	if noxflags.HasGame(noxflags.GameModeChat) && legacy.PrivateChatTeamsEnabled_40A740() == 0 && s.Teams.Count() != 0 && !noxflags.HasGamePlay(noxflags.GameplayAutoAssignTeams) {
		legacy.AssignPlayersToNearestChatTeam_4183C0()
	}
	if noxflags.HasGame(noxflags.GameModeQuest) {
		legacy.RecoverQuestObservers_4D7150()
		legacy.ProcessQuestExitTimeout_4D71F0()
		legacy.Nox_server_checkWarpGate_4D7600()
		pollQuestShutdownSaves_4DCE00()
		legacy.ExpireQuestPlayerState_4D7A80()
	}
}

func (s *Server) applyEliminationObserverRules_4D2FF0() {
	if legacy.CheckMatchEntryEligibility_40AA70(nil) != 0 {
		s.eliminationObserverRulesApplied_74E734 = true
		return
	}
	for player := s.Players.First(); player != nil; player = s.Players.Next(player) {
		if player.StatusFlags&1 != 0 {
			legacy.SetPlayerStatus_4174F0(player, 256)
		}
	}
	s.eliminationObserverRulesApplied_74E734 = true
}

// StartMatchCountdownOverride_40A2A0 installs a countdown for sudden death or a Quest exit.
// GAME.EXE 0040A2A0 is at PE32 file offset 0xA2A0.
func (s *Server) StartMatchCountdownOverride_40A2A0(seconds int, noticeKey strman.ID) {
	*memmap.PtrUint64(0x5D4594, legacy.MatchTimerDeadlineMillisOffset_5D5320) = platformTicks() + 1_000*uint64(seconds)
	legacy.SetMatchTimerEnabled_40A1F0(1)
	if noticeKey != "" {
		s.NetPrintLineToAll(noticeKey)
	}
	s.matchCountdownOverride_5D539C = true
}

// SetGameModeTimeLimitMinutes_40A040 updates the mode's limit byte and the live deadline.
// GAME.EXE 0040A040 is at PE32 file offset 0xA040.
func (s *Server) SetGameModeTimeLimitMinutes_40A040(modeFlags int, minutes int) {
	modeRuleIndex := legacy.GameModeRuleIndex_409A70(modeFlags)
	limitOffset := legacy.GameModeTimeLimitMinutesOffset_5D5340 + uintptr(modeRuleIndex)
	if memmap.Uint8(0x5D4594, limitOffset) == byte(minutes) {
		return
	}
	if noxflags.HasGame(noxflags.GameSuddenDeath) || s.matchCountdownOverride_5D539C {
		message := s.Strings().GetStringInFile("NotInSuddenDeath", "settings.c")
		nox_xxx_printCentered_445490(message)
		return
	}
	legacy.MarkServerSettingsDirty_40A670()
	if nox_client_isConnected() {
		if minutes == 0 {
			message := s.Strings().GetStringInFile("parsecmd.c:timedisabled", "settings.c")
			nox_xxx_printCentered_445490(message)
		} else {
			message := s.Strings().GetStringInFile("parsecmd.c:timeset", "settings.c")
			nox_xxx_printCentered_445490(fmt.Sprintf(message, minutes))
			if legacy.HasMatchOpponents_40A8A0() == 0 {
				message := s.Strings().GetStringInFile("TimeLimitDeferred", "settings.c")
				nox_xxx_printCentered_445490(message)
			}
		}
	}
	*memmap.PtrUint8(0x5D4594, limitOffset) = byte(minutes)
	*memmap.PtrUint64(0x5D4594, legacy.MatchTimerDeadlineMillisOffset_5D5320) = platformTicks() + 60_000*uint64(minutes)
}

func (s *Server) tickRunningMatch_4D2A43(tickTime uint64) bool {
	s.nox_xxx_updateServer_4D2DA0(tickTime)
	s.Nox_server_netMaybeSendInitialPackets_4DEB30()
	s.nox_xxx_netlist_4DEB50()
	if !mainloopContinue {
		return false
	}
	s.MapSend.Update()
	s.NetXfer.Update(s.FrameTS())
	if !noxflags.HasGame(noxflags.GamePause) {
		s.updateWorldObjects_51B100()
		legacy.UpdateItemRespawns_4EC720()
		if noxflags.HasGame(noxflags.GameModeQuest) {
			s.S().MonsterSpawnTick50D890(server.MonsterSpawnDeleteRuntime50E210{
				DelayedDelete: s.DelayedDelete,
			})
			legacy.RefreshQuestDifficulty_4E4170()
		}
		nox_xxx_spellBookReact_4FCB70()
		s.abilities.Update()
		s.noxScript.ActRun()
		s.ScriptTick()
		legacy.UpdateVotes_506F30()
		s.deletedObjectsUpdate()
	}
	if err := s.updateRemotePlayers(); err != nil {
		gameLog.Println("update remote players:", err)
		return false
	}
	s.ObjectsAddPending()
	if legacyInputSlotElapsed_4160F0(0x10, s.SecToFrames(10)) {
		s.ProtectTypeCheck()
		markLegacyInputSlotFrame_4160D0(16)
	}
	if noxflags.HasGame(noxflags.GameOnline) && false && !noxflags.HasGame(noxflags.GameModeChat) && legacyInputSlotElapsed_4160F0(0xF, s.SecToFrames(60)) {
		legacy.FlushGameStatsReport_4263C0()
		markLegacyInputSlotFrame_4160D0(15)
	}
	return true
}

func quitStartFrame_446040() uint32 {
	return quitStartFrame_69DF3C
}

func (s *Server) finishServerTick_4D2B4D() {
	if noxflags.HasEngine(noxflags.EngineReplayWrite | noxflags.EngineReplayRead) {
		legacy.RunReplayObjectChecksumPass_4E76C0()
	}
	if coopSaveRequested_4DB1B0() {
		s.runCoopSaveOnTick_4D2580()
	}
	updateTimedCoopPause_4139C0()
	if isShutdownRequested() {
		startShutdown_446190()
	}
	if quitWaitActive_446030() && s.Frame() > s.SecToFrames(5)+quitStartFrame_446040() {
		finishShutdown_446380()
	}
	if !noxflags.HasGame(noxflags.GamePause) {
		s.IncFrame()
	}
	legacy.Nox_xxx_protectData_56F5C0()
	s.mapTransitionPlayerInit4FC6D0()
	s.maybeRegisterGameOnline() // TODO: not exactly the right place
	s.maybeCallMapInit()
	s.maybeCallMapEntry()
	s.abilities.executeQueuedCoopAbility_4FC680()
	if playerInd := s.Players.ByInd(server.HostPlayerIndex); playerInd != nil {
		if unit := playerInd.PlayerUnit; unit != nil {
			s.spells.walls.associateSavedWalls_5003B0(unit)
		}
	}
	if legacy.PauseFXActive_57AF20() != 0 && legacy.PauseFXExpired_57B140() {
		legacy.FinishPauseFX_57B0A0()
	}
	if s.questModeSelected_4D6F50() {
		s.switchQuestIfRequested4D6FD0()
		applyPendingQuestHostSave_4DCF20()
	}
}

func (s *Server) maybeCallMapInit() {
	s.MapInitialize4FC590(server.MapInitializeRuntime4FC590{
		BeforeLegacy: func() {
			ScriptLog.Printf("event: %q", script.EventMapInitialize)
		},
		AfterLegacy: func() {
			s.scriptOnEventAfterLegacy(script.EventMapInitialize)
		},
	})
}

func (s *Server) maybeCallMapEntry() {
	s.MapEntry4FC600(server.MapEntryRuntime4FC600{
		BeforeLegacy: func() {
			ScriptLog.Printf("event: %q", script.EventMapEntry)
		},
		AfterLegacy: func() {
			s.scriptOnEventAfterLegacy(script.EventMapEntry)
		},
	})
}

func getServerSettings() *server.Settings { // sub_416640
	return memmap.PtrT[server.Settings](0x5D4594, 371516)
}

func gameIsClosed() bool { // sub_416A00
	return getServerSettings().AccessFlags.Has(server.ServerClosed)
}

func serverSetClosed() { // sub_4169E0
	getServerSettings().AccessFlags |= server.ServerClosed
}

func serverSetOpen() { // sub_4169F0
	getServerSettings().AccessFlags &^= server.ServerClosed
}

func (s *Server) updateRemotePlayers() error {
	for _, pl := range s.Players.List() {
		if pl.PlayerUnit == nil {
			continue
		}
		sec := 30
		if pl.StatusFlags&server.PlayerStatusMapReady != 0 {
			sec = 90
		}
		if s.Frame()-uint32(pl.LastPacketFrame) > s.SecToFrames(sec) {
			m := uint32(pl.NetCodeVal)
			// TODO: passing Go pointer
			legacy.BroadcastInformPayload_4DA180(server.InformPlayerTimeout, unsafe.Pointer(&m))
			var buf [1]byte
			buf[0] = byte(netmsg.MSG_TIMEOUT_NOTIFICATION)
			s.NetStr.ByPlayer(pl).SendReliable(buf[:])
			s.PlayerDisconnect(pl, 3)
		}
		if pl.StatusFlags&0x80 != 0 {
			s.PlayerDisconnect(pl, 4)
		}
		if (pl.JoinPhase != server.PlayerJoinReady) || (pl.StatusFlags&server.PlayerStatusMapReady == 0) {
			buf, err := netmsg.Append(nil, &noxnet.MsgTimestamp{
				T: uint16(s.Frame()),
			})
			if err != nil {
				panic(err)
			}
			s.NetList.AddToMsgListCli(pl.PlayerIndex(), netlist.Kind1, buf)
		} else {
			if uint32(pl.PlayerUnit.Ind()) == legacy.DeadWord { // see #401
				pl.PlayerUnit = nil
				mainloopStop()
				return fmt.Errorf("player unit deleted (%s)", pl.Name())
			}
			s.queuePlayerWorldUpdates_518EE0(pl.PlayerUnit)
		}
		if pl.PlayerUnit == s.Players.HostUnit() {
			legacy.FlushImportantPackets_4E5770(byte(pl.Index()), int(netlist.Kind1))
		} else if legacy.InternetGameFlag_85B7B0() == 0 || (s.Frame()%uint32(serverUpdateRate_40A6C0()) == 0) || noxflags.HasGame(noxflags.GameRoundEnded) {
			s.NetStr.ByPlayer(pl).FlushAndPoll()
		}
	}
	return nil
}

func (s *Server) eachSecretWallInWorldBounds_517F00(bounds types.Rectf, visit func(secretWall *server.SecretWall)) {
	for secretWall := nox_xxx_wallSecretGetFirstWall_410780(); secretWall != nil; secretWall = nox_xxx_wallSecretNext_410790(secretWall) {
		worldX := float64(secretWall.GridX * common.GridStep)
		worldY := float64(secretWall.GridY * common.GridStep)
		if worldX > float64(bounds.Min.X) && worldX < float64(bounds.Max.X) &&
			worldY > float64(bounds.Min.Y) && worldY < float64(bounds.Max.Y) {
			visit(secretWall)
		}
	}
}

func (s *Server) queuePlayerWorldUpdates_518EE0(recipientUnit *server.Object) {
	updateData := recipientUnit.UpdateDataPlayer()
	player := updateData.Player
	recipient := player.PlayerIndex()
	s.NetList.InitByInd(recipient)
	if recipient != server.HostPlayerIndex && ((s.Frame()+uint32(recipient))%s.SecToFrames(15)) == 0 {
		s.netReportUnitHeightNative4D9020(recipient, recipientUnit)
	}
	if legacy.InternetGameFlag_85B7B0() == 0 || (s.Frame()%uint32(serverUpdateRate_40A6C0())) == 0 || noxflags.HasGame(noxflags.GameRoundEnded) {
		if player.StatusFlags&0x40 != 0 {
			timestampPacket, err := netmsg.Append(nil, &noxnet.MsgFullTimestamp{
				T: noxnet.Timestamp(s.Frame()),
			})
			if err != nil {
				panic(err)
			}
			nox_netlist_addToMsgListSrv(recipient, timestampPacket)
			legacy.Nox_xxx_playerUnsetStatus_417530(player, 64)
		} else {
			timestampPacket, err := netmsg.Append(nil, &noxnet.MsgTimestamp{
				T: uint16(s.Frame()),
			})
			if err != nil {
				panic(err)
			}
			nox_netlist_addToMsgListSrv(recipient, timestampPacket)
		}
	}
	if legacy.InternetGameFlag_85B7B0() == 0 || recipientUnit == s.Players.HostUnit() || noxflags.HasGame(noxflags.GameRoundEnded) || (s.Frame()%uint32(serverUpdateRate_40A6C0())) == 0 {
		if player.StatusFlags&3 != 0 || noxflags.HasEngine(noxflags.EngineReplayRead) {
			if !s.queueObserverCamera_519330(recipientUnit) {
				return
			}
			if noxflags.HasEngine(noxflags.EngineReplayRead) {
				s.netPlayerObjectSendNative518C30(recipientUnit, recipientUnit, true)
			}
		} else {
			if !s.netPlayerObjectSendNative518C30(recipientUnit, recipientUnit, true) {
				return
			}
		}
		viewExtents := types.Ptf(float32(player.ViewportHalfWidth), float32(player.ViewportHalfHeight)).Add(types.Ptf(100, 100))
		viewMin := player.ViewCenter().Sub(viewExtents)
		viewMax := player.ViewCenter().Add(viewExtents)
		viewBounds := types.RectFromPointsf(viewMin, viewMax)
		s.Map.EachObjAndMissileInRect(viewBounds, func(candidate *server.Object) bool {
			s.updateObjectForNearbyPlayer_5193B0(candidate, recipientUnit)
			return true
		})

		viewExtents = types.Ptf(float32(player.ViewportHalfWidth), float32(player.ViewportHalfHeight)).Add(types.Ptf(128, 128))
		viewMin = player.ViewCenter().Sub(viewExtents)
		viewMax = player.ViewCenter().Add(viewExtents)
		viewBounds = types.RectFromPointsf(viewMin, viewMax)
		s.eachSecretWallInWorldBounds_517F00(viewBounds, func(candidate *server.SecretWall) {
			s.replicateSecretWallState_519660(candidate, recipientUnit)
		})
		if s.netTrackedObjectRefreshDueNative519710(updateData) {
			s.refreshOffscreenTrackedObject_519760(recipientUnit, viewBounds)
		}
		if s.Frame()&8 != 0 {
			recipientBit := uint32(1 << player.Index())
			for candidate := s.Objs.First(); candidate != nil; candidate = candidate.Next() {
				if !candidate.Class().HasAny(object.ClassClientPersist|object.ClassImmobile) && !playerMapTracksObjectNative519410(player, candidate) && (float64(candidate.CollisionBoundsMin.X) > float64(viewBounds.Max.X) || float64(candidate.CollisionBoundsMax.X) < float64(viewBounds.Min.X) || float64(candidate.CollisionBoundsMin.Y) > float64(viewBounds.Max.Y) || float64(candidate.CollisionBoundsMax.Y) < float64(viewBounds.Min.Y)) {
					if candidate.KnownPlayerMask&recipientBit != 0 {
						s.Nox_xxx_netObjectOutOfSight_528A60(player.Index(), candidate)
						candidate.PendingSyncMask |= recipientBit
						candidate.KnownPlayerMask &^= recipientBit
					}
				}
			}
			for candidate := s.Objs.MissileList; candidate != nil; candidate = candidate.Next() {
				if !candidate.Class().HasAny(object.ClassClientPersist|object.ClassImmobile) && !playerMapTracksObjectNative519410(player, candidate) && (float64(candidate.CollisionBoundsMin.X) > float64(viewBounds.Max.X) || float64(candidate.CollisionBoundsMax.X) < float64(viewBounds.Min.X) || float64(candidate.CollisionBoundsMin.Y) > float64(viewBounds.Max.Y) || float64(candidate.CollisionBoundsMax.Y) < float64(viewBounds.Min.Y)) {
					if candidate.KnownPlayerMask&recipientBit != 0 {
						s.Nox_xxx_netObjectOutOfSight_528A60(player.Index(), candidate)
						candidate.PendingSyncMask |= recipientBit
						candidate.KnownPlayerMask &^= recipientBit
					}
				}
			}
		}
	}
	if legacy.InternetGameFlag_85B7B0() == 0 || (s.Frame()%uint32(serverUpdateRate_40A6C0())) == 0 || noxflags.HasGame(noxflags.GameRoundEnded) {
		s.spells.walls.replicateMagicWallsToPlayer_4FF7B0(player)
		legacy.SendSentryGlobesToPlayer_511100(player.Index())
	}
	s.netUpdateRemotePlayerNative501CA0(recipientUnit)
}

func (s *Server) refreshOffscreenTrackedObject_519760(recipientUnit *server.Object, viewBounds types.Rectf) {
	updateData := recipientUnit.UpdateDataPlayer()
	player := updateData.Player
	recipient := player.PlayerIndex()
	trackedObject := s.Players.NextMinimapObject_4172C0(recipient)
	if trackedObject == nil {
		return
	}
	if trackedObject.Flags().Has(object.FlagDestroyed) {
		s.Players.UnmarkMinimapObjectForAll_417430(trackedObject)
	} else if float64(trackedObject.WorldPosition.X) < float64(viewBounds.Min.X) || float64(trackedObject.WorldPosition.X) > float64(viewBounds.Max.X) || float64(trackedObject.WorldPosition.Y) < float64(viewBounds.Min.Y) || float64(trackedObject.WorldPosition.Y) > float64(viewBounds.Max.Y) {
		trackedObject.PendingSyncMask |= uint32(1 << recipient)
		s.netSendObjects2PlayerNative519410(recipientUnit, trackedObject)
		s.netReportUnitHeightNative4D9020(recipient, trackedObject)
		updateData.LastTrackedObjectRefreshFrame = s.Frame()
	}
}

func (s *Server) replicateSecretWallState_519660(secretWall *server.SecretWall, recipientUnit *server.Object) {
	player := recipientUnit.ControllingPlayer()
	recipientBit := uint32(1 << player.Index())
	previouslyOpen := (recipientBit & secretWall.OpenStateRecipientMask) != 0
	var open bool
	switch secretWall.State {
	case server.SecretWallClosed, server.SecretWallOpening:
		open = false
	case server.SecretWallClosing, server.SecretWallOpen:
		open = true
	default:
		open = recipientUnit != nil
	}
	if previouslyOpen != open {
		wall := s.Walls.GetWallAtGrid(image.Pt(int(secretWall.GridX), int(secretWall.GridY)))
		if !broadcastSecretWallOpenState_519660(s.Players.List(), wall, open, func(recipient int, packet []byte) {
			s.QueueUnsequencedImportantPacket_4E5420(recipient, packet, nil, 1)
		}) {
			return
		}
		if open {
			secretWall.OpenStateRecipientMask |= recipientBit
		} else {
			secretWall.OpenStateRecipientMask &^= recipientBit
		}
	}
}

// sendSecretWallState519660 is the native replacement for sub_4DF120 and
// sub_4DF180. The legacy functions walk Object.UpdateData and Player through
// fixed PE32 offsets, which truncates native pointers on 64-bit builds.
func broadcastSecretWallOpenState_519660(players []*server.Player, wall *server.Wall, open bool, send func(recipient int, packet []byte)) bool {
	if wall == nil {
		return false
	}
	opcode := netmsg.MSG_CLOSE_WALL
	if open {
		opcode = netmsg.MSG_OPEN_WALL
	}
	var packet [3]byte
	packet[0] = byte(opcode)
	binary.LittleEndian.PutUint16(packet[1:], wall.ReplicationID)
	for _, player := range players {
		if player == nil || !player.IsActive() || player.PlayerUnit == nil {
			continue
		}
		send(player.Index(), packet[:])
	}
	return true
}

func (s *Server) updateObjectForNearbyPlayer_5193B0(object, recipientUnit *server.Object) {
	updateData := recipientUnit.UpdateDataPlayer()
	player := updateData.Player
	if recipientUnit == object {
		s.netUpdateObjectSpecialNative527E50(recipientUnit, object)
		if player.StatusFlags&0x1 == 0 {
			return
		}
	}
	if !noxflags.HasGame(noxflags.GameOnline) || updateData.DrawableResetFrame != s.Frame() {
		s.netSendObjects2PlayerNative519410(recipientUnit, object)
	}
}

func (s *Server) newSession() error {
	gameLog.Println("new server session")
	legacy.ResetServerSessionLatch_4D15C0()
	legacy.SetImportantRecipientMask_85B404(0x80000000)
	s.Players.SetHost(nil, nil)
	legacy.ClearQuestPlayerState_4D7B40()
	legacy.SetWOLReconnectExpired_41E4B0(0)
	s.Objs.ResetObjectScriptIDs()
	legacy.InitPlayerProtection_56F1C0()
	s.Players.ResetAll()
	s.NetList.ResetAll()
	legacy.ResetImportantRateControls_4E4EF0()
	legacy.ResetImportantSendCounters_4E4ED0()
	s.Audio.Init(s.Server)
	s.Audio.OnSound(func(id sound.ID, kind int, obj *server.Object, pos types.Pointf) {
		if kind != 2 {
			s.ai.enqueueMonsterSound_50CD40(id, obj, pos)
		}
	})
	if err := s.nox_read_things_alternative_4E2B60(); err != nil {
		return err
	}
	legacy.LoadMOTD_4463E0(serverMOTDSlot)
	s.TeamsReset()
	legacy.InitPrivatePlayerRecords_4259C0()
	s.Players.Camper.Reset()
	if legacy.LoadMapHazardTypes_518770() == 0 {
		return errors.New("sub_518770 failed")
	}
	noxflags.HasGame(noxflags.GameMapEditor)
	initObjects := s.Objs.Init
	if e2e.highObjectAddresses {
		initObjects = s.Objs.InitHigh
	}
	if !initObjects(5000) {
		return errors.New("nox_xxx_allocClassArrayObjects_4E3360 failed")
	}
	s.Map.Init()
	s.AI.Paths.Init(s.Server)
	s.spells.Init(s)
	if nox_xxx_allocSpellRelatedArrays_4FC9B0() == 0 {
		return errors.New("nox_xxx_allocSpellRelatedArrays_4FC9B0 failed")
	}
	s.MapGroups.Init()
	if legacy.Nox_xxx_allocItemRespawnArray_4ECA60() == 0 {
		return errors.New("nox_xxx_allocItemRespawnArray_4ECA60 failed")
	}
	if !s.S().TradeInit50E2A0() {
		return errors.New("nox_xxx_registerShopClasses_50E2A0 failed")
	}
	if !s.S().MonsterSpawnInit50D780() {
		return errors.New("nox_xxx_allocMonsterRelatedArrays_50D780 failed")
	}
	if legacy.InitVotePool_5066D0() == 0 {
		return errors.New("nox_xxx_allocVoteArray_5066D0 failed")
	}
	if legacy.ResolveMonsterDefinitionTypes_517520() == 0 {
		return errors.New("nox_xxx_monsterList_517520 failed")
	}
	legacy.LoadServerAccessLists_416920()
	if !noxflags.HasGame(noxflags.GameModeCoop) {
		if err := s.listen(context.Background(), s.ServerPort()); err != nil {
			return err
		}
	}
	s.Abils.Init4FB990()
	if legacy.AllocPendingOwnership_516EE0() == 0 {
		return errors.New("nox_xxx_allocPendingOwnsArray_516EE0 failed")
	}
	legacy.ResetMapPolygons_421B10()
	resetQuestAndCoopSaveState_4DB0A0()
	legacy.ResetQuestMapHistory_4D0F30()
	startupFlags := noxflags.GetGame()
	startupMap := legacy.CurrentMapFilename_409B30()
	return completeServerSessionStartup(func() error {
		return s.StartServices(isDedicatedServer)
	}, s.nox_xxx_servEndSession_4D3200, func() {
		// Normal session teardown selects the menu/default map and mode. A
		// startup retry must retain the caller's original selection instead.
		s.setCurrentMapFilename_409D70(startupMap)
		noxflags.UnsetGame(noxflags.GetGame() &^ startupFlags)
		noxflags.SetGame(startupFlags)
	})
}

func (s *Server) nox_xxx_servEndSession_4D3200() {
	s.maybeStopRegister()
	s.ai.freeMonsterSoundEvents_50D1E0()
	resetCoopSaveState_4DB100()
	legacy.ResetMapPolygons_421B10()
	legacy.FreePendingOwnership_516F10()
	s.nox_xxx_replayStopSave_4D33B0()
	s.nox_xxx_replayStopReadMB_4D3530()
	s.Players.ResetAll()
	legacy.FreeMOTD_446490(serverMOTDSlot)
	legacy.FreePrivatePlayerRecords_4259F0()
	s.nox_xxx_mapSwitchLevel_4D12E0(false)
	s.resetLocalGameSettings_40A380()
	legacy.ResetImportantPacketQueue_4E4DE0()
	s.Map.Debug.Reset()
	s.MapGroups.Free()
	s.springs.Reset()
	s.abilities.Free()
	s.spells.Free()
	nox_xxx_freeSpellRelated_4FCA80()
	s.AI.Paths.Free()
	s.Map.Free()
	s.Audio.Free()
	legacy.FreeItemRespawnAllocator_4ECA90()
	legacy.FreeVotePool_506720()
	s.S().MonsterSpawnFree50D820()
	s.S().TradeFree50E300()
	legacy.SaveAndReleaseServerAccessLists_416950()
	s.Objs.FreeObjects()
	s.FreeObjectTypes()
	freeMapObjectTypeTOC_42BF80()
	if !noxflags.HasGame(noxflags.GameModeCoop) {
		s.Nox_server_netCloseHandler_4DEC60()
	}
	legacy.ClearPlayerProtectionRecords_56F3B0()
	s.NetList.ResetAll()
	_ = ifs.Remove(datapath.Save("_temp_.dat"))
}

func releaseMapgenStaging_4D3C30() {
	noxServer.FreeMapStaging_503F40()
	legacy.ClearLastGeneratedWaypoint_51D0E0()
	legacy.CloseMapgenArchive_502DF0()
}

func (s *Server) loadMapFile_4CF5F0(mapName string, noCrypt bool) error {
	gameLog.Printf("loading map %q", mapName)
	cntGameMap.WithLabelValues(filepath.Base(mapName)).Inc()
	legacy.ResetFloorStampPass_481410()
	s.ObjectsAddPending()
	s.PublishPendingWaypoints_5799C0()
	if mapName == "" {
		return errors.New("empty map name")
	}
	if strings.ToLower(mapName) == "#return" {
		mapName = alloc.GoString((*byte)(memmap.PtrOff(0x5D4594, 1523080)))
	} else if strings.HasPrefix(mapName, "#") {
		dataDir := datapath.Data()
		legacy.InitializeMapgenAreaArchive_4D39F0(dataDir)
		areaName := mapName[1:]
		if i := strings.IndexByte(mapName, '.'); i > 0 {
			areaName = mapName[1:i]
		}
		legacy.SetMapgenAreaName_4D42E0(areaName)
		generatedMapName := fmt.Sprintf("$%s.map", areaName)
		s.setCurrentMapFilename_409D70(generatedMapName)
		if legacy.Nox_xxx_mapGenStart_4D4320() == 0 {
			s.nox_xxx_mapSwitchLevel_4D12E0(true)
			return errors.New("nox_xxx_mapGenStart_4D4320 failed")
		}
		releaseMapgenStaging_4D3C30()
		mapName = generatedMapName
	}
	var mapPath string
	if strings.ContainsAny(mapName, "\\/") {
		mapPath = mapName
	} else {
		dir := strings.TrimSuffix(mapName, filepath.Ext(mapName))
		mapPath = filepath.Join("maps", dir, mapName)
	}
	if _, err := ifs.Stat(mapPath); err != nil {
		zname := strings.TrimSuffix(mapPath, filepath.Ext(mapName)) + ".nxz"
		if _, err := ifs.Stat(zname); err != nil {
			return err
		}
		if err := cnxz.DecompressFile(zname, mapPath); err != nil {
			return fmt.Errorf("cannot decompress map %q: %w", zname, err)
		}
	}
	activeMapName := s.getServerMap()
	nox_common_checkMapFile(activeMapName)
	cryptKey := crypt.MapKey
	if noCrypt {
		cryptKey = -1
	}
	err := cryptfile.OpenGlobal(mapPath, cryptfile.ReadOnly, cryptKey)
	if err != nil {
		return err
	}
	cf := cryptfile.Global()
	crc, err := mapReadCryptHeader(cf)
	if err != nil {
		cryptfile.Close()
		return err
	}
	setCurrentMapCRC_409B10(crc)
	// Script VM init must be done before map sections are read.
	// This is done because object section will need to bind to script function names.
	// Doing VMs init after map load is too late in this case.
	s.vmsInitMap()
	if err := s.readServerMap_4CFCE0(cf); err != nil {
		cryptfile.Close()
		gameLog.Println("server read map:", err)
		return err
	}
	s.noxScript.runInitialMapScript_507290()
	cryptfile.Close()
	if !noxflags.HasGame(noxflags.GameMapEditor) {
		s.nox_xxx_mapReadSetFlags_4CF990()
		if false {
			legacy.PublishUpdatedWOLRules_416690()
		}
		noxflags.UnsetGame(noxflags.GameSuddenDeath)
		legacy.ClearRankObjectiveCarriers_470680()
		legacy.LoadMapRules_4D0550(mapPath)
		legacy.RefreshGameSettings_4161E0()
		if !noxflags.HasGame(noxflags.GameModeChat) {
			legacy.CopyGameSettingsRecord_4165F0(0, 1)
		}
	}
	alloc.StrCopy(unsafe.Slice((*byte)(memmap.PtrOff(0x5D4594, 1523080)), 1024), mapName)
	s.MapSend.SetMapFile(mapPath)
	return nil
}

func (s *Server) SwitchMap(mapPath string) {
	gameLog.Printf("switch map: %q", mapPath)
	currentMetadata := unsafe.Slice((*byte)(memmap.PtrOff(0x973F18, legacy.MapMetadataOffset_974880)), 1464)

	var previousMetadata [1464]byte
	copy(previousMetadata[:], currentMetadata)

	mapLookupName := mapPath
	if ext := filepath.Ext(mapPath); ext != "" {
		mapLookupName = strings.TrimSuffix(mapLookupName, ext)
	}
	mapLookupName = strings.ToLower(mapLookupName)
	nox_common_checkMapFile(mapLookupName)
	legacy.SetQuestDefaultItemFlags_4CFDF0(int(memmap.Uint32(0x973F18, legacy.MapMetadataModeFlagsOffset_974DF0)))
	copy(currentMetadata, previousMetadata[:])
	legacy.SetMapTransitionPending_74E680(1)
	nextMapPath := mapPath
	if i := strings.IndexByte(mapPath, ':'); i >= 0 {
		s.mapSwitchWPName = nextMapPath[i+1:]
		nextMapPath = nextMapPath[:i]
	} else {
		s.mapSwitchWPName = ""
	}
	if s.MapSend.Active() != 0 {
		s.MapSend.AbortAll(0)
	}
	nextMapPath = strings.ToLower(nextMapPath)
	s.setCurrentMapFilename_409D70(nextMapPath)
}

func preferredModeFromMapMetadata(metadata unsafe.Pointer) noxflags.GameFlag {
	mapTypeFlags := *(*uint32)(unsafe.Pointer(uintptr(metadata) + legacy.MapMetadataModeFlagsFieldOffset_4CFFA4))
	if mapTypeFlags&0x4 != 0 {
		return noxflags.GameModeArena
	}
	if mapTypeFlags&0x20 != 0 {
		return noxflags.GameModeElimination
	}
	if mapTypeFlags&0x8 != 0 {
		return noxflags.GameModeCTF
	}
	if mapTypeFlags&0x10 != 0 {
		return noxflags.GameModeKOTR
	}
	if mapTypeFlags&0x40 != 0 {
		return noxflags.GameModeFlagBall
	}
	if mapTypeFlags&0x2 != 0 {
		return noxflags.GameModeQuest
	}
	if mapTypeFlags&0x1 != 0 {
		return noxflags.GameModeCoopTeam
	}
	return noxflags.GameModeChat
}

func mapTypeFlagsToGameFlags_4CFF50(mapTypeFlags int) noxflags.GameFlag {
	var gameFlags noxflags.GameFlag
	if mapTypeFlags&1 != 0 {
		gameFlags |= noxflags.GameModeCoopTeam
	}
	if mapTypeFlags&2 != 0 {
		gameFlags |= noxflags.GameModeQuest
	}
	if mapTypeFlags&4 != 0 {
		gameFlags |= noxflags.GameModeArena
	}
	if mapTypeFlags&0x20 != 0 {
		gameFlags |= noxflags.GameModeElimination
	}
	if mapTypeFlags&8 != 0 {
		gameFlags |= noxflags.GameModeCTF
	}
	if mapTypeFlags&0x10 != 0 {
		gameFlags |= noxflags.GameModeKOTR
	}
	if mapTypeFlags&0x40 != 0 {
		gameFlags |= noxflags.GameModeFlagBall
	}
	if mapTypeFlags < 0 {
		gameFlags |= noxflags.GameModeChat
	}
	return gameFlags
}

func mapMetadataGameFlags_4CFFA0(metadata unsafe.Pointer) noxflags.GameFlag {
	mapTypeFlags := *(*int32)(unsafe.Pointer(uintptr(metadata) + legacy.MapMetadataModeFlagsFieldOffset_4CFFA4))
	return mapTypeFlagsToGameFlags_4CFF50(int(mapTypeFlags))
}

func (s *Server) nox_xxx_mapReadSetFlags_4CF990() {
	settings := activeGameSettingsRecord_4165B0()
	if noxflags.HasGame(noxflags.GameModeElimination) && (memmap.Int32(0x973F18, legacy.MapMetadataModeFlagsOffset_974DF0) < 0 || (settings.GameFlags&0x400 == 0)) {
		legacy.SetServerNoRespawnRule_40A5E0(0)
	}
	legacy.HideCTFHUD_455C10()
	legacy.HideFlagBallHUD_456050()
	if noxflags.HasGame(noxflags.GameModeQuest) && memmap.Int32(0x973F18, legacy.MapMetadataModeFlagsOffset_974DF0) < 0 {
		s.restoreSavedPlayerStats_4D6B10(true)
		s.TeamsRemoveActive(true)
	}
	mapName := s.getServerMap()
	gameLog.Printf("checking map flags for %q", filepath.Base(mapName))
	if err := nox_common_checkMapFile(mapName); err != nil {
		gameLog.Println("check map file:", err)
		if !noxflags.HasGame(noxflags.GameModeCoopTeam) {
			noxflags.UnsetGame(noxflags.GameModeMask)
			noxflags.SetGame(noxflags.GameModeArena)
			legacy.SetMapCycleEnabled_4D0D90(1)
		}
		return
	}
	allowedGameModes := mapMetadataGameFlags_4CFFA0(memmap.PtrOff(0x973F18, legacy.MapMetadataOffset_974880))
	mapModeFlags := memmap.Int32(0x973F18, legacy.MapMetadataModeFlagsOffset_974DF0)
	if mapModeFlags&1 != 0 {
		gameLog.Println("setting coop mode")
		noxflags.UnsetGame(noxflags.GameModeMask)
		s.createCoopTeam()
		noxflags.SetGame(noxflags.GameModeCoop)
	} else if mapModeFlags&2 != 0 {
		gameLog.Println("setting quest mode")
		isChat := noxflags.HasGame(noxflags.GameModeChat)
		noxflags.UnsetGame(noxflags.GameModeMask)
		noxflags.SetGame(noxflags.GameModeQuest)
		if isChat {
			s.setupQuestGame()
		}
	} else if mapModeFlags >= 0 {
		if noxflags.GameFlag(settings.GameFlags)&allowedGameModes == 0 {
			settings.GameFlags = uint16(preferredModeFromMapMetadata(memmap.PtrOff(0x973F18, legacy.MapMetadataOffset_974880)) | noxflags.GameFlag(settings.GameFlags)&0xE80F)
		}
		if settings.GameFlags&0x10 == 0 {
			legacy.Nox_xxx_mapFindCrown_4CFC30()
		}
		mode := noxflags.GameFlag(settings.GameFlags)
		if mode.Has(noxflags.GameModeCTF) {
			gameLog.Println("setting CTF mode")
			if s.MapInfoSetCapflag417EA0() != 0 {
				noxflags.UnsetGame(noxflags.GameModeMask)
				noxflags.SetGame(noxflags.GameModeCTF)
			}
		} else if mode.Has(noxflags.GameModeFlagBall) {
			gameLog.Println("setting flagball mode")
			if s.MapInfoSetFlagball417F30() != 0 {
				noxflags.UnsetGame(noxflags.GameModeMask)
				noxflags.SetGame(noxflags.GameModeFlagBall)
				s.Spells.Enable(spell.SPELL_WALL, false)
			}
		} else if mode.Has(noxflags.GameModeKOTR) {
			gameLog.Println("setting KOTR mode")
			if s.MapInfoSetKotr4180D0() != 0 {
				noxflags.UnsetGame(noxflags.GameModeMask)
				noxflags.SetGame(noxflags.GameModeKOTR)
			}
		} else if mode.Has(noxflags.GameModeElimination) {
			gameLog.Println("setting elimination mode")
			if !noxflags.HasGame(noxflags.GameModeElimination) {
				legacy.SetServerNoRespawnRule_40A5E0(1)
			}
			noxflags.UnsetGame(noxflags.GameModeMask)
			noxflags.SetGame(noxflags.GameModeElimination)
		} else {
			gameLog.Println("setting arena mode")
			noxflags.UnsetGame(noxflags.GameModeMask)
			noxflags.SetGame(noxflags.GameModeArena)
		}
	} else {
		gameLog.Println("setting chat mode")
		legacy.SetMatchTimerEnabled_40A1F0(0)
		noxflags.UnsetGame(noxflags.GameModeMask)
		noxflags.SetGame(noxflags.GameModeChat)
		if s.Teams.Count() != 0 {
			legacy.Nox_xxx_teamAssignFlags_418640()
			if !noxflags.HasGamePlay(noxflags.GameplayAutoAssignTeams) && !noxflags.HasGame(noxflags.GameClanLadder) {
				legacy.Nox_xxx_toggleAllTeamFlags_418690(1)
			}
		}
	}
}

func (s *Server) nox_xxx_moveUpdateSpecial_517970(u *server.Object) {
	s.removeObjectFromIndex_517870(u)
	if s.Map.ValidIndexPos(u.NextPosition) {
		s.Map.AddObjectToIndex(u)
	} else {
		if u.Class().Has(object.ClassPlayer) {
			gameLog.Printf("attempting to delete player unit; stopping the map")
			mainloopStop()
			return
		}
		asObjectS(u).Delete()
	}
}

func (s *Server) removeObjectFromIndex_517870(obj *server.Object) {
	s.Map.RemoveObjectFromIndex(obj)
}

func resetQuestAndCoopSaveState_4DB0A0() {
	pendingQuestHostSavePath_75172C = ""
	questShutdownAfterSaveTransfers_751F38 = false
	questHostWasClosedBeforeSaving_751F3C = false
	coopSaveRequested_751F5C = false
	coopSaveExit_751F60 = nil
	coopSaveRequestFrame_751F64 = 0
	coopSaveDelayFrames_751F68 = 0
	legacy.SetMapRestoreMigrationCleanup_751F6C(0)
	setSoloQuestSavedStage_4DCE60(0)
	noxServer.quest.mapName = ""
	coopExitMigrationPending_751F4C = false
	questHostSavePending_751F40 = false
}

func (s *Server) nox_xxx_mapSwitchLevel_4D12E0(preservePlayerState bool) {
	noxflags.SetGame(noxflags.GameMapCleanup)
	defer noxflags.UnsetGame(noxflags.GameMapCleanup)

	// Teams can persist across maps, but their spawn flags belong to the old map.
	for team := s.Teams.First(); team != nil; team = s.Teams.Next(team) {
		team.ChatSpawnFlag = nil
	}

	legacy.ClearPendingOwnership_516F30()
	legacy.ResetMapPolygons_421B10()
	ambientColor := [3]uint32{
		25, 25, 25,
	}
	legacy.SetMapAmbientColor_469B90(ambientColor)
	if noxflags.HasGame(noxflags.GameClient) {
		setRenderAmbientColor_4349C0(ambientColor)
	}
	s.scriptsReset()
	if noxflags.HasGame(noxflags.GameModeCoop) {
		s.SpellCancellationTraversal4FCEB0(int32(bool2int(preservePlayerState)))
	} else {
		s.SpellCancellationTraversal4FCEB0(0)
	}
	s.spells.walls.Reset()
	for _, pu := range s.Players.ListUnits() {
		ud := pu.UpdateDataPlayer()
		legacy.ClearPlayerWaypoints_4F7950(pu)
		ud.CollisionWall = nil
		asObjectS(pu).Freeze(false)
		ud.ElectricZapFrames = 0
		if ud.TradeSession != nil {
			if s.Server.IsTradeSessionNative(ud.TradeSession) {
				s.tradeExitNative50F4C0(ud.TradeSession)
			} else {
				legacy.Nox_xxx_shopCancelSession_510DC0(ud.TradeSession)
			}
		}
		ud.TradeSession = nil
		if pu.Update == legacy.Get_nox_xxx_updatePlayerMonsterBot_4FAB20() {
			legacy.Nox_xxx_playerBotCreate_4FA700(pu)
		}
	}
	for {
		s.ObjectsAddPending()
		legacy.CleanupObjectsForMapLoad_4E5BF0(preservePlayerState)
		s.spells.duration.process4FEEF0()
		s.FinalizeDeletingObjects()
		if s.Objs.Pending == nil {
			break
		}
	}
	for obj := s.Objs.First(); obj != nil; obj = obj.Next() {
		obj.DamageSource = nil
		if legacy.IsUnit_4E5B50(obj) != 0 && obj.Class().Has(object.ClassMonster) {
			ud := obj.UpdateDataMonster()
			ud.ScriptEnemySighted.Func = -1
			ud.ScriptLookingForEnemy.Func = -1
			ud.ScriptDeath.Func = -1
			ud.ScriptChangeFocus.Func = -1
			ud.ScriptIsHit.Func = -1
			ud.ScriptRetreat.Func = -1
			ud.ScriptCollision.Func = -1
			ud.ScriptHearEnemy.Func = -1
			ud.ScriptEndOfWaypoint.Func = -1
			ud.ScriptLostEnemy.Func = -1
			ud.HeardSourceNetCode = 0
			ud.HeardSoundFrame = 0
		}
	}
	s.ai.clearMonsterSoundEvents_50D1C0()
	for obj := s.Objs.MissileList; obj != nil; obj = obj.Next() {
		if legacy.IsCoopPlayerPixie_4E5B80(obj) != 0 {
			legacy.ClearPixieTarget_4E81D0(obj)
		}
	}
	legacy.ClearObjectNetCodeCache_4ECFE0()
	legacy.ClearScriptObjectCache_511E20()
	s.Walls.Reset()
	if preservePlayerState {
		resetSpellGestures_4FCAC0(int32(bool2int(preservePlayerState)), 1)
	} else {
		resetSpellGestures_4FCAC0(0, 0)
	}
	legacy.Nox_xxx_mapSwitchLevel_4D12E0_tileFree()
	legacy.ClearSecretWalls_410730()
	s.Walls.ClearBreakable()
	s.Nox_xxx_waypointDeleteAll_579DD0()
	legacy.Nox_xxx_j_allocHitArray_511840()
	legacy.ClearObjectDecayQueue_5117B0()
	s.springs.Reset()
	s.Map.Debug.Reset()
	s.MapGroups.Reset()
	legacy.ResetSentryGlobeList_510E50()
	legacy.ResetScavengerTreasureGoal_4D1610()
	legacy.ResetItemRespawnRegistry_4EC5B0()
	s.S().TradeReset50E360()
	s.S().MonsterSpawnReset50D7E0()
	legacy.PurgeImportantObjectPackets_4E4F80()
}
