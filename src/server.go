package opennox

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"path/filepath"
	"strings"
	"time"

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
	"github.com/opennox/opennox/v1/common/ntype"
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
		if noxServer == nil {
			return nil
		}
		return noxServer
	}
}

// GAME.EXE VA 0x413A50, PE32 file offset 0x013A50.
func isGamePaused_413A50() bool {
	return noxflags.HasGame(noxflags.GamePause)
}

// GAME.EXE 0040A1A0 (PE32 file offset 0xA1A0) expires the enabled timer after its deadline.
func matchTimerExpired_40A1A0() int {
	return legacy.MatchTimerExpiredInWorld_40A1A0(noxServer, platformTicks)
}

func init() {
	nat.Log = log.New("nat").Logger
	nat.LogUPNP = log.New("nat-upnp").Logger
}

func NewServer(log *slog.Logger, pr console.Printer, sm *strman.StringManager) *Server {
	s := &Server{
		Server: server.New(log, pr, sm),
	}
	// A new match starts with the app's connection quality and owns later changes.
	s.InternetGameFlag_85B7B0 = uint32(legacy.InternetGameFlag_85B7B0())
	s.ServerUpdateRate_588278 = legacy.ServerUpdateRate_40A6C0()
	s.ServerConnectionType_5D53A0 = uint32(legacy.ServerConnectionType_5D53A0())
	s.Server.ExtServer = s
	s.Server.CurrentMapFilename_409B30 = s.currentMapFilename_409B30
	s.NetSendPacketXxx = func(recipient int, packet []byte, related *server.Object, removeIfDisconnected, sequenceMode int) int {
		return s.ImportantPackets().Queue_4E5030(recipient, packet, related, removeIfDisconnected, sequenceMode)
	}
	s.ReplaceImportantPacket_4E5450 = func(recipient int, packet []byte, related *server.Object, removeIfDisconnected int) int {
		return s.ImportantPackets().Replace_4E5450(recipient, packet, related, removeIfDisconnected)
	}
	s.NetStr.OnDiscover = s.buildDiscoveryReply_552A80
	s.NetStr.OnExtPacket = handleGameExPacket_10002680
	s.NetStr.GetMaxPlayers = func() int {
		return s.getServerMaxPlayers()
	}
	s.NetXferLocal = deliverLocalNetXfer_40B810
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
	s.MapSend.OnEndReceive = s.Server.MarkWorldObjectsForPlayerSync_4DE410
	s.Objs.DefaultPickup = s.pickupDefault_4F31E0
	s.Objs.XFerInvLight = legacy.Get_nox_xxx_XFerInvLight_4F5AA0()
	return s
}

type Server struct {
	*server.Server
	spells    serverSpells
	abilities serverAbilities
	srvReg    srvReg
	noxScript noxScript
	ai        aiData
	quest     questServer
	springs   serverSprings

	mapEntryWaypointName_74E68C    string
	mapEntryWaypointPending_74E70C bool
	mapTransitionPending_74E680    uint32
	roundEndDeadline_74E718        uint64
	lastLatencyReportMillis_74E728 uint64
	mapFileLoadFailed_74E67C       uint32 // GAME.EXE 004D15F0 marks a failed file load.
	loadedMapCRC                   uint32
	announcedMapFrame_5D5350       uint32
	pendingClientMapFlags          noxflags.GameFlag
	lastLoadedMapName              [lastLoadedServerMapNameSize]byte
	lastMapFlagStart_74E688        *server.Object
	mapPlayerStartType_74E738      uint32
	mapGameBallStartType_74E73C    uint32
	gameBallStartType_6552BC       uint32
	characterSaveGeneration        [common.MaxPlayers]uint64
	localHostInputBuffer           *netlist.PacketBuffer
	frameClock                     gameFrameClock
	ownedImportantPackets          legacy.ImportantPacketQueue
	itemRespawnRegistry_7532AC     *legacy.ItemRespawnRegistry
	serverProfileMillis_69A934     uint32
	lastBandwidthLogAt             time.Duration
	bandwidthLogHeaderWritten      bool

	configUnbind []func()

	eliminationObserverRulesApplied_74E734 bool // GAME.EXE 0x4D2E31 checks whether the rules were applied.
}

func (s *Server) Close() {
	s.maybeStopRegister()
	for _, unbind := range s.configUnbind {
		unbind()
	}
	s.configUnbind = nil
	legacy.FreeMapStagingInWorld_503F40(s.Server)
	legacy.ReleaseMapgenScriptWorkspace_4D3C30(s.Server)
	s.ownedImportantPackets.ReleaseOwned()
	s.noxScript.objectCache_81B058.Release()
	if s.itemRespawnRegistry_7532AC != nil {
		s.itemRespawnRegistry_7532AC.Release()
	}
	s.Server.Close()
}

func (s *Server) S() *server.Server {
	return s.Server
}

func serverHostFromWorld(world *server.Server) *Server {
	if world == nil {
		return nil
	}
	host, _ := world.ExtServer.(*Server)
	return host
}

// ScriptObjectCache returns the cache shared by this VM and its legacy adapters.
func (s *Server) ScriptObjectCache() *legacy.ScriptObjectCache {
	return &s.noxScript.objectCache_81B058
}

// ItemRespawns returns the respawn registry used by this server and its legacy adapters.
func (s *Server) ItemRespawns() *legacy.ItemRespawnRegistry {
	if s.itemRespawnRegistry_7532AC == nil {
		s.itemRespawnRegistry_7532AC = legacy.NewItemRespawnRegistry()
	}
	return s.itemRespawnRegistry_7532AC
}

func (s *Server) ImportantPackets() *legacy.ImportantPacketQueue {
	if s == nil {
		return legacy.ImportantPacketsForWorld(nil, nil)
	}
	return legacy.ImportantPacketsForWorld(s.Server, &s.ownedImportantPackets)
}

func (s *Server) mapTransitionPending() bool {
	return s.mapTransitionPending_74E680 != 0
}

func (s *Server) EliminationObserverRulesApplied_74E734() bool {
	return s.eliminationObserverRulesApplied_74E734
}

// MatchCountdownOverrideActive_40A300 reads the flag used for sudden death and Quest exits.
// GAME.EXE 0040A300 is at PE32 file offset 0xA300.
func (s *Server) MatchCountdownOverrideActive_40A300() bool {
	return s.GameFlags.CountdownOverride_5D539C
}

func (s *Server) NoxScriptC() legacy.NoxScript {
	return &s.noxScript
}

func (s *Server) Update() bool {
	defer s.startProfileServer()()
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
	legacy.UpdateSecretWallMotion_51B5D8(s.Server)
	s.DecayTick511750(s.DelayedDelete)
	legacy.CheckVictoryInWorld_509A60(s.Server)
}

// resolveQueuedObjectCollisions_511850 integrates velocity and doors in five
// substeps, then drains the collision queue. GAME.EXE PE32 offset 0x111850.
func (s *Server) resolveQueuedObjectCollisions_511850() {
	s.CollisionHits.Reset_5486D0()
	for range 5 {
		legacy.UpdateWorldObjectsVelocity_5118A0(s.Server, 0.2, s.springs.updateMapSprings_5113A0, s.reindexObjectAfterMovement_517970)
		s.DoorSwings.Apply_548B60()
	}
	for !s.PendingCollisions.IsPendingCollisionQueueEmpty_537590() {
		obj := s.PendingCollisions.Pop()
		if !obj.Class().Has(object.ClassDoor) {
			s.Objs.AddToUpdatable(obj)
		}
	}
	s.CollisionHits.Resolve_548740(s.CollisionEnchant4FDF90, legacy.QueueObjectCollision_537610)
}

