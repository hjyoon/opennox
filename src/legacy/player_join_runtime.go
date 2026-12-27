package legacy

import (
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/netalias"
	"github.com/opennox/opennox/v1/server"
)

func Nox_xxx_netPlayerIncomingServ_4DDF60(index int) {
	importantQueue.ReceiveIncomingPlayer_4DDF60(GetServer().S(), index, SendMOTDToPlayer_4DD140)
}

func (q *ImportantPacketQueue) ReceiveIncomingPlayer_4DDF60(world *server.Server, index int, sendMOTD func(ntype.PlayerInd)) {
	playerIndex := int32(index)
	q.receiveIncomingPlayer4DDF60(world, playerIndex, sendMOTD)
	if player := world.Players.ByInd(ntype.PlayerInd(playerIndex)); player != nil {
		// PlayerInit creates the default items and sets this marker. The
		// OpenNox session entry clears it again after announcing the join.
		player.DefaultItemsInitialized = 0
	}
}

func receiveIncomingPlayer4DDF60(index int32) int32 {
	return importantQueue.receiveIncomingPlayer4DDF60(GetServer().S(), index, SendMOTDToPlayer_4DD140)
}

func (q *ImportantPacketQueue) receiveIncomingPlayer4DDF60(world *server.Server, index int32, sendMOTD func(ntype.PlayerInd)) int32 {
	player := world.Players.ByInd(ntype.PlayerInd(index))
	if player == nil {
		panic("incoming player has no active slot")
	}
	if GameFlagsInWorld_40A5B0(world).Has(noxflags.GameModeQuest) {
		if index != server.HostPlayerIndex && player.PlayerUnit != nil {
			playerIncomingQuest4DDF60(player.PlayerUnit)
		}
		q.SendQuestStartNotice_4D9CF0(index)
		if player.PlayerUnit != nil {
			resetQuestPlayerStatsInWorld_4D6000(world, player.PlayerUnit)
		}
	}
	clear(player.ObjectAliases[:]) // GAME.EXE 004DDFCD resets the joining player's table.
	unit := player.PlayerUnit
	q.SetRecipientMask_85B404(q.RecipientMask_85B404() | (uint32(1) << (uint32(index) & 31)))
	position := unit.WorldPosition
	q.sendExistingPlayerRoster_4DE300(world, index)
	initializeIncomingPlayer4DDF60(world, player, position, unit.CallInit)

	if Get_nox_server_sendMotd_108752() != 0 && GameFlagsInWorld_40A5B0(world).Has(noxflags.GameOnline) &&
		!GameFlagsInWorld_40A5B0(world).Has(noxflags.GameModeQuest) {
		sendMOTD(ntype.PlayerInd(index))
	}
	for peer := world.Players.First(); peer != nil; peer = world.Players.Next(peer) {
		if peer.PlayerUnit == nil || peer == player {
			continue
		}
		world.Players.MarkMinimapObject_417190(ntype.PlayerInd(index), peer.PlayerUnit, 1)
		world.Players.MarkMinimapObject_417190(peer.PlayerIndex(), player.PlayerUnit, 1)
		if q.world == nil {
			netSendSimpleObjectCall4DF360(int32(peer.Index()), player.PlayerUnit)
		} else {
			world.NetSendSimpleObject4DF360(int32(peer.Index()), player.PlayerUnit, server.X87TruncateSignedDWORD419A70)
		}
		if GameFlagsInWorld_40A5B0(world).Has(noxflags.GameModeQuest) {
			world.NetSendTeamHealth4D8670(peer.Index(), player.PlayerUnit)
			world.NetSendTeamHealth4D8670(int(index), peer.PlayerUnit)
		}
	}
	revealWorldJoinMinimapObjectives_4DE380(world, index)
	q.sendJoiningPlayerTeamRoster_4DF2E0(world, index)
	if GameFlagsInWorld_40A5B0(world).Has(noxflags.GameModeElimination) && CheckMatchEntryEligibilityInWorld_40AA70(world, player) == 0 {
		SetPlayerStatusInWorld_4174F0(world, player, server.PlayerStatusRoundEntryRestricted)
	}
	refreshWOLRulesAfterPlayerChange_4DE141(world)
	world.RebuildPlayerFriendListState_4E8110(index)
	q.sendJoiningPlayerObjectiveStatus_4DE15F(world, index)
	q.sendJoinPlayerStatuses_4175C0(world, player)
	if ServerSettingFlagEnabledInWorld_409F40(world, ServerRuleCamperAlarm) != 0 {
		world.SendIncomingCampingMarkers4DE270(player)
	}
	if GameFlagsInWorld_40A5B0(world).Has(noxflags.GameModeQuest) {
		for peer := world.Players.FirstUnit(); peer != nil; peer = world.NextPlayerUnit4DA7F0(peer) {
			if peer.UpdateDataPlayer().Player.QuestParticipation == 1 {
				world.QuestNotifyPlayer4D9D20(int(index), peer)
			}
		}
	}
	if GameFlagsInWorld_40A5B0(world).Has(noxflags.GameModeQuest) {
		markQuestPlayerStateInWorld4D7A60(world, int(index))
	}
	return int32(unit.NetCode)
}

