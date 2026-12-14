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
	packet := [2]byte{byte(netmsg.MSG_GAUNTLET), gauntletResetHiddenRankMode}
	return Nox_xxx_netSendPacket_4E5030(recipient, packet[:], nil, 1, 0)
}

// FinishPlayerMapLoad_4DD180 enables gameplay input and publishes the loaded
// world's state to the player. GAME.EXE PE32 file offset 0xDD180.
func FinishPlayerMapLoad_4DD180(playerIndex int32) int {
	outer := GetServer()
	world := outer.S()
	recipientIndex := ntype.PlayerInd(playerIndex)
	player := world.Players.ByInd(recipientIndex)
	if player == nil {
		return 0
	}
	world.NeedPlayerStatus4174F0(player, server.PlayerStatusMapReady)
	if noxflags.HasGame(noxflags.GameOnline) && !noxflags.HasGame(noxflags.GameModeChat) {
		applyPlayerMapArrival_4DD1C4(world, player, recipientIndex)
	}
	if player.StatusFlags&server.PlayerStatusObserver != 0 && player.PlayerUnit != nil {
		player.SetViewCenter(player.PlayerUnit.WorldPosition)
		if noxflags.HasGame(noxflags.GameModeCoopTeam) {
			LeaveObserverMode_4E6AA0(player)
		}
	}
	outer.SendWallAndDoorState_4DF1E0(int(playerIndex))
	if noxflags.HasGame(noxflags.GameModeQuest) && outer.MatchCountdownOverrideActive_40A300() {
		resetHiddenQuestRankMode_4D9E70(int(playerIndex))
	}
	if playerIndex == server.HostPlayerIndex && noxflags.HasGame(noxflags.GameModeChat) {
		showReadyChatHostSetup_4DD2A3()
	}
	return Nox_xxx_netStatsMultiplier_4D9C20(player.PlayerUnit)
}

// GAME.EXE PE32 0x0DD1C4 applies arrival protection before marking the flags.
func applyPlayerMapArrival_4DD1C4(world *server.Server, player *server.Player, recipient ntype.PlayerInd) {
	if player.PlayerUnit != nil {
		const invulnerable = int32(server.ENCHANT_INVULNERABLE)
		spellBuffOffExportImpl4FF5B0(player.PlayerUnit, invulnerable)
		const arrivalProtectionSeconds = 5
		arrivalProtectionFrames := int16(arrivalProtectionSeconds * gameFPS())
		buffApplyExportImpl4FF380(player.PlayerUnit, invulnerable, arrivalProtectionFrames, 5)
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
