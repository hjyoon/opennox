package legacy

import (
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/server"
)

func Nox_xxx_gameServerReadyMB_4DD180(index int) { gameServerReady4DD180(int32(index)) }

func sendGauntletReady4D9E70(recipient int) int {
	packet := [2]byte{byte(netmsg.MSG_GAUNTLET), 20}
	return Nox_xxx_netSendPacket_4E5030(recipient, packet[:], nil, 1, 0)
}

func gameServerReady4DD180(index int32) int {
	outer := GetServer()
	world := outer.S()
	player := world.Players.ByInd(ntype.PlayerInd(index))
	if player == nil {
		return 0
	}
	world.NeedPlayerStatus4174F0(player, server.PlayerStatusMapReady)
	if noxflags.HasGame(noxflags.GameOnline) && !noxflags.HasGame(noxflags.GameModeChat) {
		if player.PlayerUnit != nil {
			const invulnerable = int32(server.ENCHANT_INVULNERABLE)
			spellBuffOffExportImpl4FF5B0(player.PlayerUnit, invulnerable)
			buffApplyExportImpl4FF380(player.PlayerUnit, invulnerable, int16(5*int(uint16(gameFPS()))), 5)
		}
		for obj := world.Objs.First(); obj != nil; obj = obj.Next() {
			if obj.Class().Has(object.ClassFlag) {
				world.Players.MarkMinimapObject_417190(ntype.PlayerInd(index), obj, 1)
			}
		}
	}
	if player.StatusFlags&1 != 0 && player.PlayerUnit != nil {
		player.SetViewCenter(player.PlayerUnit.WorldPosition)
		if noxflags.HasGame(noxflags.GameModeCoopTeam) {
			LeaveObserverMode_4E6AA0(player)
		}
	}
	outer.SendWallAndDoorState_4DF1E0(int(index))
	if noxflags.HasGame(noxflags.GameModeQuest) && outer.MatchCountdownOverrideActive_40A300() {
		sendGauntletReady4D9E70(int(index))
	}
	if index == server.HostPlayerIndex && noxflags.HasGame(noxflags.GameModeChat) {
		if gameSetupWindows.connection == nil && gameSetupWindows.help == nil {
			if ServerConnectionType_5D53A0() == 0 && usesInternetServerControls() {
				openGameConnectionType()
			}
			if gameSetupWindows.connection == nil {
				if Get_nox_server_sanctuaryHelp_54276() == 1 {
					showClientGameHelp()
				} else if ServerOptionsOpen_459DA0() == 0 {
					openServerOptionsWindow_457500()
				}
			}
		}
	}
	return Nox_xxx_netStatsMultiplier_4D9C20(player.PlayerUnit)
}
