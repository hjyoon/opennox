package legacy

import (
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/server"
)

// Deprecated: Use FinishPlayerMapLoad_4DD180.
func Nox_xxx_gameServerReadyMB_4DD180(index int) { FinishPlayerMapLoad_4DD180(int32(index)) }

const gauntletResetHiddenRankMode = 20

// resetHiddenQuestRankMode_4D9E70 sends the Quest rank reset at PE32 file offset 0xD9E70.
func resetHiddenQuestRankMode_4D9E70(recipient int) int {
	return resetHiddenQuestRankModeInWorld4D9E70(nil, recipient)
}

func resetHiddenQuestRankModeInWorld4D9E70(world *server.Server, recipient int) int {
	packet := [2]byte{byte(netmsg.MSG_GAUNTLET), gauntletResetHiddenRankMode}
	if usesSharedMapState(world) {
		return QueueImportantPacket_4E5030(recipient, packet[:], nil, 1, server.ImportantPacketUnsequenced)
	}
	return world.QueueUnsequencedImportantPacket_4E5420(recipient, packet[:], nil, 1)
}

// FinishPlayerMapLoad_4DD180 enables gameplay input and publishes the loaded
// world's state to the player. GAME.EXE PE32 file offset 0xDD180.
func FinishPlayerMapLoad_4DD180(playerIndex int32) int {
	return FinishPlayerMapLoadInServer_4DD180(GetServer(), playerIndex)
}

// FinishPlayerMapLoadInServer_4DD180 finishes the map handshake in its match.
func FinishPlayerMapLoadInServer_4DD180(outer Server, playerIndex int32) int {
	world := outer.S()
	recipientIndex := ntype.PlayerInd(playerIndex)
	player := world.Players.ByInd(recipientIndex)
	if player == nil {
		return 0
	}
	shared := usesSharedMapState(world)
	SetPlayerStatusInWorld_4174F0(world, player, server.PlayerStatusMapReady)
	if GameFlagsInWorld_40A5B0(world).Has(noxflags.GameOnline) && !GameFlagsInWorld_40A5B0(world).Has(noxflags.GameModeChat) {
		applyPlayerMapArrival_4DD1C4(world, player, recipientIndex, shared)
	}
	if player.StatusFlags&server.PlayerStatusObserver != 0 && player.PlayerUnit != nil {
		player.SetViewCenter(player.PlayerUnit.WorldPosition)
		if GameFlagsInWorld_40A5B0(world).Has(noxflags.GameModeCoopTeam) {
			LeaveObserverMode_4E6AA0(player)
		}
	}
	outer.SendWallAndDoorState_4DF1E0(int(playerIndex))
	if GameFlagsInWorld_40A5B0(world).Has(noxflags.GameModeQuest) && outer.MatchCountdownOverrideActive_40A300() {
		resetHiddenQuestRankModeInWorld4D9E70(world, int(playerIndex))
	}
	if shared && playerIndex == server.HostPlayerIndex && GameFlagsInWorld_40A5B0(world).Has(noxflags.GameModeChat) {
		showReadyChatHostSetup_4DD2A3()
	}
	if shared {
		return Nox_xxx_netStatsMultiplier_4D9C20(player.PlayerUnit)
	}
	return world.SendPlayerStatMultipliers_4D9C20(player.PlayerUnit)
}

// GAME.EXE PE32 0x0DD1C4 applies arrival protection before marking the flags.
func applyPlayerMapArrival_4DD1C4(world *server.Server, player *server.Player, recipient ntype.PlayerInd, shared bool) {
	if player.PlayerUnit != nil {
		const invulnerable, protectionSeconds = server.ENCHANT_INVULNERABLE, 5
		if shared {
			spellBuffOffExportImpl4FF5B0(player.PlayerUnit, int32(invulnerable))
			buffApplyExportImpl4FF380(player.PlayerUnit, int32(invulnerable), int16(protectionSeconds*gameFPS()), 5)
		} else {
			RemoveUnitBuffInWorld_4FF5B0(world, player.PlayerUnit, invulnerable)
			ApplyUnitBuffInWorld_4FF380(world, player.PlayerUnit, invulnerable, int(protectionSeconds*world.TickRate()), 5)
		}
	}
	for worldObject := world.Objs.First(); worldObject != nil; worldObject = worldObject.Next() {
		if worldObject.Class().Has(object.ClassFlag) {
			world.Players.MarkMinimapObject_417190(recipient, worldObject, 1)
		}
	}
}

// GAME.EXE PE32 0x0DD2A3 chooses the connection dialog, help, or server
// options in that order for the host in the Chat map.
func showReadyChatHostSetup_4DD2A3() {
	if gameSetupWindows.connectionDialog_7131E8 != nil || gameSetupWindows.help != nil {
		return
	}
	if ServerConnectionType_5D53A0() == 0 && usesInternetServerControls() {
		openGameConnectionType_49C820()
	}
	if gameSetupWindows.connectionDialog_7131E8 != nil {
		return
	}
	if Get_nox_server_sanctuaryHelp_54276() == 1 {
		showClientGameHelp()
		return
	}
	if ServerOptionsOpen_459DA0() == 0 {
		openServerOptionsWindow_457500()
	}
}