func initializeIncomingPlayer4DDF60(world *server.Server, player *server.Player, position types.Pointf, initialize func()) {
	player.DefaultItemsInitialized = 0
	initialize()
	player.JoinPhase = server.PlayerJoinReady
	if !GameFlagsInWorld_40A5B0(world).Has(noxflags.GameModeCoopTeam) {
		player.SetViewCenter(position)
	}
}

// GAME.EXE 004DE15F (PE32 file offset 0xDE15F) sends the current objectives to the joining player.
func (q *ImportantPacketQueue) sendJoiningPlayerObjectiveStatus_4DE15F(world *server.Server, recipient int32) {
	game := GameFlagsInWorld_40A5B0(world)
	if game.Has(noxflags.GameModeFlagBall) {
		ball := gameBallStatusRecordInWorld_4E8310(world)
		q.sendGameBallStatus_4D95F0(recipient, ball.State, ball.CarrierNetCode)
	} else if game.Has(noxflags.GameModeCTF) {
		for team := world.Teams.First(); team != nil; team = world.Teams.Next(team) {
			flag := teamFlagStatusRecordInWorld_4E8320(world, uint8(team.ID()))
			q.sendTeamFlagStatus_4D95A0(recipient, flag.TeamID, flag.State, flag.FlagMaterialIndex, flag.CarrierNetCode)
		}
	}
}

// playerIncomingQuest4DDF60 owns the pending-load field at the native update
// layout. GAME.EXE writes PE32 +552 before the incoming Quest callbacks; that
// offset is inside ReportedQuestExtraLives after native pointers widen the structure.
func playerIncomingQuest4DDF60(unit *server.Object) {
	(*server.PlayerUpdateData)(unit.UpdateData).QuestSavePending = 1
}

func aliasTable57B920(data unsafe.Pointer) netalias.Table {
	return unsafe.Slice((*byte)(data), netalias.TableSize)
}

func ClearObjectAliasTable_57B920(data unsafe.Pointer) { clear(aliasTable57B920(data)) }

// ReportJoinInventoryAppearances_4DDE10 walks the inventory at PE32 file offset 0xDDE10.
func ReportJoinInventoryAppearances_4DDE10(recipient int, inventoryOwner *server.Player) {
	importantQueue.reportJoinInventoryAppearances_4DDE10(recipient, inventoryOwner)
}

func (q *ImportantPacketQueue) reportJoinInventoryAppearances_4DDE10(recipient int, inventoryOwner *server.Player) {
	unit := inventoryOwner.PlayerUnit // PE32 Player +0x808, read at 004DDE15.
	if unit == nil {
		return
	}
	var flagTypeID legacyUint32
	if q.world == nil {
		flagTypeID = legacyWords.joinInventoryFlagTypeID_752020
		if flagTypeID == 0 {
			flagTypeID = legacyUint32(GetServer().S().Types.IndByID("Flag"))
			legacyWords.joinInventoryFlagTypeID_752020 = flagTypeID
		}
	} else {
		flagTypeID = legacyUint32(q.world.Types.IndByID("Flag"))
	}
	for inventoryItem := unit.InvFirstItem; inventoryItem != nil; inventoryItem = inventoryItem.InvNextItem {
		if inventoryItem.Class().Has(object.ClassInfoBook) || legacyUint32(inventoryItem.TypeInd) == flagTypeID {
			q.reportEquipmentAppearance_4D82F0(int32(recipient), inventoryItem)
		}
	}
}

// GAME.EXE 004DE300 (PE32 file offset 0xDE300) sends each roster entry and its inventory appearances.
func sendExistingPlayerRoster_4DE300(recipient int32) {
	importantQueue.sendExistingPlayerRoster_4DE300(GetServer().S(), recipient)
}

func (q *ImportantPacketQueue) sendExistingPlayerRoster_4DE300(world *server.Server, recipient int32) {
	players := &world.Players
	var announcement [server.NewPlayerPacketBufferSize]byte
	for player := players.First(); player != nil; player = players.Next(player) {
		playerIndex := int(player.PlayerInd)
		if playerIndex == int(recipient) || (playerIndex == server.HostPlayerIndex && noxflags.HasEngine(noxflags.EngineNoRendering)) {
			continue
		}
		player.EncodeNewPlayerPacket(announcement[:])
		q.enqueueImportantPacket_4E5030(recipient, announcement[:server.NewPlayerPacketSize], nil, 0, server.ImportantPacketSequenced)
		q.reportJoinInventoryAppearances_4DDE10(int(recipient), player)
	}
}

const (
	joinObjectiveGameBallTypeIDOffset_752028 = 0x752028 - 0x5D4594 // Cached at 004DE396.
	joinObjectiveCrownTypeIDOffset_75201C    = 0x75201C - 0x5D4594 // Cached at 004DE3B1.
	joinObjectiveMinimapReason_4DE3E5        = 1
)

