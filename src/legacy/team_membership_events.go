package legacy

import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func sendTeamMembershipPacket(packet []byte) {
	Nox_xxx_netSendPacket_4E5030(159, packet, nil, 1, 1)
}

func teamObjectByNetCode418C80(code uint32) *server.ObjectTeam {
	if noxflags.HasGame(noxflags.GameHost) {
		if object := GetServer().S().ObjectFromNetCode4ECCB0(code); object != nil {
			return &object.TeamVal
		}
	} else if drawable := GetClient().Cli().Objs.ByNetCodeDynamic(int(int32(code))); drawable != nil {
		return &drawable.TeamVal
	}
	return nil
}

func countTeamPlayers418BC0(world *server.Server, team *server.Team) int {
	count := 0
	for player := world.Players.First(); player != nil; player = world.Players.Next(player) {
		member := teamObjectByNetCode418C80(uint32(player.NetCode()))
		if world.Teams.ContainsObject(member, team.ID()) {
			count++
		}
	}
	return count
}

func Sub_418D80(team *server.Team) {
	if team == nil {
		return
	}
	world := GetServer().S()
	if countTeamPlayers418BC0(world, team) == 0 {
		return
	}
	if noxflags.HasGame(noxflags.GameHost) {
		packet := [6]byte{byte(netmsg.MSG_TEAM_MSG), 5}
		binary.LittleEndian.PutUint32(packet[2:], uint32(team.ID()))
		sendTeamMembershipPacket(packet[:])
	}
	for player := world.Players.First(); player != nil; player = world.Players.Next(player) {
		member := teamObjectByNetCode418C80(player.NetCodeVal)
		if member != nil && member.ID == team.ID() {
			updateTeamRoster(player.NetCodeVal, 0)
			Sub_418E40(team, member)
		}
	}
}

func Sub_418E40(team *server.Team, member *server.ObjectTeam) {
	if team == nil || member == nil {
		return
	}
	world := GetServer().S()
	if !world.Teams.ContainsObject(member, team.ID()) {
		return
	}
	world.Teams.DetachObject(member)
	for unit := world.Players.FirstUnit(); unit != nil; unit = world.NextPlayerUnit4DA7F0(unit) {
		if &unit.TeamVal != member {
			continue
		}
		if player := lookupPlayerByNetCode417040(unit.NetCode); player != nil {
			Nox_xxx_netSendPacket_4E5030(int(player.PlayerInd), []byte{54}, nil, 1, 1)
			world.RebuildObjectPlayerMasks4E8110(int32(player.PlayerInd))
		}
		world.Nox_xxx_monsterMarkUpdate_4E8020(unit)
		for owned := unit.FirstOwned(); owned != nil; owned = owned.NextOwned() {
			if owned.ObjClass&(object.ClassMonster|object.ClassPlayer) != 0 {
				world.Nox_xxx_monsterMarkUpdate_4E8020(owned)
			}
		}
		break
	}
}

func Nox_xxx_netChangeTeamMb_419570(member *server.ObjectTeam, code uint32) {
	if member == nil {
		return
	}
	world := GetServer().S()
	team := world.Teams.ByID(member.ID)
	if team == nil || !world.Teams.ContainsObject(member, member.ID) {
		return
	}
	if noxflags.HasGame(noxflags.GameHost) && noxflags.HasGame(noxflags.GameOnline) {
		lookupPlayerByNetCode417040(code)
		updateTeamRoster(code, 0)
		packet := [6]byte{byte(netmsg.MSG_TEAM_MSG), 2}
		binary.LittleEndian.PutUint32(packet[2:], code)
		sendTeamMembershipPacket(packet[:])
	}
	Sub_418E40(team, member)
	if (sub40A740Native() != 0 || noxflags.HasGame(noxflags.GameFlag16)) && countTeamPlayers418BC0(world, team) == 0 {
		if noxflags.HasGame(noxflags.GameModeCTF|noxflags.GameModeFlagBall) ||
			(noxflags.HasGame(noxflags.GameModeKOTR) && noxflags.HasGamePlay(noxflags.GameplayFlag4)) {
			team.SetPrivateTeamID(0)
			team.SetNameUTF16((*uint16)(memmap.PtrOff(0x5D4594, 527664)), 0)
		} else {
			GetServer().TeamRemove(team, true)
		}
	}
}

func Sub_4196D0(member, team unsafe.Pointer, code, flags int) {
	changeTeam4196D0((*server.ObjectTeam)(member), (*server.Team)(team), uint32(code), int32(flags))
}

func changeTeam4196D0(member *server.ObjectTeam, team *server.Team, code uint32, flags int32) int32 {
	if member == nil || team == nil {
		return 0
	}
	world := GetServer().S()
	if !world.Teams.ContainsObject(member, member.ID) {
		return 0
	}
	lookupPlayerByNetCode417040(code)
	if noxflags.HasGame(noxflags.GameHost) && noxflags.HasGame(noxflags.GameOnline) {
		packet := [10]byte{byte(netmsg.MSG_TEAM_MSG), 3}
		binary.LittleEndian.PutUint32(packet[2:], uint32(team.ID()))
		binary.LittleEndian.PutUint16(packet[6:], uint16(code))
		sendTeamMembershipPacket(packet[:])
		updateTeamRoster(code, team.ID())
	}
	previous := world.Teams.ByID(member.ID)
	if previous == nil {
		return 0
	}
	previous.DecrementMemberCount()
	Sub_418E40(previous, member)
	createTeamAt4191D0(team.ID(), member, 0, code, flags)
	if code == clientPlayerNetCode {
		selectTeamHUD(team.ID())
	}
	return 1
}

func setTeamLessons(team *server.Team, lessons int32) {
	if team == nil {
		return
	}
	team.Lessons = lessons
	if noxflags.HasGame(noxflags.GameHost) {
		packet := [10]byte{byte(netmsg.MSG_TEAM_MSG), 8}
		binary.LittleEndian.PutUint32(packet[2:], uint32(team.IDVal))
		binary.LittleEndian.PutUint32(packet[6:], uint32(lessons))
		sendTeamMembershipPacket(packet[:])
	}
}
