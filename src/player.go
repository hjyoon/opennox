package opennox

import (
	"encoding"
	"encoding/binary"
	"fmt"
	"image"
	"strings"

	"github.com/opennox/libs/noxnet"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	noxplayer "github.com/opennox/libs/player"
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

func observerMatchServer(player *server.Player) *Server {
	if player != nil {
		if host := serverHostFromWorld(player.PlayerUnit.Server()); host != nil {
			return host
		}
	}
	return noxServer
}

func enterPlayerObserverMode_4E6860(player *server.Player, showJumpPrompt, forceEntry int) int {
	return observerMatchServer(player).enterObserverMode_4E6860(player, showJumpPrompt, forceEntry)
}

func leavePlayerObserverMode_4E6AA0(pl *server.Player) {
	observerMatchServer(pl).playerLeaveObserver_4E6AA0(pl)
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
	s.ImportantPackets().SendFadeBeginPlayer(int32(p.Index()), !blind, false)
}

func (s *Server) PlayerCinema(p *Player, v bool) {
	// TODO: only works for everyone for now
	s.CinemaPlayers(v)
}

// PlayerDisconnect runs the active-slot departure sequence from GAME.EXE 004DEAB0.
func (s *Server) PlayerDisconnect(player *server.Player, reason int) {
	if !player.IsActive() {
		return
	}
	s.preparePlayerDeparture_4DE530(player.PlayerIndex(), int8(reason))
	legacy.ReleaseDisconnectedPlayerInWorld_4DE7C0(s, s.ImportantPackets(), player.PlayerIndex())
	s.SendPlayerServerClose_4DEC50(player.PlayerIndex())
}

// PlayerDisconnectByIndCode4 kicks the slot at GAME.EXE 004DEB00, PE32 offset 0xDEB00.
func (s *Server) PlayerDisconnectByIndCode4(playerIndex ntype.PlayerInd) {
	if player := s.Players.ByInd(playerIndex); player != nil {
		s.PlayerDisconnect(player, server.PlayerDisconnectKicked)
	}
}

// PlayerDisconnectByInd disconnects a slot at GAME.EXE 004DEAB0, PE32 offset 0xDEAB0.
func (s *Server) PlayerDisconnectByInd(playerIndex ntype.PlayerInd, reason int8) {
	if player := s.Players.ByInd(playerIndex); player != nil {
		s.PlayerDisconnect(player, int(reason))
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
		func() bool { return legacy.GameFlagsInWorld_40A5B0(s.Server).Has(noxflags.GameModeFlagBall) },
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
		legacy.UnsetPlayerStatusInWorld_417530(playerUnit.Server(), observer, server.PlayerStatusObservingCreature)
		playerCameraUnlock_4E6040(playerUnit)
		playerUnit.SetUpdate(legacy.Get_nox_xxx_updatePlayer_4F8100())
	}
}

func encodeNewPlayerAnnouncement_4DDA90(packet []byte, player *server.Player) {
	player.EncodeNewPlayerPacket(packet[:server.NewPlayerPacketSize])
}

var (
	_ encoding.BinaryMarshaler   = &PlayerOpts{}
	_ encoding.BinaryUnmarshaler = &PlayerOpts{}
)

const (
	clientOptionsTeamNameOffset  = 0x8E
	clientOptionsJoinFlagsOffset = 0x98
	maxWestwoodSquadAbbrevBytes  = clientOptionsJoinFlagsOffset - clientOptionsTeamNameOffset - 1
)

type PlayerOpts struct {
	Info                server.PlayerInfo
	Screen              image.Point
	Serial              string
	WOLLoginName        string // Client acceptance payload at 0x80, read at GAME.EXE 004DD4E3.
	PrivateTeamID       int    // Client acceptance payload at 0x8A, read at GAME.EXE 004DD50F.
	PrivateTeamName     string // Client acceptance payload at 0x8E, read at GAME.EXE 004DD4B3.
	JoinFlags           byte   // Client acceptance payload at 0x98. Bit 0 signals missing solo maps and bit 7 marks a Quest save (00435B3E–00435B4A).
	westwoodSquadAbbrev string // GAME.EXE 00435B52 copies these bytes directly into the private team name field.
}

func (p *PlayerOpts) UnmarshalBinary(data []byte) error {
	return p.unmarshalClientOptions(data, noxplayer.InputWireOpenNox)
}

func (p *PlayerOpts) unmarshalClientOptions(data []byte, layout noxplayer.InputWireLayout) error {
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
	teamName := data[clientOptionsTeamNameOffset:clientOptionsJoinFlagsOffset]
	if layout == noxplayer.InputWireWestwood {
		p.setWestwoodSquadAbbrev(alloc.GoStringS(teamName))
	} else {
		p.PrivateTeamName = alloc.GoString16B(teamName)
	}
	p.JoinFlags = data[clientOptionsJoinFlagsOffset]
	return nil
}

func (p *PlayerOpts) setWestwoodSquadAbbrev(wire string) {
	// GAME.EXE 004DD4DE formats the narrow tag with wide %S. In the
	// game's C locale, 00405060 widens each unsigned byte to a UTF-16 unit.
	wire, _, _ = strings.Cut(wire, "\x00")
	p.westwoodSquadAbbrev = wire[:min(len(wire), maxWestwoodSquadAbbrevBytes)]
	var name [maxWestwoodSquadAbbrevBytes]rune
	for i := range len(p.westwoodSquadAbbrev) {
		name[i] = rune(p.westwoodSquadAbbrev[i])
	}
	p.PrivateTeamName = string(name[:len(p.westwoodSquadAbbrev)])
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
	teamName := data[clientOptionsTeamNameOffset:clientOptionsJoinFlagsOffset]
	if p.westwoodSquadAbbrev != "" {
		alloc.StrCopy(teamName, p.westwoodSquadAbbrev)
	} else {
		alloc.StrCopy16B(teamName, p.PrivateTeamName)
	}
	data[clientOptionsJoinFlagsOffset] = p.JoinFlags
	return data, nil
}

func (s *Server) newPlayerFromPacket(ind ntype.PlayerInd, data []byte, layout noxplayer.InputWireLayout) int {
	var opts PlayerOpts
	if err := opts.unmarshalClientOptions(data, layout); err != nil {
		gameLog.Printf("reject player options: %v", err)
		return 0
	}
	return s.createPlayerFromClientOptions_4DD320(ind, &opts)
}

// GAME.EXE 004DD310 sets this flag to select Player in place of NewPlayer.
const baseMalePlayerTypeFlagOffset_752024 = 0x752024 - 0x5D4594

func (s *Server) createPlayerFromClientOptions_4DD320(playerIndex ntype.PlayerInd, opts *PlayerOpts) int {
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
	important := s.ImportantPackets()
	important.ResetPlayerRate_4E4F40(playerIndex)
	important.ResetPlayerCounter_4E4F30(playerIndex)

	var playerType string
	if opts.Info.IsFemale() {
		playerType = "PlayerFemale"
	} else if memmap.Uint32(0x5D4594, baseMalePlayerTypeFlagOffset_752024) != 0 {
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
	pl.SetNameFromInfo()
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
	if hasWestwoodPlayerLadder() {
		legacy.RequestWOLPlayerLadder_41D670(pl.WOLLoginName())
	}
	legacy.SendPlayerRateInWorld_4D7F10(s.Server, playerIndex)
	if noxflags.HasGame(noxflags.GameModeQuest) {
		s.PlayerGoObserver(pl, false, true)
	} else if noxflags.HasGame(noxflags.GameModeCoopTeam) {
		legacy.Nox_xxx_netReportPlayerStatus_417630(pl)
	} else if pl.Index() == server.HostPlayerIndex && noxflags.HasEngine(noxflags.EngineNoRendering) {
		s.PlayerGoObserver(pl, false, true)
	} else if noxflags.HasGame(noxflags.GameModeChat) {
		if legacy.PrivateChatTeamsEnabled_40A740() != 0 {
			if legacy.CheckMatchEntryEligibilityInWorld_40AA70(s.Server, pl) == 0 {
				s.PlayerGoObserver(pl, false, true)
			}
		} else if noxflags.HasGamePlay(noxflags.GameplayUseTeams) {
			legacy.AssignPlayerTeamInWorld_4DF3C0(s.Server, pl)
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
	legacy.TrackJoiningPlayerStats_4DD84A(pl)
	s.CreateObjectAt(punit, nil, s.Map.Center())
	s.ObjectsAddPending()
	var start types.Pointf
	if noxflags.HasGame(noxflags.GameModeQuest) {
		if p, ok := s.ChooseQuestJoinSpawn_4E8210(punit); ok {
			start = p
		} else {
			start = s.findPlayerStartPosition_4F7AB0(punit)
		}
	} else {
		start = s.findPlayerStartPosition_4F7AB0(punit)
	}
	asObjectS(punit).SetPos(start)
	pl.ResetPolygonTracking_422140()
	if playerIndex != server.HostPlayerIndex {
		s.ImportantPackets().SendJoiningPlayerGUISettings_4DD8D2(s.Server, pl)
	}
	if legacy.GameFlagsInWorld_40A5B0(s.Server).Has(noxflags.GameIndividualLadder|noxflags.GameClanLadder) && pl.StatusFlags&server.PlayerStatusObserver == 0 {
		legacy.RememberQuestPlayerIdentityInWorld_509C30(s.Server, pl)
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
	s.refreshQuestPlayerStats(broadcast)
}

func (s *Server) resetPlayerStatMultipliers_4D6A60() {
	s.Players.ResetStatMultipliers()
	s.refreshQuestPlayerStats(true)
}

// 004D6AF8 and 004D6BC7 look up the next unit after refreshing and sending
// the current player's stats.
func (s *Server) refreshQuestPlayerStats(broadcast bool) {
	s.CalcClassStats()
	for unit := s.Players.FirstUnit(); unit != nil; unit = s.NextPlayerUnit4DA7F0(unit) {
		legacy.Nox_xxx_plrReadVals_4EEDC0(unit, 0)
		if broadcast {
			s.SendPlayerStatMultipliers_4D9C20(unit)
		}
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
	playerUnit.SetUpdate(legacy.Get_nox_xxx_updatePlayerObserver_4E62F0())
}

func (s *Server) retargetObserversWatchingObject_4E60A0(departingTarget *server.Object) {
	retargetObserversWatchingObject_4E60A0(departingTarget, s.Players.First, s.Players.Next, s.PlayerLeaveMonsterObserver)
}

// preparePlayerDeparture_4DE530 clears the session state and announces departure
// at GAME.EXE 004DE530, PE32 file offset 0xDE530.
func (s *Server) preparePlayerDeparture_4DE530(playerIndex ntype.PlayerInd, disconnectReason int8) {
	const minimapDisconnectReasons_4DE640 = 3
	// The application's character-save transfers use the shared player-slot words.
	if s == noxServer {
		legacy.ClearQuestDisconnectAfterSave_4D79A0(playerIndex)
		legacy.SetCharacterSaveTransferPending_419EB0(playerIndex, 0)
	}
	s.ClearPlayerFriendListState_4E80C0(playerIndex)
	departingPlayer := s.Players.ByInd(playerIndex)
	if departingPlayer != nil {
		if departingPlayer.PlayerUnit != nil {
			legacy.RemovePlayerVotes_506740(departingPlayer.PlayerUnit)
		}
		if departingPlayer.QuestParticipation != 0 && departingPlayer.PlayerUnit != nil &&
			legacy.GameFlagsInWorld_40A5B0(s.Server).Has(noxflags.GameModeQuest) {
			s.Audio.EventObj(sound.SoundQuestPlayerExitGame, departingPlayer.PlayerUnit, 0, 0)
			departingPlayer.QuestParticipation = 0
			if legacy.CountQuestPlayersInWorld_4E3CE0(s.Server) == 0 && s == noxServer {
				questMap := legacy.SelectQuestMapFile_4D0F60()
				s.nox_game_setQuestStage_4E3CD0(0)
				s.SwitchMap(questMap)
			}
			s.redistributeQuestKeys_4D7390(departingPlayer.PlayerUnit)
			s.deletePlayerInventory_4DE790(departingPlayer.PlayerUnit)
		}
	}
	// GAME.EXE 004DE5FA–004DE61B updates the application's Westwood match record.
	if s == noxServer && legacy.ConnectionMode_43AF70() == 1 && !noxflags.HasGame(noxflags.GameModeChat) {
		legacy.RecordPlayerStatsDisconnect_425E90(departingPlayer, disconnectReason)
	}
	if departingPlayer != nil {
		for peer := s.Players.First(); peer != nil; peer = s.Players.Next(peer) {
			if peer.PlayerUnit != nil && peer != departingPlayer {
				s.Players.UnmarkMinimapObject_417300(playerIndex, peer.PlayerUnit, minimapDisconnectReasons_4DE640)
				s.Players.UnmarkMinimapObject_417300(peer.PlayerIndex(), departingPlayer.PlayerUnit, minimapDisconnectReasons_4DE640)
			}
		}
		if departingPlayer.PlayerUnit != nil {
			for worldObject := s.Objs.First(); worldObject != nil; worldObject = worldObject.Next() {
				if worldObject.Class().Has(object.ClassDoor) && worldObject.ObjOwner == departingPlayer.PlayerUnit {
					worldObject.ObjOwner = nil
				}
			}
		}
	}
	s.NetXfer.CancelAll(server.XferConn{Conn: s.NetStr.ConnByPlayerInd(playerIndex)})
	s.MapSend.ReleasePlayerTransfer(playerIndex)
	s.Server.MarkWorldObjectsForPlayerSync_4DE410(playerIndex)
	if departingPlayer != nil {
		packet := [3]byte{byte(netmsg.MSG_OUTGOING_CLIENT)}
		if departingPlayer.PlayerUnit != nil {
			binary.LittleEndian.PutUint16(packet[1:], uint16(departingPlayer.PlayerUnit.NetCode))
		}
		s.QueueUnsequencedImportantPacket_4E5420(int(playerIndex)|server.ImportantExcludeRecipient, packet[:], nil, 0)
	}
	if disconnectReason == server.PlayerDisconnectKicked {
		packet := [1]byte{byte(netmsg.MSG_KICK_NOTIFICATION)}
		s.NetStr.ConnByPlayerInd(playerIndex).SendReliable(packet[:])
	}
	important := s.ImportantPackets()
	important.ClearRecipient_4E55F0(playerIndex)
	if departingPlayer != nil {
		if departingPlayer.PlayerUnit != nil {
			legacy.Nox_xxx_playerRemoveSpawnedStuff_4E5AD0(departingPlayer.PlayerUnit)
			if legacy.GameFlagsInWorld_40A5B0(s.Server).Has(noxflags.GameModeQuest) {
				s.deletePlayerInventory_4DE790(departingPlayer.PlayerUnit)
			} else {
				legacy.DropAllItems_4EDA40(departingPlayer.PlayerUnit)
			}
		}
		departingPlayer.DeathCount = 0
		departingPlayer.Score = 0
		important.SetRecipientMask_85B404(important.RecipientMask_85B404() &^ (uint32(1) << playerIndex))
		departingPlayer.JoinPhase = server.PlayerJoinPending
		legacy.Nox_xxx_playerUnsetStatus_417530(departingPlayer, server.PlayerStatusMapReady)
	}
}

// deletePlayerInventory_4DE790 queues each item for deletion at PE32 offset 0xDE790.
func (s *Server) deletePlayerInventory_4DE790(owner *server.Object) {
	for item := owner.FirstItem(); item != nil; {
		nextItem := item.NextItem()
		s.DelayedDelete(item)
		item = nextItem
	}
}

func (s *Server) redistributeQuestKeys_4D7390(leavingPlayer *server.Object) {
	if leavingPlayer == nil {
		return
	}
	if legacy.CountQuestPlayersInWorld_4E3CE0(s.Server) == 0 {
		s.respawnInventoryClass_4EDD00(leavingPlayer, object.ClassKey)
		return
	}
	var next *server.Object
	for it := leavingPlayer.FirstItem(); it != nil; it = next {
		next = it.NextItem()
		if !it.Class().Has(object.ClassKey) {
			continue
		}
		if recipient := s.findQuestPlayerWithFewestKeys_4D7310(); recipient != nil {
			legacy.DetachInventoryItemInWorld_4ED0C0(s.Server, leavingPlayer, it)
			legacy.PutInventoryItemInWorld_4F3070(s.Server, recipient, it, 1)
			s.NetPriMsgToPlayer(recipient, "GeneralPrint:GainedKey", 0)
			s.Audio.EventObj(sound.SoundKeyPickup, recipient, 0, 0)
		}
	}
	s.respawnInventoryClass_4EDD00(leavingPlayer, object.ClassKey)
}

func (s *Server) respawnInventoryClass_4EDD00(holder *server.Object, itemClass object.Class) {
	s.S().RespawnInventoryClass4EDD00(holder, itemClass, server.RespawnInventoryClassRuntime4EDD00{
		Detach: func(holder, item *server.Object) {
			legacy.DetachInventoryItemInWorld_4ED0C0(s.Server, holder, item)
		},
		CreateAt: func(item, owner *server.Object, point types.Pointf) {
			s.CreateObjectAt(item, owner, point)
		},
	})
}

func (s *Server) findQuestPlayerWithFewestKeys_4D7310() *server.Object {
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
