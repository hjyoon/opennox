package legacy

import (
	"encoding/binary"

	"github.com/opennox/libs/noxnet/netmsg"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

// GAME.EXE 00456BB0 increments this roster join counter, and 004573B0 clears it.
const rosterTeamJoinRequestsOffset_6D3A54 = 1045696

func ResetRosterTeamJoinRequests_4573B0() {
	*memmap.PtrUint32(0x5D4594, rosterTeamJoinRequestsOffset_6D3A54) = 0
}

func requestRosterTeamJoin_419900(team *server.Team, member *server.ObjectTeam, netCode uint16) int {
	return requestRosterTeamChange(team, member, netCode, 10)
}

func requestRosterTeamTransfer_419960(team *server.Team, member *server.ObjectTeam, netCode uint16) int {
	return requestRosterTeamChange(team, member, netCode, 11)
}

func requestRosterTeamChange(team *server.Team, member *server.ObjectTeam, netCode uint16, operation byte) int {
	if team == nil || member == nil {
		return 0
	}
	if member.ID == team.ID() {
		return int(team.ID())
	}
	packet := [10]byte{byte(netmsg.MSG_TEAM_MSG), operation}
	binary.LittleEndian.PutUint32(packet[2:], uint32(team.ID()))
	binary.LittleEndian.PutUint16(packet[6:], netCode)
	return Nox_xxx_netClientSend2_4E53C0(31, packet[:], nil, 1)
}

func joinServerRosterTeam_456BB0(team *server.Team) {
	local := LocalClientPlayer_853BB0()
	if team == nil || (local != nil && (local.WeaponEquip&1 != 0 || local.StatusFlags&1 != 0)) {
		return
	}
	host := noxflags.HasGame(noxflags.GameHost)
	member := teamObjectByNetCode418C80(clientPlayerNetCode)
	if member == nil {
		return
	}
	if member.Has() {
		if !host {
			requestRosterTeamTransfer_419960(team, member, uint16(clientPlayerNetCode))
		} else {
			changeTeamMembership_4196D0(member, team, clientPlayerNetCode, 1)
			if !noxflags.HasGame(noxflags.GameModeChat) {
				if player := lookupPlayerByNetCode417040(clientPlayerNetCode); player != nil && player.PlayerUnit != nil {
					pos := GetServer().S().MapFindPlayerStart4F7AB0(player.PlayerUnit)
					unitMovePoint4E7010(player.PlayerUnit, &pos)
				}
			}
		}
	} else if host {
		createTeamAt4191D0(team.ID(), member, 1, clientPlayerNetCode, 1)
	} else {
		requestRosterTeamJoin_419900(team, member, uint16(clientPlayerNetCode))
	}
	*memmap.PtrUint32(0x5D4594, rosterTeamJoinRequestsOffset_6D3A54)++
}
