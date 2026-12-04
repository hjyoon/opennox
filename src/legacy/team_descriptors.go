package legacy

import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func teamDescriptorHeader(team *server.Team, coopTeam func() bool) (header [18]byte, size int) {
	// GAME.EXE reads these fields before checking the mode and scanning the name.
	binary.LittleEndian.PutUint32(header[6:10], uint32(team.PrivateTeamID()))
	binary.LittleEndian.PutUint32(header[2:6], uint32(team.ID()))
	header[0] = byte(netmsg.MSG_TEAM_MSG)
	binary.LittleEndian.PutUint32(header[10:14], uint32(team.Lessons))
	header[16], header[17] = byte(team.ColorInd), byte(team.NameMode())
	if coopTeam() {
		header[14] = 1
	}
	header[15] = byte(alloc.StrLen(team.NameUTF16()))
	return header, len(header) + 2*int(header[15])
}

func writeTeamDescriptor(packet []byte, header [18]byte, team *server.Team) {
	copy(packet, header[:])
	copy(packet[len(header):], unsafe.Slice((*byte)(team.C()), len(packet)-len(header)))
}

func sendTeamDescriptor4197C0(team *server.Team, recipient int32) {
	header, size := teamDescriptorHeader(team, func() bool {
		return noxflags.HasGame(noxflags.GameModeCoopTeam)
	})
	var storage [18 + 2*255]byte
	packet := storage[:size]
	writeTeamDescriptor(packet, header, team)
	Nox_xxx_netSendPacket_4E5030(int(recipient), packet, nil, 1, 1)
}