// commitUnitMovementAndTickStatuses_51B43F walks the updatable list after
// collisions. GAME.EXE PE32 file offset 0x11B43F starts this pass.
func (s *Server) commitUnitMovementAndTickStatuses_51B43F() {
	for obj := s.Objs.UpdatableList; obj != nil; obj = obj.UpdatableNext {
		obj.CommitMovementAndRefreshSpeed_51B453()
		tickSlowAndPoisonDecay_51B4DD(obj)
		legacy.UpdateUnitBuffs_4FF620(obj)
		s.applyPoisonTickDamage_51B546(obj)
	}
}

// GAME.EXE stores the last latency report tick at VA 0x74E728 using the
// two DWORD stores at PE32 file offsets 0x0D2F81 and 0x0D2F87.
const lastLatencyReportTickOffset_74E728 = 0x74E728 - 0x5D4594

// GAME.EXE VA 0x4D2DA0, PE32 file offset 0x0D2DA0.
func (s *Server) updateServerMatch_4D2DA0(nowMillis uint64) {
	if s == noxServer && legacy.WOLReconnectScheduled_655510() == 1 &&
		s.Frame() == uint32(legacy.WOLReconnectAttemptFrame_655518()) {
		legacy.AttemptWOLReconnect_41E390()
	}
	legacy.CheckMatchTimeLimitInWorld_5096F0(s)
	if legacy.GameFlagsInWorld_40A5B0(s.Server).Has(noxflags.GameRoundEnded) {
		return
	}
	s.updateOnlineMatchRules_4D2DD4()
	if legacy.GameFlagsInWorld_40A5B0(s.Server).Has(noxflags.GameModeElimination) {
		s.updateEliminationMatch_4D2E28()
	}
	s.updateMatchLatencyAndChat_4D2F32(nowMillis)
	if legacy.GameFlagsInWorld_40A5B0(s.Server).Has(noxflags.GameModeQuest) {
		legacy.RecoverQuestObserversInWorld_4D7150(s.Server)
		if s == noxServer {
			legacy.ProcessQuestExitTimeout_4D71F0()
			legacy.Nox_server_checkWarpGate_4D7600()
			pollQuestShutdownSaves_4DCE00()
		}
		legacy.ExpireQuestPlayerStateInWorld_4D7A80(s.Server)
	}
}

// updateOnlineMatchRules_4D2DD4 reads the ticking match's camper rules. The
// original ban list belongs to the active application.
func (s *Server) updateOnlineMatchRules_4D2DD4() {
	world := s.Server
	gameFlags := func() noxflags.GameFlag { return legacy.GameFlagsInWorld_40A5B0(world) }
	if !gameFlags().Has(noxflags.GameOnline) {
		return
	}
	if s == noxServer {
		legacy.ProcessBanExpirations_416720()
	}
	if !gameFlags().Has(noxflags.GameModeChat) &&
		legacy.ServerSettingFlagEnabledInWorld_409F40(world, legacy.ServerRuleCamperAlarm) != 0 {
		s.Players.Camper.UpdateWithGameFlags(gameFlags)
	}
}

// updateMatchLatencyAndChat_4D2F32 keeps each running match's report clock and
// samples together. The compensation notice comes from the active options UI.
func (s *Server) updateMatchLatencyAndChat_4D2F32(nowMillis uint64) {
	active := s == noxServer
	if !active && legacy.GameFlagsInWorld_40A5B0(s.Server).Has(noxflags.GameRoundEnded) {
		return
	}
	lastReport := &s.lastLatencyReportMillis_74E728
	readLatency := s.playerLatency_554240
	if active {
		if legacy.LatencyCompensationReportPending_40A6B0() != 0 {
			s.NetPrintCompToAll(int(getServerSettings().LatencyMode()))
			legacy.SetLatencyCompensationReportPending_40A6A0(0)
		}
		lastReport = memmap.PtrUint64(0x5D4594, lastLatencyReportTickOffset_74E728)
		readLatency = legacy.PlayerLatency_554240
	}
	if nowMillis-*lastReport > 500 {
		s.NetReportAllLatency4D3050(func(index ntype.PlayerInd) int32 { return int32(readLatency(index)) })
		*lastReport = nowMillis
	}
	s.updateNearestChatTeams_4D2F8D()
}

// updateNearestChatTeams_4D2F8D runs position-based team assignment for Chat.
func (s *Server) updateNearestChatTeams_4D2F8D() {
	world := s.Server
	flags := legacy.GameFlagsInWorld_40A5B0(world)
	if flags.Has(noxflags.GameModeChat) && !legacy.PrivateChatTeamsEnabledInWorld_40A740(world) &&
		byte(world.Teams.Count()) != 0 && !legacy.GameplayFlagsInWorld_417D90(world).Has(noxflags.GameplayAutoAssignTeams) {
		legacy.AssignPlayersToNearestChatTeamInWorld_4183C0(world)
	}
}

// StartMatchCountdownOverride_40A2A0 installs a countdown for sudden death or a Quest exit.
// GAME.EXE 0040A2A0 is at PE32 file offset 0xA2A0.
func (s *Server) StartMatchCountdownOverride_40A2A0(seconds int, noticeKey strman.ID) {
	nowMillis := platformTicks()
	// 0040A2AE multiplies in EAX. CDQ at 0040A2BA sign-extends the result
	// before adding it to the 64-bit clock.
	countdownMillis := int32(seconds) * 1_000
	s.MatchTimer.SetDeadlineMillis(nowMillis + uint64(countdownMillis))
	legacy.SetMatchTimerEnabledInWorld_40A1F0(s.Server, 1)
	if noticeKey != "" {
		s.NetPrintLineToAll(noticeKey)
	}
	s.GameFlags.CountdownOverride_5D539C = true
}

// SetGameModeTimeLimitMinutes_40A040 updates the mode's limit byte and the live deadline.
// GAME.EXE 0040A040 is at PE32 file offset 0xA040.
func (s *Server) SetGameModeTimeLimitMinutes_40A040(modeFlags int, minutes int) {
	storedMinutes := legacy.GameModeTimeLimitCellInWorld_5D5340(s.Server, int16(modeFlags))
	// 0040A04C loads the byte; 0040A0A1 and 0040A11F use it for text and timing.
	limitMinutes := uint8(minutes)
	if *storedMinutes == limitMinutes {
		return
	}
	if legacy.GameFlagsInWorld_40A5B0(s.Server).Has(noxflags.GameSuddenDeath) || s.MatchCountdownOverrideActive_40A300() {
		if s == noxServer {
			message := s.Strings().GetStringInFile("NotInSuddenDeath", "settings.c")
			printCenteredMessage_445490(message)
		}
		return
	}
	legacy.MarkServerSettingsDirtyInWorld_40A670(s.Server)
	if s == noxServer && nox_client_isConnected() {
		if limitMinutes == 0 {
			message := s.Strings().GetStringInFile("parsecmd.c:timedisabled", "settings.c")
			printCenteredMessage_445490(message)
		} else {
			message := s.Strings().GetStringInFile("parsecmd.c:timeset", "settings.c")
			printCenteredMessage_445490(fmt.Sprintf(message, limitMinutes))
			if legacy.HasMatchOpponentsInWorld_40A8A0(s.Server) == 0 {
				message := s.Strings().GetStringInFile("TimeLimitDeferred", "settings.c")
				printCenteredMessage_445490(message)
			}
		}
	}
	*storedMinutes = limitMinutes
	s.MatchTimer.SetDeadlineMillis(platformTicks() + 60_000*uint64(limitMinutes))
}

