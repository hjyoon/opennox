package opennox

import (
	"encoding"
	"encoding/binary"
	"fmt"
	"image"

	"github.com/opennox/libs/noxnet"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

// observedCreature_4DDF30 reads the active creature camera at PE32 offset 0xDDF30.
func observedCreature_4DDF30(playerUnit *server.Object) *server.Object {
	observer := (*server.PlayerUpdateData)(playerUnit.UpdateData).Player
	if observer.StatusFlags&server.PlayerStatusObservingCreature == 0 {
		return nil
	}
	return observer.CameraFollowTarget
}

func enterPlayerObserverMode_4E6860(player *server.Player, showJumpPrompt, forceEntry int) int {
	return noxServer.enterObserverMode_4E6860(player, showJumpPrompt, forceEntry)
}

func leavePlayerObserverMode_4E6AA0(pl *server.Player) {
	noxServer.playerLeaveObserver_4E6AA0(pl)
}

func clientPlayer() *server.Player {
	return noxServer.Players.ByID(legacy.ClientPlayerNetCode())
}

func clientCurSave() *server.SaveGameInfo {
	return memmap.PtrT[server.SaveGameInfo](0x85B3FC, legacy.CurrentPlayerSaveInfoOffset_85DEE0)
}

func clientPlayerInfo() *server.SavePlayerInfo {
	return &clientCurSave().Player
}

func BlindPlayers(blind bool) {
	noxServer.Nox_xxx_netMsgFadeBegin_4D9800(!blind, false)
}

type Player = server.Player

func (s *Server) PlayerSetPos(p *Player, pos types.Pointf) {
	if p == nil {
		return
	}
	u := p.PlayerUnit
	if u == nil {
		return
	}
	asObjectS(u).SetPos(pos)
}

func (s *Server) PlayerPrint(p *Player, text string) {
	legacy.Nox_xxx_netSendLineMessage_4D9EB0(p.PlayerUnit, text)
}

func (s *Server) PlayerBlind(p *Player, blind bool) {
	legacy.Nox_xxx_netMsgFadeBeginPlayer(p.Index(), bool2int(!blind), 0)
}

func (s *Server) PlayerCinema(p *Player, v bool) {
	// TODO: only works for everyone for now
	s.CinemaPlayers(v)
}

func (s *Server) PlayerDisconnect(p *server.Player, v int) {
	if !p.IsActive() {
		return
	}
	nox_xxx_playerDisconnFinish_4DE530(p.PlayerIndex(), int8(v))
	legacy.Nox_xxx_playerForceDisconnect_4DE7C0(p.PlayerIndex())
	s.Nox_xxx_netStructReadPackets2_4DEC50(p.PlayerIndex())
}

func (s *Server) PlayerDisconnectByIndCode4(ind ntype.PlayerInd) { // nox_xxx_playerDisconnByPlrID_4DEB00
	if pl := s.Players.ByInd(ind); pl != nil {
		s.PlayerDisconnect(pl, 4)
	}
}

func (s *Server) PlayerDisconnectByInd(ind ntype.PlayerInd, v int8) { // nox_xxx_playerCallDisconnect_4DEAB0
	if pl := s.Players.ByInd(ind); pl != nil {
		s.PlayerDisconnect(pl, int(v))
	}
}

func (s *Server) PlayerGoObserver(player *server.Player, showJumpPrompt, forceEntry bool) bool {
	return s.enterObserverMode_4E6860(player, bool2int(showJumpPrompt), bool2int(forceEntry)) != 0
}

// PlayerLeaveMonsterObserver selects the next target at GAME.EXE 004E60E0.
func (s *Server) PlayerLeaveMonsterObserver(observer *Player) {
	retargetObserverCamera_4E60E0(
		observer,
		observedCreature_4DDF30,
		s.nextObserverCreature_4E6280,
		clearCreatureObservation_4DDEF0,
		s.playerObserverFallback_4E6150,
		playerCameraUnlock_4E6040,
		togglePlayerCameraTarget_4E6060,
	)
}

func (s *Server) nextObserverCreature_4E6280(observer *server.Player) *server.Object {
	return nextObserverCreature_4E6280(
		observer,
		firstSummonedCreature_4EC3E0,
		nextSummonedCreature_4EC420,
	)
}

func (s *Server) playerObserverFallback_4E6150(observer *server.Player) *server.Object {
	return playerObserverFallback_4E6150(
		observer,
		s.Types.InitObserverGameBallType_752944,
		func() bool { return noxflags.HasGame(noxflags.GameModeFlagBall) },
		s.playerObserverFindGameBall_4E6230,
		s.Players.FirstUnit,
		s.Players.NextUnit,
		func(code uint32) *server.Player { return s.Players.ByID(int(code)) },
	)
}

func (s *Server) playerObserverFindGameBall_4E6230() *server.Object {
	return playerObserverFindGameBall_4E6230(
		s.Types.InitObserverGameBallType_752944,
		s.Types.ObserverGameBallType_752944,
		s.Objs.First,
		(*server.Object).Next,
	)
}

// clearCreatureObservation_4DDEF0 restores player control at PE32 offset 0xDDEF0.
func clearCreatureObservation_4DDEF0(playerUnit *server.Object) {
	observer := (*server.PlayerUpdateData)(playerUnit.UpdateData).Player
	if observer.StatusFlags&server.PlayerStatusObservingCreature != 0 {
		legacy.Nox_xxx_playerUnsetStatus_417530(observer, server.PlayerStatusObservingCreature)
		playerCameraUnlock_4E6040(playerUnit)
		playerUnit.Update = legacy.Get_nox_xxx_updatePlayer_4F8100()
	}
}

func encodeNewPlayerAnnouncement_4DDA90(packet []byte, player *server.Player) {
	player.EncodeNewPlayerPacket(packet[:server.NewPlayerPacketSize])
}

// GAME.EXE 004DD8DC selects stored settings when 00459D70 returns 2 for a nil options window.
func useStoredJoinSettings_459D70() bool {
	return legacy.ServerOptionsWindow_6D3D70() == nil
}

func resetImportantPlayerCounter_4E4F30(playerIndex ntype.PlayerInd) {
	*memmap.PtrUint16(0x5D4594, 1565524+2*uintptr(playerIndex)) = 0
}

var (
	_ encoding.BinaryMarshaler   = &PlayerOpts{}
	_ encoding.BinaryUnmarshaler = &PlayerOpts{}
)

type PlayerOpts struct {
	Info            server.PlayerInfo
	Screen          image.Point
	Serial          string
	WOLLoginName    string // Client acceptance payload at 0x80, read at GAME.EXE 004DD4E3.
	PrivateTeamID   int    // Client acceptance payload at 0x8A, read at GAME.EXE 004DD50F.
	PrivateTeamName string // Client acceptance payload at 0x8E, read at GAME.EXE 004DD4B3.
	JoinFlags       byte   // Client acceptance payload at 0x98. Bit 0 signals missing solo maps and bit 7 marks a Quest save (00435B3E–00435B4A).
}

func (p *PlayerOpts) UnmarshalBinary(data []byte) error {
	// TODO: MsgClientAccept
	*p = PlayerOpts{}
	if len(data) < 153 {
		return fmt.Errorf("cannot unmarshal player opts: message too short: %d < %d", len(data), 153)
	}
	if err := p.Info.UnmarshalBinary(data[:server.PlayerInfoWireSize]); err != nil {
		return err
	}
	p.Screen = image.Point{
		X: int(int32(binary.LittleEndian.Uint32(data[97:101]))),
		Y: int(int32(binary.LittleEndian.Uint32(data[101:105]))),
	}
	p.Serial = alloc.GoStringS(data[105:128])
	p.WOLLoginName = alloc.GoStringS(data[128:138])
	p.PrivateTeamID = int(int32(binary.LittleEndian.Uint32(data[138:142])))
	p.PrivateTeamName = alloc.GoString16B(data[142:152])
	p.JoinFlags = data[152]
	return nil
}

func (p *PlayerOpts) MarshalBinary() ([]byte, error) {
	// TODO: MsgClientAccept
	data := make([]byte, 153)
	if err := p.Info.MarshalBinaryTo(data[:server.PlayerInfoWireSize]); err != nil {
		return nil, err
	}
	binary.LittleEndian.PutUint32(data[97:101], uint32(p.Screen.X))
	binary.LittleEndian.PutUint32(data[101:105], uint32(p.Screen.Y))
	alloc.StrCopy(data[105:128], p.Serial)
	alloc.StrCopy(data[128:138], p.WOLLoginName)
	binary.LittleEndian.PutUint32(data[138:142], uint32(p.PrivateTeamID))
	alloc.StrCopy16B(data[142:152], p.PrivateTeamName)
	data[152] = p.JoinFlags
	return data, nil
}

func (s *Server) newPlayerFromPacket(ind ntype.PlayerInd, data []byte) int {
	var opts PlayerOpts
	if err := opts.UnmarshalBinary(data); err != nil {
		panic(err)
	}
	return s.newPlayer(ind, &opts)
}

func (s *Server) newPlayer(playerIndex ntype.PlayerInd, opts *PlayerOpts) int {
	joinFlags := opts.JoinFlags
	opts.JoinFlags &= 0x7F
	questSaveBit := joinFlags >> 7
	if playerIndex != server.HostPlayerIndex {
		if !noxflags.HasGame(noxflags.GameModeQuest) && questSaveBit == 1 {
			return 0
		}
		if noxflags.HasGame(noxflags.GameModeQuest) && questSaveBit == 0 {
			return 0
		}
	}
	settings := getServerSettings()
	s.NetList.ResetByInd(playerIndex, netlist.Kind1)
	legacy.Nox_xxx_playerResetImportantCtr_4E4F40(playerIndex)
	resetImportantPlayerCounter_4E4F30(playerIndex)

	var playerType string
	if opts.Info.IsFemale() {
		playerType = "PlayerFemale"
	} else if memmap.Uint32(0x5D4594, 1563280) != 0 {
		playerType = "Player"
	} else {
		playerType = "NewPlayer"
	}
	punit := s.NewObjectByTypeID(playerType)
	if punit == nil {
		return 0
	}
	if playerIndex != server.HostPlayerIndex {
		if settings.AccessFlags.Has(server.ServerFlags(1 << opts.Info.PlayerClass())) {
			return 0
		}
	}
	pl := s.Players.ResetInd(playerIndex)
	if !settings.DisplayModeAndFlags.Has(server.ServerLimitMaxRes) {
		pl.ViewportHalfWidth = uint16(opts.Screen.X / 2)
		pl.ViewportHalfHeight = uint16(opts.Screen.Y / 2)
	} else {
		if nox_win_width >= opts.Screen.X {
			pl.ViewportHalfWidth = uint16(opts.Screen.X / 2)
			pl.ViewportHalfHeight = uint16(opts.Screen.Y / 2)
		} else {
			pl.ViewportHalfWidth = uint16(nox_win_width / 2)
			pl.ViewportHalfHeight = uint16(nox_win_height / 2)
		}
	}
	pl.SetSerial(opts.Serial)
	pl.JoinFlags = opts.JoinFlags
	alloc.StrCopy16(pl.PrivateTeamName[:], opts.PrivateTeamName)
	pl.SetWOLLoginName(opts.WOLLoginName)
	pl.PrivateTeamID = uint32(opts.PrivateTeamID)
	if pl.PrivateTeamID != 0 {
		teamRecord := legacy.FindPrivateTeamRecord_425A70(int(pl.PrivateTeamID))
		if teamRecord == nil {
			teamRecord = legacy.CreatePrivateTeamRecord_425AD0(int(pl.PrivateTeamID), &pl.PrivateTeamName[0])
		}
		legacy.AddPrivateTeamMember_425B30(teamRecord, playerIndex)
	}
	pl.LastPacketFrame = s.Frame()
	pl.JoinPhase = server.PlayerJoinPending
	pl.StatusFlags = 0
	info := pl.Info()
	*info = opts.Info
	info.SetNameSuff("")
	pl.SetName(pl.OrigName())
	s.Players.CheckName(pl)
	pl.InitSpriteMaterialColors_461460()
	pl.PlayerUnit = punit
	pl.TreasureCount = 0
	pl.NetCodeVal = punit.NetCode
	pl.TreasureGoal = legacy.ScavengerTreasureGoal_4D1600()
	udata := punit.UpdateDataPlayer()
	h := punit.HealthData
	udata.Player = pl
	pl.ProtUnitHPCur = protectUint16(h.Cur)
	pl.ProtUnitHPMax = protectUint16(h.Max)
	pl.ProtUnitManaCur = protectUint16(udata.ManaCur)
	pl.ProtUnitManaMax = protectUint16(udata.ManaMax)
	pl.ProtUnitExperience = protectFloat32(punit.Experience)
	pl.ProtUnitMass = protectFloat32(punit.Mass)
	pl.ProtUnitBuffs = protectInt(int(punit.Buffs))
	pl.ProtPlayerClass = protectInt(int(pl.PlayerClass()))
	pl.ProtPlayerSpeedStat = protectUint32(pl.Info().SpeedStat())
	pl.ProtPlayerStrength = protectUint32(pl.Info().Strength())
	pl.ProtPlayerOrigName = protectUint32(protectWStr(pl.OrigName()))
	pl.ProtInventoryItems = protectInt(0)
	pl.ProtSpellLevels = protectInt(0)
	pl.ProtBeastGuides = protectInt(0)
	pl.ProtPlayerGold = protectInt(int(pl.GoldVal))
	pl.ProtPlayerLevel = protectInt(int(pl.Level)) // level
	pl.StatsRecordIndex = -1
	pl.DefaultItemsInitialized = 1
	if legacy.InternetGameFlag_85B7B0() != 0 {
		legacy.RequestWOLPlayerLadder_41D670(pl.WOLLoginName())
	}
	legacy.Nox_xxx_netNotifyRate_4D7F10(playerIndex)
	if noxflags.HasGame(noxflags.GameModeQuest) {
		s.PlayerGoObserver(pl, false, true)
	} else if noxflags.HasGame(noxflags.GameModeCoopTeam) {
		legacy.Nox_xxx_netReportPlayerStatus_417630(pl)
	} else if pl.Index() == server.HostPlayerIndex && noxflags.HasEngine(noxflags.EngineNoRendering) {
		s.PlayerGoObserver(pl, false, true)
	} else if noxflags.HasGame(noxflags.GameModeChat) {
		if legacy.PrivateChatTeamsEnabled_40A740() != 0 {
			if legacy.CheckMatchEntryEligibility_40AA70(pl) == 0 {
				s.PlayerGoObserver(pl, false, true)
			}
		} else if noxflags.HasGamePlay(noxflags.GameplayUseTeams) {
			legacy.AssignPlayerTeam_4DF3C0(pl)
		}
	} else if !noxflags.HasGame(noxflags.GameModeCoop) {
		s.PlayerGoObserver(pl, true, true)
	}
	s.sendJoiningPlayerState_4DDB40(punit)
	if pl.Index() == server.HostPlayerIndex {
		s.Players.SetHost(pl, punit)
	}
	var announcement [server.NewPlayerPacketBufferSize]byte
	encodeNewPlayerAnnouncement_4DDA90(announcement[:], pl)
	s.QueueUnsequencedImportantPacket_4E5420(int(playerIndex)|server.ImportantExcludeRecipient, announcement[:server.NewPlayerPacketSize], nil, 0)
	pl.JoinPhase = server.PlayerJoinPending
	if false && !noxflags.HasGame(noxflags.GameModeChat) {
		legacy.TrackStatsPlayer_425F10(pl)
	}
	s.CreateObjectAt(punit, nil, s.Map.Center())
	s.ObjectsAddPending()
	var start types.Pointf
	if noxflags.HasGame(noxflags.GameModeQuest) {
		if p, ok := s.ChooseQuestJoinSpawn_4E8210(punit); ok {
			start = p
		} else {
			start = s.nox_xxx_mapFindPlayerStart_4F7AB0(punit)
		}
	} else {
		start = s.nox_xxx_mapFindPlayerStart_4F7AB0(punit)
	}
	asObjectS(punit).SetPos(start)
	pl.ResetPolygonTracking_422140()
	if playerIndex != server.HostPlayerIndex {
		if useStoredJoinSettings_459D70() {
			storedSettings := gameSettingsRecord_416590(1)
			legacy.SendServerGUISettings_4DD9B0(1, storedSettings, pl.Index())
		} else {
			settingsSnapshot, freeSettingsSnapshot := alloc.New(server.Settings2{})
			defer freeSettingsSnapshot()
			legacy.ReadServerGUISettings_459AA0(settingsSnapshot)
			legacy.SendServerGUISettings_4DD9B0(1, settingsSnapshot, pl.Index())
		}
	}
	if noxflags.HasGame(noxflags.GameIndividualLadder | noxflags.GameClanLadder) {
		if (pl.StatusFlags & 1) == 0 {
			legacy.RememberQuestPlayerIdentity_509C30(pl)
		}
	}

	if !s.CallOnPlayerJoin(pl) {
		s.PlayerDisconnect(pl, 4) // TODO: proper disconnect reason
		return 0
	}
	s.CallOnPlayerJoinLegacy(scrPlayer{pl})

	if noxflags.HasGame(noxflags.GameModeCoop) {
		return int(punit.NetCode)
	}
	if noxflags.HasGame(noxflags.GameModeQuest) {
		legacy.Nox_game_sendQuestStage_4D6960(playerIndex)
		return int(punit.NetCode)
	}
	s.QueueUnsequencedImportantMessage(int(playerIndex), &noxnet.MsgFadeBegin{Out: 1, Menu: 1}, nil, 0)
	return int(punit.NetCode)
}

func rechargePlayerMana_4FD030(target *server.Object, amount int) uint16 {
	return noxServer.PlayerManaRecharge4FD030(target, int16(amount), func(unit *server.Object, amount int16) uint16 {
		return legacy.Nox_xxx_playerManaAdd_4EEB80(unit, int(amount))
	})
}

func (s *Server) restoreSavedPlayerStats_4D6B10(broadcast bool) {
	s.Players.RestoreStatMultipliers()
	s.CalcClassStats()
	for _, it := range s.Players.ListUnits() {
		legacy.Nox_xxx_plrReadVals_4EEDC0(it, 0)
		if broadcast {
			s.NetStatsMultiplier(it)
		}
	}
}

func resetPlayerStatMultipliers_4D6A60() {
	s := noxServer
	s.Players.ResetStatMultipliers()
	s.CalcClassStats()
	for _, it := range s.Players.ListUnits() {
		legacy.Nox_xxx_plrReadVals_4EEDC0(it, 0)
		s.NetStatsMultiplier(it)
	}
}

// startCreatureObservation_4DDE80 switches to a creature camera at PE32 offset 0xDDE80.
func startCreatureObservation_4DDE80(playerUnit, creature *server.Object) {
	entryUpdate := (*server.PlayerUpdateData)(playerUnit.UpdateData)
	if observer := entryUpdate.Player; observer.StatusFlags&server.PlayerStatusObserver != 0 {
		legacy.LeaveObserverMode_4E6AA0(observer)
	}
	// 004DDEA4 and 004DDEBC reload the record from the entry update data.
	if entryUpdate.Player.StatusFlags&server.PlayerStatusObservingCreature != 0 {
		clearCreatureObservation_4DDEF0(playerUnit)
	}
	legacy.SetPlayerStatus_4174F0(entryUpdate.Player, server.PlayerStatusObservingCreature)
	playerCameraUnlock_4E6040(playerUnit)
	togglePlayerCameraTarget_4E6060(playerUnit, creature)
	playerUnit.Update = legacy.Get_nox_xxx_updatePlayerObserver_4E62F0()
}

func (s *Server) retargetObserversWatchingObject_4E60A0(departingTarget *server.Object) {
	retargetObserversWatchingObject_4E60A0(departingTarget, s.Players.First, s.Players.Next, s.PlayerLeaveMonsterObserver)
}

func nox_xxx_playerDisconnFinish_4DE530(pli ntype.PlayerInd, disconnectReason int8) {
	s := noxServer
	legacy.ClearQuestDisconnectAfterSave_4D79A0(pli)
	setCharacterSaveTransferPending_419EB0(pli, 0)
	s.ClearPlayerFriendListState_4E80C0(pli)
	pl := s.Players.ByInd(pli)
	if pl != nil {
		if pl.PlayerUnit != nil {
			legacy.RemovePlayerVotes_506740(pl.PlayerUnit)
		}
		if pl.QuestParticipation != 0 && pl.PlayerUnit != nil && noxflags.HasGame(noxflags.GameModeQuest) {
			s.Audio.EventObj(sound.SoundQuestPlayerExitGame, pl.PlayerUnit, 0, 0)
			pl.QuestParticipation = 0
			if legacy.CountQuestPlayers_4E3CE0() == 0 {
				questMap := legacy.SelectQuestMapFile_4D0F60()
				s.nox_game_setQuestStage_4E3CD0(0)
				s.SwitchMap(questMap)
			}
			s.redistributeQuestKeys_4D7390(pl.PlayerUnit)
			s.delayedDeleteAllItems(pl.PlayerUnit)
		}
	}
	if false && !noxflags.HasGame(noxflags.GameModeChat) {
		legacy.RecordPlayerStatsDisconnect_425E90(pl, disconnectReason)
	}
	for it := s.Players.First(); it != nil; it = s.Players.Next(it) {
		u := it.PlayerUnit
		if u != nil && it != pl {
			s.Players.UnmarkMinimapObject_417300(pli, u, 3)
			s.Players.UnmarkMinimapObject_417300(it.PlayerIndex(), pl.PlayerUnit, 3)
		}
	}
	if pl.PlayerUnit != nil {
		for it := s.Objs.First(); it != nil; it = it.Next() {
			if it.Class().Has(object.ClassDoor) && it.ObjOwner == pl.PlayerUnit {
				it.ObjOwner = nil
			}
		}
	}
	s.NetXfer.CancelAll(server.XferConn{s.NetStr.ConnByPlayerInd(pli)})
	legacy.MarkWorldObjectsForPlayerSync_4DE410(pli)
	if pl != nil {
		var buf [3]byte
		buf[0] = byte(netmsg.MSG_OUTGOING_CLIENT)
		// TODO: this can be nil for some reason; should we sent this at all?
		if pl.PlayerUnit != nil {
			binary.LittleEndian.PutUint16(buf[1:], uint16(pl.PlayerUnit.NetCode))
		}
		s.QueueUnsequencedImportantPacket_4E5420(int(pli)|server.ImportantExcludeRecipient, buf[:3], nil, 0)
	}
	if int32(disconnectReason) == 4 {
		var buf [1]byte
		buf[0] = byte(netmsg.MSG_KICK_NOTIFICATION)
		s.NetStr.ConnByPlayerInd(pli).SendReliable(buf[:1])
	}
	legacy.ClearImportantPacketRecipient_4E55F0(pli)
	if pl != nil {
		if pl.PlayerUnit != nil {
			legacy.Nox_xxx_playerRemoveSpawnedStuff_4E5AD0(pl.PlayerUnit)
			if noxflags.HasGame(noxflags.GameModeQuest) {
				s.delayedDeleteAllItems(pl.PlayerUnit)
			} else {
				legacy.DropAllItems_4EDA40(pl.PlayerUnit)
			}
		}
		pl.DeathCount = 0
		pl.Score = 0
		*legacy.ImportantRecipientMaskPtr_85B404() &^= 1 << pli
		pl.JoinPhase = server.PlayerJoinPending
		legacy.Nox_xxx_playerUnsetStatus_417530(pl, 16)
	}
}

func (s *Server) delayedDeleteAllItems(u *server.Object) {
	var next *server.Object
	for it := u.FirstItem(); it != nil; it = next {
		next = it.NextItem()
		s.DelayedDelete(it)
	}
}

func (s *Server) redistributeQuestKeys_4D7390(leavingPlayer *server.Object) {
	if leavingPlayer == nil {
		return
	}
	if legacy.CountQuestPlayers_4E3CE0() == 0 {
		s.respawnInventoryClass_4EDD00(leavingPlayer, object.ClassKey)
		return
	}
	var next *server.Object
	for it := leavingPlayer.FirstItem(); it != nil; it = next {
		next = it.NextItem()
		if !it.Class().Has(object.ClassKey) {
			continue
		}
		if recipient := findQuestPlayerWithFewestKeys_4D7310(); recipient != nil {
			legacy.DetachInventoryItem_4ED0C0(leavingPlayer, it)
			legacy.PutInventoryItem_4F3070(recipient, it, 1)
			s.NetPriMsgToPlayer(recipient, "GeneralPrint:GainedKey", 0)
			s.Audio.EventObj(sound.SoundKeyPickup, recipient, 0, 0)
		}
	}
	s.respawnInventoryClass_4EDD00(leavingPlayer, object.ClassKey)
}

func (s *Server) respawnInventoryClass_4EDD00(holder *server.Object, itemClass object.Class) {
	s.S().RespawnInventoryClass4EDD00(holder, itemClass, server.RespawnInventoryClassRuntime4EDD00{
		Detach: legacy.DetachInventoryItem_4ED0C0,
		CreateAt: func(item, owner *server.Object, point types.Pointf) {
			s.CreateObjectAt(item, owner, point)
		},
	})
}

func findQuestPlayerWithFewestKeys_4D7310() *server.Object {
	s := noxServer
	var (
		found   *server.Object
		minKeys = 99999
	)
	for pl := s.Players.First(); pl != nil; pl = s.Players.Next(pl) {
		if !pl.IsActive() || pl.PlayerUnit == nil {
			continue
		}
		u := pl.PlayerUnit
		ud := u.UpdateDataPlayer()
		if ud.Player.QuestParticipation != 1 {
			continue
		}
		keyCount := 0
		for it := u.FirstItem(); it != nil; it = it.NextItem() {
			if it.Class().Has(object.ClassKey) {
				keyCount++
			}
		}
		if keyCount <= minKeys {
			minKeys = keyCount
			found = u
		}
	}
	return found
}
