package legacy

import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

func formatServerRosterTeamName(line, name *uint16, team *server.Team, settings *server.GameSettingsRecord) {
	copyLegacyWide(line, name)
	const objectives = noxflags.GameModeCTF | noxflags.GameModeFlagBall
	if (noxflags.HasGame(objectives) || (settings != nil && noxflags.GameFlag(settings.GameFlags).Has(objectives))) && team.ID() < 3 {
		key := "RedFlag"
		if team.ID() != 1 {
			key = "BlueFlag"
		}
		appendLegacyWide(line, loadLocalizedString(key, serverPlayersStringsFile))
	}
}

func updateServerRosterTeamName_457010(team *server.Team, name *uint16) int32 {
	root := serverWindows.players
	if root == nil || team == nil || name == nil {
		return 0
	}
	for node := accessListNativeNext416720(&serverRoster.teams); node != nil; node = accessListNativeNext416720(node) {
		if entry := (*serverRosterTeamEntry)(unsafe.Pointer(node)); entry.teamID == uint32(team.ID()) {
			copyLegacyWide(&entry.teamName[0], name)
			break
		}
	}
	settings := (*server.GameSettingsRecord)(activeGameSettingsRecord_4165B0())
	teams := serverOptionChild(root, serverRosterTeamListID)
	if teams == nil {
		return 0
	}
	selected := int32(ownedServerWindowEvent(teams, 16404, 0, 0))
	if selected < 0 {
		return 0
	}
	var line [56]uint16
	formatServerRosterTeamName(&line[0], name, team, settings)
	row := uintptr(selected)
	ownedServerWindowEvent(teams, 16398, row, 0)
	ownedServerWindowEvent(teams, 16402, row, 0)
	ownedServerWindowText(teams, 16397, unsafe.Pointer(&line[0]), uintptr(serverRosterTeamColor_457120(team)))
	return int32(ownedServerWindowEvent(teams, 16403, row, 0))
}

func renameServerRosterTeam_418CD0(team *server.Team, name *uint16) {
	if team == nil || name == nil {
		return
	}
	updateServerRosterTeamName_457010(team, name)
	team.SetNameMode(0)
	var units [22]uint16
	n := 0
	for ; n < len(units)-1; n++ {
		value := *(*uint16)(unsafe.Add(unsafe.Pointer(name), uintptr(2*n)))
		if value == 0 {
			break
		}
		units[n] = value
	}
	if noxflags.HasGame(noxflags.GameHost) {
		packet := [46]byte{byte(netmsg.MSG_TEAM_MSG), 4}
		binary.LittleEndian.PutUint32(packet[2:], uint32(team.ID()))
		for i, unit := range units[:min(n, (len(packet)-6)/2)] {
			binary.LittleEndian.PutUint16(packet[6+2*i:], unit)
		}
		sendTeamMembershipPacket(packet[:])
	}
	copy(unsafe.Slice(team.NameUTF16(), len(units)), units[:n+1])
}