func (s *Server) tickRunningMatch_4D2A43(tickTime uint64) bool {
	s.updateServerMatch_4D2DA0(tickTime)
	s.ReceiveClientDatagrams_4DEB30()
	s.receiveHostClientPackets_4DEB50()
	if !mainloopContinue {
		return false
	}
	s.MapSend.Update()
	s.NetXfer.Update(s.FrameTS())
	if !legacy.GameFlagsInWorld_40A5B0(s.Server).Has(noxflags.GamePause) {
		s.updateWorldObjects_51B100()
		legacy.UpdateItemRespawnsInServer_4EC720(s)
		if noxflags.HasGame(noxflags.GameModeQuest) {
			s.S().MonsterSpawnTick50D890(server.MonsterSpawnDeleteRuntime50E210{
				DelayedDelete: s.DelayedDelete,
			})
			legacy.RefreshQuestDifficulty_4E4170()
		}
		tickSpellCasting_4FCB70()
		s.abilities.Update()
		s.noxScript.ActRun()
		s.ScriptTick()
		legacy.UpdateVotes_506F30()
		s.deletedObjectsUpdate()
	}
	if err := s.tickPlayerConnections_4DEC80(); err != nil {
		gameLog.Println("update remote players:", err)
		return false
	}
	s.ObjectsAddPending()
	if legacyInputSlotElapsed_4160F0(0x10, s.SecToFrames(10)) {
		s.ProtectTypeCheck()
		markLegacyInputSlotFrame_4160D0(16)
	}
	s.flushPeriodicWOLGameStats_4D2AF5()
	return true
}

// GAME.EXE 004D2AF5 checks for a report after more than 60 seconds of frames.
func (s *Server) flushPeriodicWOLGameStats_4D2AF5() {
	if s != noxServer {
		return
	}
	const slot = legacy.WOLStatsReportInputSlot
	game := legacy.GameFlagsInWorld_40A5B0(s.Server)
	if game.Has(noxflags.GameOnline) && legacy.WOLGameStatsEnabled() &&
		!game.Has(noxflags.GameModeChat) && legacyInputSlotElapsed_4160F0(slot, s.SecToFrames(60)) {
		legacy.FlushGameStatsReport_4263C0()
		markLegacyInputSlotFrame_4160D0(slot)
	}
}

func quitStartFrame_446040() uint32 {
	return quitStartFrame_69DF3C
}