// GAME.EXE 004DE380 (PE32 file offset 0xDE380) reveals active objective objects to the joining player.
func revealJoinMinimapObjectives_4DE380(recipient int32) {
	revealWorldJoinMinimapObjectives_4DE380(GetServer().S(), recipient)
}

func revealWorldJoinMinimapObjectives_4DE380(world *server.Server, recipient int32) {
	var gameBallType, crownType uint32
	gameBallTypeID, crownTypeID := &gameBallType, &crownType
	if usesSharedMapState(world) {
		gameBallTypeID = memmap.PtrUint32(0x5D4594, joinObjectiveGameBallTypeIDOffset_752028)
		crownTypeID = memmap.PtrUint32(0x5D4594, joinObjectiveCrownTypeIDOffset_75201C)
	}
	if *gameBallTypeID == 0 {
		*gameBallTypeID = uint32(world.Types.IndByID("GameBall"))
	}
	if *crownTypeID == 0 {
		*crownTypeID = uint32(world.Types.IndByID("Crown"))
	}
	for mapObject := world.Objs.First(); mapObject != nil; mapObject = mapObject.Next() {
		typeID := uint32(mapObject.TypeInd)
		if mapObject.Flags().Has(object.FlagActive) && (typeID == *gameBallTypeID || typeID == *crownTypeID) {
			world.Players.MarkMinimapObject_417190(ntype.PlayerInd(recipient), mapObject, joinObjectiveMinimapReason_4DE3E5)
		}
	}
}

func sendTeamMemberAnnouncement_4198A0(world *server.Server, member *server.ObjectTeam, recipient int32, objectNetCode uint32) {
	importantQueue.sendTeamMemberAnnouncement_4198A0(world, member, recipient, objectNetCode)
}

func (q *ImportantPacketQueue) sendTeamMemberAnnouncement_4198A0(world *server.Server, member *server.ObjectTeam, recipient int32, objectNetCode uint32) {
	if unit := world.ObjectFromNetCode4ECCB0(objectNetCode); unit != nil {
		packet := encodeTeamMemberAnnouncement_4198A0(member.ID, uint16(objectNetCode), unit.TypeInd)
		q.enqueueImportantPacket_4E5030(recipient, packet[:], nil, 1, server.ImportantPacketSequenced)
	}
}

// GAME.EXE 004DF2E0 (PE32 file offset 0xDF2E0) sends each active team followed by its player members.
func sendJoiningPlayerTeamRoster_4DF2E0(recipient int32) {
	if recipient != server.HostPlayerIndex {
		importantQueue.sendJoiningPlayerTeamRoster_4DF2E0(GetServer().S(), recipient)
	}
}

func (q *ImportantPacketQueue) sendJoiningPlayerTeamRoster_4DF2E0(world *server.Server, recipient int32) {
	if recipient == server.HostPlayerIndex {
		return
	}
	for team := world.Teams.First(); team != nil; team = world.Teams.Next(team) {
		q.sendTeamDescriptor_4197C0(team, recipient)
		for playerUnit := world.Players.FirstUnit(); playerUnit != nil; playerUnit = world.NextPlayerUnit4DA7F0(playerUnit) {
			if world.Teams.ContainsObject(&playerUnit.TeamVal, team.ID()) {
				q.sendTeamMemberAnnouncement_4198A0(world, &playerUnit.TeamVal, recipient, playerUnit.NetCode)
			}
		}
	}
}
func sendTeamFlagStatus_4D95A0(recipient int32, teamID, flagState, flagMaterialIndex uint8, carrierNetCode uint16) int32 {
	return importantQueue.sendTeamFlagStatus_4D95A0(recipient, teamID, flagState, flagMaterialIndex, carrierNetCode)
}

func (q *ImportantPacketQueue) sendTeamFlagStatus_4D95A0(recipient int32, teamID, flagState, flagMaterialIndex uint8, carrierNetCode uint16) int32 {
	packet := server.EncodeTeamFlagStatusPacket_4D95A0(teamID, flagState, flagMaterialIndex, carrierNetCode)
	return q.enqueueImportantPacket_4E5030(recipient, packet[:], nil, 1, server.ImportantPacketSequenced)
}

func sendGameBallStatus_4D95F0(recipient int32, ballState uint8, carrierNetCode uint16) int32 {
	return importantQueue.sendGameBallStatus_4D95F0(recipient, ballState, carrierNetCode)
}

func (q *ImportantPacketQueue) sendGameBallStatus_4D95F0(recipient int32, ballState uint8, carrierNetCode uint16) int32 {
	packet := server.EncodeGameBallStatusPacket_4D95F0(ballState, carrierNetCode)
	return q.enqueueImportantPacket_4E5030(recipient, packet[:], nil, 1, server.ImportantPacketSequenced)
}

var netSendSimpleObjectCall4DF360 = func(recipient int32, obj *server.Object) int32 {
	return GetServer().S().NetSendSimpleObject4DF360(recipient, obj, server.X87TruncateSignedDWORD419A70)
}

func Nox_xxx_netSendSimpleObject2_4DF360(pli int, obj *server.Object) {
	netSendSimpleObjectCall4DF360(int32(pli), obj)
}