func (s *Server) finishServerTick_4D2B4D() {
	if noxflags.HasEngine(noxflags.EngineReplayWrite | noxflags.EngineReplayRead) {
		legacy.RunReplayObjectChecksumPass_4E76C0()
	}
	if s == noxServer {
		if coopSaveRequested_4DB1B0() {
			s.processCoopSaveRequest_4D2B6B()
		}
		updateTimedCoopPause_4139C0()
	}
	if isShutdownRequested() {
		startShutdown_446190()
	}
	if quitWaitActive_446030() && s.Frame() > s.SecToFrames(5)+quitStartFrame_446040() {
		finishShutdown_446380()
	}
	if !legacy.GameFlagsInWorld_40A5B0(s.Server).Has(noxflags.GamePause) {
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
		s.switchQuestIfRequested_4D6FD0()
		s.applyPendingQuestHostSave_4DCF20()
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

func getServerSettings() *server.Settings {
	return legacy.PublishedServerSettings_416640()
}

func publishedServerClosed_416A00() bool {
	return getServerSettings().AccessFlags.Has(server.ServerClosed)
}

func setPublishedServerClosed_4169E0() {
	getServerSettings().AccessFlags |= server.ServerClosed
}

func clearPublishedServerClosed_4169F0() {
	getServerSettings().AccessFlags &^= server.ServerClosed
}

// playerConnectionTimedOut_4DECA1 checks the elapsed frames since the last
// received packet. GAME.EXE PE32 file offset 0xDECA1.
func (s *Server) playerConnectionTimedOut_4DECA1(player *server.Player) bool {
	timeoutSeconds := 90
	if player.StatusFlags&server.PlayerStatusMapReady != 0 {
		timeoutSeconds = 30
	}
	return s.Frame()-player.LastPacketFrame > s.SecToFrames(timeoutSeconds)
}

// tickPlayerConnections_4DEC80 handles timeouts and outgoing packets at PE32 offset 0xDEC80.
func (s *Server) tickPlayerConnections_4DEC80() error {
	for player := s.Players.First(); player != nil; player = s.Players.Next(player) {
		if player.PlayerUnit == nil {
			continue
		}
		if s.playerConnectionTimedOut_4DECA1(player) {
			inform := server.EncodeInformSingleValue(server.InformPlayerTimeout, player.NetCodeVal)
			s.BroadcastInformPacket_4DA180(inform[:])
			timeout := [1]byte{byte(netmsg.MSG_TIMEOUT_NOTIFICATION)}
			s.NetStr.ByPlayer(player).SendReliable(timeout[:])
			s.PlayerDisconnect(player, server.PlayerDisconnectTimedOut)
		}
		if player.StatusFlags&server.PlayerStatusKickPending != 0 {
			s.PlayerDisconnect(player, server.PlayerDisconnectKicked)
		}
		if player.JoinPhase != server.PlayerJoinReady || player.StatusFlags&server.PlayerStatusMapReady == 0 {
			timestamp, err := netmsg.Append(nil, &noxnet.MsgTimestamp{
				T: uint16(s.Frame()),
			})
			if err != nil {
				panic(err)
			}
			s.NetList.AddToMsgListCli(player.PlayerIndex(), netlist.Kind1, timestamp)
		} else {
			if uint32(player.PlayerUnit.Ind()) == legacy.DeadWord { // see #401
				player.PlayerUnit = nil
				mainloopStop()
				return fmt.Errorf("player unit deleted (%s)", player.Name())
			}
			s.queuePlayerWorldUpdates_518EE0(player.PlayerUnit)
		}
		if player.PlayerUnit == s.Players.HostUnit() {
			s.ImportantPackets().Flush_4E5770(byte(player.Index()), int(netlist.Kind1))
		} else if s.serverUpdateIntervalDue_518F35() {
			s.NetStr.ByPlayer(player).FlushAndPoll()
		}
	}
	return nil
}

// queuePlayerWorldUpdates_518EE0 assembles one recipient's world packets.
// GAME.EXE PE32 file offset 0x118EE0.
func (s *Server) queuePlayerWorldUpdates_518EE0(recipientUnit *server.Object) {
	recipientUpdate := recipientUnit.UpdateDataPlayer()
	entryRecipientIndex := recipientUpdate.Player.PlayerIndex()
	s.NetList.ResetServerUpdateQueue_40F020(entryRecipientIndex)
	const heightReportIntervalSeconds = 15
	if entryRecipientIndex != server.HostPlayerIndex && ((s.Frame()+uint32(entryRecipientIndex))%s.SecToFrames(heightReportIntervalSeconds)) == 0 {
		s.netReportUnitHeightNative4D9020(entryRecipientIndex, recipientUnit)
	}
	if s.serverUpdateIntervalDue_518F35() {
		if recipientUpdate.Player.StatusFlags&server.PlayerStatusFullTimestampPending != 0 {
			timestampPacket, err := netmsg.Append(nil, &noxnet.MsgFullTimestamp{
				T: noxnet.Timestamp(s.Frame()),
			})
			if err != nil {
				panic(err)
			}
			s.queueWorldUpdatePacket_40EF40(entryRecipientIndex, timestampPacket)
			legacy.Nox_xxx_playerUnsetStatus_417530(recipientUpdate.Player, server.PlayerStatusFullTimestampPending)
		} else {
			timestampPacket, err := netmsg.Append(nil, &noxnet.MsgTimestamp{
				T: uint16(s.Frame()),
			})
			if err != nil {
				panic(err)
			}
			s.queueWorldUpdatePacket_40EF40(entryRecipientIndex, timestampPacket)
		}
	}
	if s.serverViewUpdateDue_518FBD(recipientUnit) {
		if recipientUpdate.Player.StatusFlags&(server.PlayerStatusObserver|server.PlayerStatusObservingCreature) != 0 ||
			noxflags.HasEngine(noxflags.EngineReplayRead) {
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
		updateBounds := recipientUpdate.Player.ReplicationViewBounds_519050(100) // GAME.EXE 00582A20, PE32 offset 0x182A20.
		s.Map.VisitObjectsAndMissilesInRect_517ED0(&updateBounds, func(candidate *server.Object) {
			s.updateObjectForNearbyPlayer_5193B0(candidate, recipientUnit)
		})

		visibilityBounds := recipientUpdate.Player.ReplicationViewBounds_519050(128) // GAME.EXE 00583CDC, PE32 offset 0x183CDC.
		eachSecretWallInWorldBounds_517F00(s.Walls.FirstSecret_410780(), visibilityBounds, func(candidate *server.SecretWall) {
			s.syncSecretWallOpenState_519660(candidate, recipientUnit)
		})
		if s.netTrackedObjectRefreshDueNative519710(recipientUpdate) {
			s.refreshOffscreenTrackedObject_519760(recipientUnit, visibilityBounds)
		}
		const cullFrameBit = 1 << 3 // GAME.EXE 005191AB tests bit 3 of the server frame.
		if s.Frame()&cullFrameBit != 0 {
			s.cullWorldObjectsOutsideView_5191B8(recipientUpdate, visibilityBounds)
		}
	}
	if s.serverUpdateIntervalDue_518F35() {
		s.spells.walls.replicateMagicWallsToPlayer_4FF7B0(recipientUpdate.Player)
		legacy.SendSentryGlobesToPlayer_511100(recipientUpdate.Player.Index())
	}
	s.netUpdateRemotePlayerNative501CA0(recipientUnit)
}

// serverUpdateIntervalDue_518F35 gates timestamps and post-view reports.
// GAME.EXE reevaluates this condition at 005192C8 after the world callbacks.
func (s *Server) serverUpdateIntervalDue_518F35() bool {
	if legacy.InternetGameFlagInWorld_85B7B0(s.Server) == 0 {
		return true
	}
	interval := legacy.ServerUpdateRateInWorld_40A6C0(s.Server)
	return s.Frame()%interval == 0 || legacy.GameFlagsInWorld_40A5B0(s.Server).Has(noxflags.GameRoundEnded)
}

// serverViewUpdateDue_518FBD exempts the host and a finished round before dividing.
func (s *Server) serverViewUpdateDue_518FBD(recipientUnit *server.Object) bool {
	if legacy.InternetGameFlagInWorld_85B7B0(s.Server) == 0 || recipientUnit == s.Players.HostUnit() ||
		legacy.GameFlagsInWorld_40A5B0(s.Server).Has(noxflags.GameRoundEnded) {
		return true
	}
	interval := legacy.ServerUpdateRateInWorld_40A6C0(s.Server)
	return s.Frame()%interval == 0
}

// cullWorldObjectsOutsideView_5191B8 scans the world list, then the missile
// list. GAME.EXE starts the scan at PE32 file offset 0x1191B8.
func (s *Server) cullWorldObjectsOutsideView_5191B8(recipientUpdate *server.PlayerUpdateData, viewBounds types.Rectf) {
	recipientBit := uint32(1) << (uint32(recipientUpdate.Player.PlayerInd) & 31)
	cullList := func(firstObject *server.Object) {
		for worldObject := firstObject; worldObject != nil; worldObject = worldObject.Next() {
			if worldObject.Class().HasAny(server.ObjectMapSyncClasses) {
				continue
			}
			if s.Players.PlayerMinimapTracksObject_4173D0(recipientUpdate.Player.PlayerIndex(), worldObject) {
				continue
			}
			if objectBoundsOutsideView_51920A(worldObject, viewBounds) && worldObject.KnownPlayerMask&recipientBit != 0 {
				s.SendObjectOutOfSight_528A60(int(recipientUpdate.Player.PlayerInd), worldObject)
				worldObject.PendingSyncMask |= recipientBit
				worldObject.KnownPlayerMask &^= recipientBit
			}
		}
	}
	cullList(s.Objs.First())
	cullList(s.Objs.MissileList)
}

func objectBoundsOutsideView_51920A(worldObject *server.Object, viewBounds types.Rectf) bool {
	objectMin, objectMax := worldObject.CollisionBoundsMin, worldObject.CollisionBoundsMax
	// 00519227 and 00519249 test x87 C0, including unordered comparisons.
	return objectMin.X > viewBounds.Max.X || !(objectMax.X >= viewBounds.Min.X) ||
		objectMin.Y > viewBounds.Max.Y || !(objectMax.Y >= viewBounds.Min.Y)
}

// refreshOffscreenTrackedObject_519760 advances the minimap list once and
// reports an offscreen target. GAME.EXE PE32 file offset 0x119760.
func (s *Server) refreshOffscreenTrackedObject_519760(recipientUnit *server.Object, viewBounds types.Rectf) {
	recipientUpdate := recipientUnit.UpdateDataPlayer()
	recipientIndex := recipientUpdate.Player.PlayerIndex()
	trackedObject := s.Players.NextMinimapObject_4172C0(recipientIndex)
	if trackedObject == nil {
		return
	}
	if trackedObject.Flags().Has(object.FlagDestroyed) {
		s.Players.UnmarkMinimapObjectForAll_417430(trackedObject)
		return
	}
	position := trackedObject.WorldPosition
	// Lower-edge comparisons at 005197B5 and 005197CF also accept unordered.
	if !(position.X >= viewBounds.Min.X) || position.X > viewBounds.Max.X ||
		!(position.Y >= viewBounds.Min.Y) || position.Y > viewBounds.Max.Y {
		trackedObject.PendingSyncMask |= uint32(1) << recipientIndex
		s.sendWorldObjectToPlayer_519410(recipientUnit, trackedObject)
		s.netReportUnitHeightNative4D9020(recipientIndex, trackedObject)
		recipientUpdate.LastTrackedObjectRefreshFrame = s.Frame()
	}
}

// updateObjectForNearbyPlayer_5193B0 handles candidates from the viewport
// query. GAME.EXE PE32 file offset 0x1193B0.
func (s *Server) updateObjectForNearbyPlayer_5193B0(worldObject, recipientUnit *server.Object) {
	recipientUpdate := recipientUnit.UpdateDataPlayer()
	if recipientUnit == worldObject {
		s.netUpdateObjectSpecialNative527E50(recipientUnit, worldObject)
		// 005193CC reloads the Player link from the cached update record.
		if recipientUpdate.Player.StatusFlags&server.PlayerStatusObserver == 0 {
			return
		}
	}
	if !noxflags.HasGame(noxflags.GameOnline) || recipientUpdate.DrawableResetFrame != s.Frame() {
		s.sendWorldObjectToPlayer_519410(recipientUnit, worldObject)
	}
}

// startServerSession_4D1660 initializes server resources and the host listener.
// GAME.EXE PE32 file offset 0xD1660.
func (s *Server) startServerSession_4D1660() error {
	gameLog.Println("new server session")
	legacy.ResetServerSessionLatch_4D15C0()
	important := s.ImportantPackets()
	important.SetRecipientMask_85B404(uint32(1) << server.HostPlayerIndex)
	s.Players.SetHost(nil, nil)
	legacy.ClearQuestPlayerStateInWorld_4D7B40(s.Server)
	legacy.SetWOLReconnectExpired_41E4B0(0)
	s.Objs.ResetObjectScriptIDs()
	legacy.InitPlayerProtection_56F1C0()
	s.Players.ResetAll()
	s.NetList.ResetAll()
	important.ResetRates_4E4EF0()
	important.ResetSendCounters_4E4ED0()
	s.Audio.Init(s.Server)
	s.Audio.SetMonsterHearing(s.ai.enqueueMonsterSound_50CD40)
	if err := s.loadServerThings_4E2B60(); err != nil {
		return err
	}
	legacy.LoadMOTD_4463E0(serverMOTDSlot)
	s.TeamsReset()
	legacy.InitPrivatePlayerRecords_4259C0()
	s.Players.Camper.Reset()
	if legacy.LoadMapHazardTypes_518770() == 0 {
		return errors.New("sub_518770 failed")
	}
	const objectPoolCapacity_4D16F9 = 5000
	allocateObjectPool := s.Objs.Init
	if e2e.highObjectAddresses {
		allocateObjectPool = s.Objs.InitHigh
	}
	if !allocateObjectPool(objectPoolCapacity_4D16F9) {
		return errors.New("nox_xxx_allocClassArrayObjects_4E3360 failed")
	}
	s.Map.Init()
	s.AI.Paths.Init(s.Server)
	s.spells.Init(s)
	if s.initializeSpellRuntime_4FC9B0() == 0 {
		return errors.New("nox_xxx_allocSpellRelatedArrays_4FC9B0 failed")
	}
	s.MapGroups.Init()
	if s.ItemRespawns().Init_4ECA60() == 0 {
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
	s.spells.walls.initializeMagicWallPool_4FF730(s) // GAME.EXE 004D176F, after the vote pool.
	if legacy.ResolveMonsterDefinitionTypes_517520() == 0 {
		return errors.New("nox_xxx_monsterList_517520 failed")
	}
	legacy.LoadServerAccessLists_416920()
	dedicatedReplay := isDedicatedServer && noxflags.HasEngine(noxflags.EngineReplayRead)
	if !dedicatedReplay && !noxflags.HasGame(noxflags.GameModeCoop) {
		if err := s.openGameListener_4DEBC0(context.Background(), s.ServerPort()); err != nil {
			return err
		}
	}
	s.Abils.Init4FB990()
	if !s.Map.PendingOwnership.Initialize_516EE0() {
		return errors.New("nox_xxx_allocPendingOwnsArray_516EE0 failed")
	}
	legacy.ResetMapPolygonsInWorld_421B10(s.Server)
	resetQuestAndCoopSaveState_4DB0A0()
	legacy.ResetQuestMapHistory_4D0F30()
	if dedicatedReplay {
		return nil
	}
	startupFlags := noxflags.GetGame()
	startupMap := s.selectedMapFilename_409B30()
	return completeServerSessionStartup(func() error {
		return s.StartServices(isDedicatedServer)
	}, s.closeServerSession_4D3200, func() {
		// Normal session teardown selects the menu/default map and mode. A
		// startup retry must retain the caller's original selection instead.
		s.setCurrentMapFilename_409D70(startupMap)
		noxflags.UnsetGame(noxflags.GetGame() &^ startupFlags)
		noxflags.SetGame(startupFlags)
	})
}

// closeServerSession_4D3200 releases the listener and all session-owned world
// state. GAME.EXE PE32 file offset 0xD3200.
func (s *Server) closeServerSession_4D3200() {
	s.maybeStopRegister()
	s.ai.freeMonsterSoundEvents_50D1E0()
	resetCoopSaveState_4DB100()
	legacy.ResetMapPolygonsInWorld_421B10(s.Server)
	s.Map.PendingOwnership.Release_516F10()
	s.spells.walls.releaseMagicWallPool_4FF770()
	s.stopReplayRecording_4D33B0()
	s.stopReplayPlayback_4D3530()
	s.Players.ResetAll()
	legacy.FreeMOTD_446490(serverMOTDSlot)
	legacy.FreePrivatePlayerRecords_4259F0()
	s.resetServerMapState_4D12E0(legacy.MapCleanupDiscardPlayerState)
	s.resetLocalGameSettings_40A380()
	s.ImportantPackets().Reset_4E4DE0()
	s.Map.Debug.Reset()
	s.MapGroups.Free()
	s.springs.Reset()
	s.abilities.Free()
	s.spells.Free()
	s.releaseSpellRuntime_4FCA80()
	s.AI.Paths.Free()
	s.Map.Free()
	s.Audio.Free()
	s.ItemRespawns().Free_4ECA90()
	legacy.FreeVotePool_506720()
	s.S().MonsterSpawnFree50D820()
	s.S().TradeFree50E300()
	legacy.SaveAndReleaseServerAccessLists_416950()
	s.Objs.FreeObjects()
	s.FreeObjectTypes()
	freeMapObjectTypeTOC_42BF80()
	if !noxflags.HasGame(noxflags.GameModeCoop) {
		s.CloseGameListener_4DEC60()
	}
	legacy.ClearPlayerProtectionRecords_56F3B0()
	s.NetList.ResetAll()
	setPendingQuestHostSavePath_4DCEE0("")
	// GAME.EXE 004D32E0 deletes the save named by the format at 005B72F4.
	_ = ifs.Remove(datapath.Save("_temp_.dat"))
}

// releaseMapgenStaging_4D3C30 frees the staging state. GAME.EXE PE32 file
// offset 0xD3C30 closes the area's global stream before sampling its clock.
func (s *Server) releaseMapgenStaging_4D3C30() {
	legacy.FreeMapStagingInWorld_503F40(s.Server)
	legacy.ClearLastGeneratedWaypointInWorld_51D0E0(s.Server)
}

const lastLoadedServerMapNameSize = 1024

// lastLoadedServerMapName_74831C holds the active game's last successful map.
// GAME.EXE 004CF969 copies the name that #return reads at 004CF629.
func lastLoadedServerMapName_74831C() []byte {
	return memmap.Slice(0x5D4594, 0x74831C-0x5D4594)[:lastLoadedServerMapNameSize]
}

func (s *Server) lastLoadedMapName_74831C() []byte {
	if s == noxServer {
		return lastLoadedServerMapName_74831C()
	}
	return s.lastLoadedMapName[:]
}

// resolveRequestedServerMap_4CF617 handles #return and generated area names.
// GAME.EXE PE32 file offset 0xCF617.
func (s *Server) resolveRequestedServerMap_4CF617(requestedMapName string) (string, error) {
	if strings.EqualFold(requestedMapName, "#return") {
		return alloc.GoStringS(s.lastLoadedMapName_74831C()), nil
	}
	if !strings.HasPrefix(requestedMapName, "#") {
		return requestedMapName, nil
	}
	legacy.InitializeMapgenAreaArchiveInWorld_4D39F0(datapath.Data(), s.Server)
	// GAME.EXE 004CF672 strips the first dot before naming the generated area.
	areaName, _, _ := strings.Cut(requestedMapName[1:], ".")
	s.MapgenWorkspace.SetAreaName(areaName)
	generatedMapName := "$" + areaName + ".map"
	s.setCurrentMapFilename_409D70(generatedMapName)
	if legacy.GenerateServerMapInWorld_4D4320(s.Server, s.resetServerMapState_4D12E0) == 0 {
		s.resetServerMapState_4D12E0(legacy.MapCleanupPreservePlayerState)
		return "", errors.New("could not generate server map")
	}
	s.releaseMapgenStaging_4D3C30()
	return generatedMapName, nil
}

// serverMapPath_4CF6D4 prefixes a bare map name with its directory. Qualified
// paths include saved maps and map overrides. GAME.EXE PE32 offset 0xCF6D4.
func serverMapPath_4CF6D4(mapName string) string {
	mapPath := filepath.FromSlash(strings.ReplaceAll(mapName, "\\", "/"))
	if strings.ContainsRune(mapPath, filepath.Separator) {
		return mapPath
	}
	mapDirectory := strings.TrimSuffix(mapPath, filepath.Ext(mapPath))
	return filepath.Join("maps", mapDirectory, mapPath)
}

// ensureServerMapFile_4CF77C unpacks a missing map, as GAME.EXE does at PE32
// offset 0xCF811. OpenNox also supports a sibling NXZ in a dotted directory.
func ensureServerMapFile_4CF77C(mapPath string) error {
	if _, err := ifs.Stat(mapPath); err == nil {
		return nil
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	archivePath := mapArchivePath_4AC3EC(mapPath)
	if _, err := ifs.Stat(archivePath); errors.Is(err, fs.ErrNotExist) {
		// 004CF794 searches for the first dot in the full map path.
		legacyArchiveStem, _, foundDot := strings.Cut(mapPath, ".")
		legacyArchivePath := legacyArchiveStem + ".nxz"
		if !foundDot || legacyArchivePath == archivePath {
			return err
		}
		archivePath = legacyArchivePath
	} else if err != nil {
		return err
	}
	if err := cnxz.DecompressFile(archivePath, mapPath); err != nil {
		return fmt.Errorf("cannot decompress map %q: %w", archivePath, err)
	}
	return nil
}

// loadServerMapFile_4CF5F0 loads the server map, runs its startup script, and
// applies its rules. GAME.EXE PE32 file offset 0xCF5F0.
func (s *Server) loadServerMapFile_4CF5F0(requestedMapName string, unencryptedMap bool) error {
	gameLog.Printf("loading map %q", requestedMapName)
	cntGameMap.WithLabelValues(filepath.Base(requestedMapName)).Inc()
	legacy.ResetFloorStampPass_481410()
	s.ObjectsAddPending()
	s.PublishPendingWaypoints_5799C0()
	mapName, err := s.resolveRequestedServerMap_4CF617(requestedMapName)
	if err != nil {
		return err
	}
	if mapName == "" {
		return errors.New("empty map name")
	}
	mapPath := serverMapPath_4CF6D4(mapName)
	if err := ensureServerMapFile_4CF77C(mapPath); err != nil {
		return err
	}
	// 004CF823 probes the selected map's metadata before opening the stream.
	_ = readNamedMapMetadataInto_4CFE10(s.getServerMap(), legacy.MapMetadataInWorld_974880(s.Server), false)
	mapCryptKey := crypt.MapKey
	if unencryptedMap {
		mapCryptKey = -1
	}
	if err := s.readServerMapFile_4CF84A(mapPath, mapCryptKey); err != nil {
		return err
	}
	s.applyLoadedServerMapRules_4CF8E0(mapPath)
	alloc.StrCopy(s.lastLoadedMapName_74831C(), mapName)
	s.MapSend.SetMapFile(mapPath)
	return nil
}

// readServerMapFile_4CF84A keeps the map open through its startup script.
func (s *Server) readServerMapFile_4CF84A(mapPath string, mapCryptKey int) error {
	mapFile, err := cryptfile.OpenFile(mapPath, cryptfile.ReadOnly, mapCryptKey)
	if err != nil {
		return err
	}
	defer mapFile.Close()
	mapCRC, err := readMapHeaderCRC_4AC458(mapFile)
	if err != nil {
		return err
	}
	s.publishMapCRC_409B10(mapCRC)
	// Script VM init must be done before map sections are read.
	// This is done because object section will need to bind to script function names.
	// Doing VMs init after map load is too late in this case.
	mapScriptFilename := filepath.Base(mapFile.File.File.Name())
	if s == noxServer {
		mapScriptFilename = s.currentMapFilename_409B30()
	}
	s.vmsInitMap(mapScriptFilename)
	if err := s.readServerMapSections_4CFCE0(mapFile); err != nil {
		gameLog.Println("server read map:", err)
		return err
	}
	s.noxScript.runInitialMapScript_507290()
	return nil
}

// applyLoadedServerMapRules_4CF8E0 updates the loading world after the map
// script runs. GAME.EXE PE32 file offset 0xCF8E0.
func (s *Server) applyLoadedServerMapRules_4CF8E0(mapPath string) {
	if legacy.GameFlagsInWorld_40A5B0(s.Server).Has(noxflags.GameMapEditor) {
		return
	}
	s.applyServerMapMode_4CF990()
	// GAME.EXE 004CF905 publishes the selected mode before applying the map's rule files.
	legacy.PublishUpdatedWOLRulesInWorld_416690(s.Server)
	legacy.UnsetGameFlagsInWorld_40A540(s.Server, noxflags.GameSuddenDeath)
	if s == noxServer {
		legacy.ClearRankObjectiveCarriers_470680()
	}
	// 004D0550 locates the directory's user.rul using a backslash separator.
	legacy.LoadMapRulesInWorld_4D0550(s, ifs.Denormalize(mapPath))
	legacy.RefreshGameSettingsInWorld_4161E0(s.Server)
	if !legacy.GameFlagsInWorld_40A5B0(s.Server).Has(noxflags.GameModeChat) {
		legacy.CopyGameSettingsRecordInWorld_4165F0(s.Server, server.GameSettingsLiveRecordIndex, server.GameSettingsOptionsRecordIndex)
	}
}

// SwitchMap probes the next map while preserving the current MapInfo record.
// GAME.EXE PE32 file offset 0xD2450.
func (s *Server) SwitchMap(mapPath string) {
	gameLog.Printf("switch map: %q", mapPath)
	nextMetadata := *legacy.MapMetadataInWorld_974880(s.Server)

	mapLookupName := mapPath
	if ext := filepath.Ext(mapPath); ext != "" {
		mapLookupName = strings.TrimSuffix(mapLookupName, ext)
	}
	mapLookupName = strings.ToLower(mapLookupName)
	_ = readNamedMapMetadataInto_4CFE10(mapLookupName, &nextMetadata, false)
	legacy.SetQuestDefaultItemFlagsInWorld_4CFDF0(s.Server, int32(nextMetadata.ModeFlags()))
	s.mapTransitionPending_74E680 = 1
	nextMapPath, waypoint, hasWaypoint := strings.Cut(mapPath, ":")
	if hasWaypoint {
		s.mapEntryWaypointName_74E68C = waypoint
	}
	s.mapEntryWaypointPending_74E70C = hasWaypoint
	if s.MapSend.Active() != 0 {
		s.MapSend.AbortAll(0)
	}
	s.setCurrentMapFilename_409D70(nextMapPath)
}

// mapModeFlags are the four bytes at MapInfo +0x570, read at 004CFC94 and
// 004CFFA4. Their bit positions differ from the live GameFlag values.
type mapModeFlags uint32

const (
	mapModeCampaign    mapModeFlags = 0x00000001
	mapModeQuest       mapModeFlags = 0x00000002
	mapModeArena       mapModeFlags = 0x00000004
	mapModeCTF         mapModeFlags = 0x00000008
	mapModeKOTR        mapModeFlags = 0x00000010
	mapModeElimination mapModeFlags = 0x00000020
	mapModeFlagBall    mapModeFlags = 0x00000040
	mapModeChat        mapModeFlags = 0x80000000
)

// preferredMapGameMode_4CFC90 is the fallback when the selected mode is
// unavailable on the map. GAME.EXE PE32 file offset 0xCFC90.
func preferredMapGameMode_4CFC90(mapModes mapModeFlags) noxflags.GameFlag {
	switch {
	case mapModes&mapModeArena != 0:
		return noxflags.GameModeArena
	case mapModes&mapModeElimination != 0:
		return noxflags.GameModeElimination
	case mapModes&mapModeCTF != 0:
		return noxflags.GameModeCTF
	case mapModes&mapModeKOTR != 0:
		return noxflags.GameModeKOTR
	case mapModes&mapModeFlagBall != 0:
		return noxflags.GameModeFlagBall
	case mapModes&mapModeQuest != 0:
		return noxflags.GameModeQuest
	default:
		return noxflags.GameModeChat
	}
}

// mapTypeFlagsToGameFlags_4CFF50 translates the 32-bit map flags regardless of
// the host int width. GAME.EXE PE32 file offset 0xCFF50.
func mapTypeFlagsToGameFlags_4CFF50(rawMapModes int) noxflags.GameFlag {
	mapModes := mapModeFlags(rawMapModes)
	var gameFlags noxflags.GameFlag
	if mapModes&mapModeCampaign != 0 {
		gameFlags |= noxflags.GameModeCoopTeam
	}
	if mapModes&mapModeQuest != 0 {
		gameFlags |= noxflags.GameModeQuest
	}
	if mapModes&mapModeArena != 0 {
		gameFlags |= noxflags.GameModeArena
	}
	if mapModes&mapModeElimination != 0 {
		gameFlags |= noxflags.GameModeElimination
	}
	if mapModes&mapModeCTF != 0 {
		gameFlags |= noxflags.GameModeCTF
	}
	if mapModes&mapModeKOTR != 0 {
		gameFlags |= noxflags.GameModeKOTR
	}
	if mapModes&mapModeFlagBall != 0 {
		gameFlags |= noxflags.GameModeFlagBall
	}
	if mapModes&mapModeChat != 0 {
		gameFlags |= noxflags.GameModeChat
	}
	return gameFlags
}

// mapMetadataGameFlags_4CFFA0 translates the flags in the MapInfo record.
// GAME.EXE PE32 file offset 0xCFFA0.
func mapMetadataGameFlags_4CFFA0(mapMetadata *legacy.MapMetadataRecord) noxflags.GameFlag {
	return mapTypeFlagsToGameFlags_4CFF50(int(mapMetadata.ModeFlags()))
}

// applyServerMapMode_4CF990 selects the live mode after refreshing the map
// metadata. GAME.EXE PE32 file offset 0xCF990.
func (s *Server) applyServerMapMode_4CF990() {
	world := s.Server
	settings := legacy.ActiveGameSettingsRecordInWorld_4165B0(world)
	mapMetadata := legacy.MapMetadataInWorld_974880(world)
	if legacy.GameFlagsInWorld_40A5B0(world).Has(noxflags.GameModeElimination) &&
		(mapModeFlags(mapMetadata.ModeFlags())&mapModeChat != 0 || !noxflags.GameFlag(settings.GameFlags).Has(noxflags.GameModeElimination)) {
		legacy.SetAutoRespawnRuleInWorld_40A5E0(world, 0)
	}
	if s == noxServer {
		legacy.HideCTFHUD_455C10()
		legacy.HideFlagBallHUD_456050()
	}
	if legacy.GameFlagsInWorld_40A5B0(world).Has(noxflags.GameModeQuest) && mapModeFlags(mapMetadata.ModeFlags())&mapModeChat != 0 {
		s.restoreSavedPlayerStats_4D6B10(true)
		s.TeamsRemoveActive(true)
	}
	mapName := s.getServerMap()
	gameLog.Printf("checking map flags for %q", filepath.Base(mapName))
	if err := readNamedMapMetadataInto_4CFE10(mapName, mapMetadata, false); err != nil {
		gameLog.Println("check map file:", err)
		if !legacy.GameFlagsInWorld_40A5B0(world).Has(noxflags.GameModeCoopTeam) {
			s.setLoadedMapMode(noxflags.GameModeArena)
			legacy.SetMapCycleEnabledInWorld_4D0D90(world, 1)
		}
		return
	}
	mapModes := mapModeFlags(mapMetadata.ModeFlags())
	switch {
	case mapModes&mapModeCampaign != 0:
		gameLog.Println("setting coop mode")
		legacy.UnsetGameFlagsInWorld_40A540(world, noxflags.GameModeMask)
		s.createCoopTeam()
		legacy.SetGameFlagsInWorld_40A4D0(world, noxflags.GameModeCoop)
	case mapModes&mapModeQuest != 0:
		gameLog.Println("setting quest mode")
		wasChat := legacy.GameFlagsInWorld_40A5B0(world).Has(noxflags.GameModeChat)
		s.setLoadedMapMode(noxflags.GameModeQuest)
		if wasChat {
			s.setupQuestGame_4D6C70()
		}
	case mapModes&mapModeChat != 0:
		gameLog.Println("setting chat mode")
		legacy.SetMatchTimerEnabledInWorld_40A1F0(world, 0)
		s.setLoadedMapMode(noxflags.GameModeChat)
		if s.Teams.Count() != 0 {
			legacy.AssignChatTeamFlagsInWorld_418640(world)
			if !legacy.GameplayFlagsInWorld_417D90(world).Has(noxflags.GameplayAutoAssignTeams) &&
				!legacy.GameFlagsInWorld_40A5B0(world).Has(noxflags.GameClanLadder) {
				legacy.ToggleChatTeamFlagsInWorld_418690(world, 1)
			}
		}
	default:
		s.applyCompetitiveMapMode_4CFAEB(settings, mapModes)
	}
}

func (s *Server) setLoadedMapMode(mode noxflags.GameFlag) {
	legacy.UnsetGameFlagsInWorld_40A540(s.Server, noxflags.GameModeMask)
	legacy.SetGameFlagsInWorld_40A4D0(s.Server, mode)
}

// applyCompetitiveMapMode_4CFAEB chooses an allowed settings mode and prepares
// its objectives. GAME.EXE PE32 file offset 0xCFAEB.
func (s *Server) applyCompetitiveMapMode_4CFAEB(settings *server.GameSettingsRecord, mapModes mapModeFlags) {
	const preservedRuleBits_4CFB06 = 0xE80F
	if allowedModes := mapTypeFlagsToGameFlags_4CFF50(int(mapModes)); noxflags.GameFlag(settings.GameFlags)&allowedModes == 0 {
		settings.GameFlags = settings.GameFlags&preservedRuleBits_4CFB06 | uint16(preferredMapGameMode_4CFC90(mapModes))
	}
	if !noxflags.GameFlag(settings.GameFlags).Has(noxflags.GameModeKOTR) {
		legacy.RemoveMapCrownsInServer_4CFC30(s)
	}
	selectedMode := noxflags.GameFlag(settings.GameFlags)
	switch {
	case selectedMode.Has(noxflags.GameModeCTF):
		gameLog.Println("setting CTF mode")
		if s.MapInfoSetCapflag417EA0() != 0 {
			s.setLoadedMapMode(noxflags.GameModeCTF)
		}
	case selectedMode.Has(noxflags.GameModeFlagBall):
		gameLog.Println("setting flagball mode")
		if s.MapInfoSetFlagball417F30() != 0 {
			s.setLoadedMapMode(noxflags.GameModeFlagBall)
			s.Spells.Enable(spell.SPELL_WALL, false)
		}
	case selectedMode.Has(noxflags.GameModeKOTR):
		gameLog.Println("setting KOTR mode")
		if s.MapInfoSetKotr4180D0() != 0 {
			s.setLoadedMapMode(noxflags.GameModeKOTR)
		}
	case selectedMode.Has(noxflags.GameModeElimination):
		gameLog.Println("setting elimination mode")
		if !legacy.GameFlagsInWorld_40A5B0(s.Server).Has(noxflags.GameModeElimination) {
			legacy.SetAutoRespawnRuleInWorld_40A5E0(s.Server, 1)
		}
		s.setLoadedMapMode(noxflags.GameModeElimination)
	default:
		gameLog.Println("setting arena mode")
		s.setLoadedMapMode(noxflags.GameModeArena)
	}
}

// GAME.EXE 00517970 (PE32 offset 0x117970) moves the object's spatial links.
func (s *Server) reindexObjectAfterMovement_517970(movedObject *server.Object) {
	s.Map.RemoveObjectFromIndex(movedObject)
	if s.Map.PositionInsideObjectGrid_517590(movedObject.NextPosition) {
		s.Map.AddObjectToIndex(movedObject)
		return
	}
	// Stop the map when an invalid position would delete a player unit (#401).
	if movedObject.Class().Has(object.ClassPlayer) {
		gameLog.Printf("attempting to delete player unit; stopping the map")
		mainloopStop()
		return
	}
	asObjectS(movedObject).Delete()
}

func resetQuestAndCoopSaveState_4DB0A0() {
	setPendingQuestHostSavePath_4DCEE0("")
	questShutdownAfterSaveTransfers_751F38 = false
	questHostWasClosedBeforeSaving_751F3C = false
	coopSave.requested = false
	coopSave.exit = nil
	coopSave.requestFrame = 0
	coopSave.delayFrames = 0
	legacy.SoloMapRestoreInWorld(nil).CleanupMigratingCreatures_751F6C = 0
	setSoloQuestSavedStage_4DCE60(0)
	noxServer.quest.mapName = ""
	coopExitMigrationPending_751F4C = false
}

// resetServerMapState_4D12E0 releases the old map while preserving objects
// selected by the original 32-bit mode. GAME.EXE PE32 file offset 0xD12E0.
func (s *Server) resetServerMapState_4D12E0(preservationMode int32) {
	world := s.Server
	legacy.SetGameFlagsInWorld_40A4D0(world, noxflags.GameMapCleanup)
	defer legacy.UnsetGameFlagsInWorld_40A540(world, noxflags.GameMapCleanup)

	// Teams can persist across maps, but their spawn flags belong to the old map.
	for team := s.Teams.First(); team != nil; team = s.Teams.Next(team) {
		team.ChatSpawnFlag = nil
	}

	s.Map.PendingOwnership.Clear_516F30()
	legacy.ResetMapPolygonsInWorld_421B10(world)
	const defaultMapAmbient_4D12E3 = 25
	ambientColor := [3]uint32{defaultMapAmbient_4D12E3, defaultMapAmbient_4D12E3, defaultMapAmbient_4D12E3}
	legacy.SetMapAmbientColorInWorld_469B90(ambientColor, world)
	if legacy.GameFlagsInWorld_40A5B0(world).Has(noxflags.GameClient) && noxClient != nil && noxClient.srv == s {
		noxClient.setRenderAmbientColor_4349C0(ambientColor)
	}
	s.resetMapScriptState_511E60()
	if legacy.GameFlagsInWorld_40A5B0(world).Has(noxflags.GameModeCoop) {
		s.SpellCancellationTraversal4FCEB0(preservationMode)
	} else {
		s.SpellCancellationTraversal4FCEB0(legacy.MapCleanupDiscardPlayerState)
	}
	s.spells.walls.resetMagicWallPoolForMap_4FF790()
	s.resetPlayersForDepartingMap_4D136A()
	s.drainDepartingMapObjects_4D13DD(preservationMode)
	s.resetSurvivingMapUnits_4D13FE()
	world.ObjectNetCodeCacheClear4ECFE0()
	s.noxScript.objectCache_81B058.Clear_511E20()
	s.Walls.Reset()
	resetSpellGestures_4FCAC0(preservationMode, int32(bool2int(preservationMode != legacy.MapCleanupDiscardPlayerState)))
	s.clearDepartingMapServices_4D14DD()
}

// resetPlayersForDepartingMap_4D136A clears player navigation, forced freeze
// and active trades before the old objects are deleted. GAME.EXE offset 0xD136A.
func (s *Server) resetPlayersForDepartingMap_4D136A() {
	for playerUnit := s.Players.FirstUnit(); playerUnit != nil; playerUnit = s.NextPlayerUnit4DA7F0(playerUnit) {
		playerUpdate := playerUnit.UpdateDataPlayer()
		legacy.ClearPlayerWaypoints_4F7950(playerUnit)
		playerUpdate.CollisionWall = nil
		legacy.Nox_xxx_unitUnFreeze_4E7A60(playerUnit, 1)
		tradeSession := playerUpdate.TradeSession
		playerUpdate.ElectricZapFrames = 0
		if tradeSession != nil {
			if s.Server.IsTradeSessionNative(tradeSession) {
				s.tradeExitNative50F4C0(tradeSession)
			} else {
				legacy.CancelTradeSession_510DC0(tradeSession)
			}
		}
		playerUpdate.TradeSession = nil
		if playerUnit.Update == legacy.Get_nox_xxx_updatePlayerMonsterBot_4FAB20() {
			legacy.Nox_xxx_playerBotCreate_4FA700(playerUnit)
		}
	}
}

// drainDepartingMapObjects_4D13DD repeats the deletion pass if spell or
// destruction callbacks publish more pending objects. GAME.EXE offset 0xD13DD.
func (s *Server) drainDepartingMapObjects_4D13DD(preservationMode int32) {
	for {
		s.ObjectsAddPending()
		legacy.DeleteDepartingMapObjectsInServer_4E5BF0(s, preservationMode)
		s.spells.duration.process4FEEF0()
		s.FinalizeDeletingObjects()
		if s.Objs.Pending == nil {
			return
		}
	}
}

// resetSurvivingMapUnits_4D13FE clears old targets, script callbacks and
// hearing state on surviving units. GAME.EXE PE32 file offset 0xD13FE.
func (s *Server) resetSurvivingMapUnits_4D13FE() {
	for worldObject := s.Objs.First(); worldObject != nil; worldObject = worldObject.Next() {
		worldObject.DamageSource = nil
		if legacy.IsOfflineMigratingMonsterInWorld_4E5B50(s.Server, worldObject) {
			monsterUpdate := worldObject.UpdateDataMonster()
			monsterUpdate.ScriptEnemySighted.Func = -1
			monsterUpdate.ScriptLookingForEnemy.Func = -1
			monsterUpdate.ScriptDeath.Func = -1
			monsterUpdate.ScriptChangeFocus.Func = -1
			monsterUpdate.ScriptIsHit.Func = -1
			monsterUpdate.ScriptRetreat.Func = -1
			monsterUpdate.ScriptCollision.Func = -1
			monsterUpdate.ScriptHearEnemy.Func = -1
			monsterUpdate.ScriptEndOfWaypoint.Func = -1
			monsterUpdate.ScriptLostEnemy.Func = -1
			monsterUpdate.HeardSourceNetCode = 0
			monsterUpdate.HeardSoundFrame = 0
		}
	}
	s.ai.clearMonsterSoundEvents_50D1C0()
	for missile := s.Objs.MissileList; missile != nil; missile = missile.Next() {
		if legacy.IsCoopPlayerPixieInWorld_4E5B80(s.Server, missile) {
			s.ClearPixieTarget4E81D0(missile)
		}
	}
}

// clearDepartingMapServices_4D14DD releases the floor records, map lists and
// per-map service state. GAME.EXE PE32 file offset 0xD14DD.
func (s *Server) clearDepartingMapServices_4D14DD() {
	legacy.ResetMapFloorTilesInWorld_4D14DD(s.Server)
	s.Walls.ClearSecret_410730()
	s.Walls.ClearBreakable()
	s.DeleteMapWaypoints_579DD0()
	s.CollisionHits.Reset_5486D0() // GAME.EXE 00511840 tail-jumps to 005486D0.
	s.DecayDestroy5117B0()
	s.springs.Reset()
	s.Map.Debug.Reset()
	s.MapGroups.Reset()
	s.SentryGlobeReset510E50()
	legacy.ResetScavengerTreasureGoal_4D1610()
	s.ItemRespawns().Reset_4EC5B0()
	s.S().TradeReset50E360()
	s.S().MonsterSpawnReset50D7E0()
	s.ImportantPackets().PurgeObjectPackets_4E4F80()
}
