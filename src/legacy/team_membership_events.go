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

func sendTeamPlayerPacketInWorld(world *server.Server, recipient int, packet []byte) {
	if usesSharedMapState(world) {
		Nox_xxx_netSendPacket_4E5030(recipient, packet, nil, 1, 1)
		return
	}
	world.QueueSequencedImportantPacket_4E5390(recipient, packet, nil, 1)
}

func sendClientFriendListReset_4D97E0(world *server.Server, recipient int) int {
	if usesSharedMapState(world) {
		packet := [1]byte{byte(netmsg.MSG_RESET_FRIENDS)}
		return QueueImportantPacket_4E5030(recipient, packet[:], nil, 1, server.ImportantPacketSequenced)
	}
	return world.SendClientFriendListReset_4D97E0(recipient)
}

// teamObjectByNetCode418C80 gets the membership after a full-width object
// lookup. GAME.EXE PE32 file offset 0x018C80.
func teamObjectByNetCode418C80(objectNetCode uint32) *server.ObjectTeam {
	if noxflags.HasGame(noxflags.GameHost) {
		return hostTeamObjectByNetCode418C80(GetServer().S(), objectNetCode)
	} else if drawable := GetClient().Cli().Objs.ByNetCodeDynamic(int(int32(objectNetCode))); drawable != nil {
		return &drawable.TeamVal
	}
	return nil
}

func hostTeamObjectByNetCode418C80(world *server.Server, netCode uint32) *server.ObjectTeam {
	if unit := world.ObjectFromNetCode4ECCB0(netCode); unit != nil {
		return &unit.TeamVal
	}
	return nil
}

// TeamObjectByNetCodeInWorld_418C80 resolves a member using the specified world's object table.
func TeamObjectByNetCodeInWorld_418C80(world *server.Server, netCode uint32) *server.ObjectTeam {
	if usesSharedMapState(world) {
		return teamObjectByNetCode418C80(netCode)
	}
	if GameFlagsInWorld_40A5B0(world).Has(noxflags.GameHost) {
		return hostTeamObjectByNetCode418C80(world, netCode)
	}
	return nil
}

func countTeamPlayers418BC0(world *server.Server, team *server.Team) int {
	count := 0
	for player := world.Players.First(); player != nil; player = world.Players.Next(player) {
		member := TeamObjectByNetCodeInWorld_418C80(world, player.NetCodeVal)
		if world.Teams.ContainsLinkedObject_419180(member, team.ID()) {
			count++
		}
	}
	return count
}

// ClearTeamPlayerMemberships_418D80 broadcasts team message 5 and clears each player's membership.
func ClearTeamPlayerMemberships_418D80(team *server.Team) {
	clearTeamPlayerMembershipsInWorld_418D80(nil, team)
}

func clearTeamPlayerMembershipsInWorld_418D80(world *server.Server, team *server.Team) {
	if team == nil {
		return
	}
	if world == nil {
		world = GetServer().S()
	}
	if countTeamPlayers418BC0(world, team) == 0 {
		return
	}
	if GameFlagsInWorld_40A5B0(world).Has(noxflags.GameHost) {
		packet := [6]byte{byte(netmsg.MSG_TEAM_MSG), 5}
		binary.LittleEndian.PutUint32(packet[2:], uint32(team.ID()))
		sendTeamPlayerPacketInWorld(world, server.ImportantExcludeRecipient|server.HostPlayerIndex, packet[:])
	}
	for player := world.Players.First(); player != nil; player = world.Players.Next(player) {
		member := TeamObjectByNetCodeInWorld_418C80(world, player.NetCodeVal)
		if member != nil && member.ID == team.ID() {
			if usesSharedMapState(world) {
				updateTeamRoster(player.NetCodeVal, 0)
			}
			DetachTeamMemberInWorld_418E40(world, team, member)
		}
	}
}

// DetachTeamMember_418E40 removes the member and refreshes affected player and unit state.
func DetachTeamMember_418E40(team *server.Team, member *server.ObjectTeam) {
	DetachTeamMemberInWorld_418E40(nil, team, member)
}

// DetachTeamMemberInWorld_418E40 refreshes membership and visibility in the owning world.
func DetachTeamMemberInWorld_418E40(world *server.Server, team *server.Team, member *server.ObjectTeam) {
	if team == nil || member == nil {
		return
	}
	if world == nil {
		world = GetServer().S()
	}
	if !world.Teams.ContainsLinkedObject_419180(member, team.ID()) {
		return
	}
	world.Teams.DetachObject(member)
	for unit := world.Players.FirstUnit(); unit != nil; unit = world.NextPlayerUnit4DA7F0(unit) {
		if &unit.TeamVal != member {
			continue
		}
		if player := world.Players.ByNetCode_417040(unit.NetCode); player != nil {
			sendClientFriendListReset_4D97E0(world, int(player.PlayerInd))
			world.RebuildPlayerFriendListState_4E8110(int32(player.PlayerInd))
		}
		world.RefreshObjectFriendList_4E8020(unit)
		for owned := unit.FirstOwned(); owned != nil; owned = owned.NextOwned() {
			if owned.ObjClass&(object.ClassMonster|object.ClassPlayer) != 0 {
				world.RefreshObjectFriendList_4E8020(owned)
			}
		}
		break
	}
}

// RemoveObjectTeamMembership_419570 detaches the object and reports the
// departure to the team roster. GAME.EXE PE32 file offset 0x19570.
func RemoveObjectTeamMembership_419570(member *server.ObjectTeam, netCode uint32) {
	if member != nil {
		RemoveObjectTeamMembershipInWorld_419570(GetServer(), member, netCode)
	}
}

// RemoveObjectTeamMembershipInWorld_419570 removes a linked member and sends
// the original departure packet through the object's match.
func RemoveObjectTeamMembershipInWorld_419570(game Server, member *server.ObjectTeam, netCode uint32) {
	if member == nil {
		return
	}
	world := game.S()
	team := world.Teams.ByID(member.ID)
	if team == nil || !world.Teams.ContainsLinkedObject_419180(member, member.ID) {
		return
	}
	if GameFlagsInWorld_40A5B0(world).HasAll(noxflags.GameHost | noxflags.GameOnline) {
		if usesSharedMapState(world) {
			player := lookupPlayerByNetCode417040(netCode)
			if player != nil && ConnectionMode_43AF70() == 1 && !noxflags.HasGame(noxflags.GameModeChat) {
				updateStatsPlayerByte(player, 0, statsParticipationOffset_666DEC)
			}
			updateTeamRoster(netCode, 0)
		}
		packet := [6]byte{byte(netmsg.MSG_TEAM_MSG), 2}
		binary.LittleEndian.PutUint32(packet[2:], netCode)
		sendTeamPlayerPacketInWorld(world, server.ImportantExcludeRecipient|server.HostPlayerIndex, packet[:])
	}
	DetachTeamMemberInWorld_418E40(world, team, member)
	if (PrivateChatTeamsEnabledInWorld_40A740(world) || GameFlagsInWorld_40A5B0(world).Has(noxflags.GameClanLadder)) &&
		countTeamPlayers418BC0(world, team) == 0 {
		flags := GameFlagsInWorld_40A5B0(world)
		if flags.Has(noxflags.GameModeCTF|noxflags.GameModeFlagBall) ||
			(flags.Has(noxflags.GameModeKOTR) && GameplayFlagsInWorld_417D90(world).Has(noxflags.GameplayUseTeams)) {
			team.SetPrivateTeamID(0)
			team.SetNameUTF16((*uint16)(memmap.PtrOff(0x5D4594, 527664)), 0)
		} else {
			game.TeamRemove(team, true)
		}
	}
}

// Deprecated: Use RemoveObjectTeamMembership_419570.
func Nox_xxx_netChangeTeamMb_419570(member *server.ObjectTeam, netCode uint32) {
	RemoveObjectTeamMembership_419570(member, netCode)
}

func ChangeTeamMembership_4196D0(member, team unsafe.Pointer, netCode, flags int) {
	changeTeamMembership_4196D0((*server.ObjectTeam)(member), (*server.Team)(team), uint32(netCode), int32(flags))
}

func changeTeamMembership_4196D0(member *server.ObjectTeam, destination *server.Team, netCode uint32, flags int32) int32 {
	return ChangeTeamMembershipInWorld_4196D0(nil, member, destination, netCode, flags)
}

// ChangeTeamMembershipInWorld_4196D0 reports the transfer before unlinking
// the member and attaching it to the destination team in the same match.
func ChangeTeamMembershipInWorld_4196D0(world *server.Server, member *server.ObjectTeam, destination *server.Team, netCode uint32, flags int32) int32 {
	if member == nil || destination == nil {
		return 0
	}
	if world == nil {
		world = GetServer().S()
	}
	if !world.Teams.ContainsLinkedObject_419180(member, member.ID) {
		return 0
	}
	world.Players.ByNetCode_417040(netCode)
	active := usesSharedMapState(world)
	if GameFlagsInWorld_40A5B0(world).HasAll(noxflags.GameHost | noxflags.GameOnline) {
		// GAME.EXE only assigns bytes 0 through 7. Preserve the ten-byte
		// packet size with initialized trailing bytes.
		packet := [10]byte{byte(netmsg.MSG_TEAM_MSG), 3}
		binary.LittleEndian.PutUint32(packet[2:], uint32(destination.ID()))
		binary.LittleEndian.PutUint16(packet[6:], uint16(netCode))
		sendTeamPlayerPacketInWorld(world, server.ImportantExcludeRecipient|server.HostPlayerIndex, packet[:])
		if active {
			updateTeamRoster(netCode, destination.ID())
		}
	}
	previous := world.Teams.ByID(member.ID)
	if previous == nil {
		return 0
	}
	previous.DecrementMemberCount()
	DetachTeamMemberInWorld_418E40(world, previous, member)
	CreateTeamAtInWorld_4191D0(world, destination.ID(), member, 0, netCode, flags)
	if active && netCode == clientPlayerNetCode {
		selectTeamHUD(destination.ID())
	}
	return 1
}

// GAME.EXE 00419090 (PE32 file offset 0x19090) updates the team score and reports it when hosting.
func applyTeamScore_419090(team *server.Team, score int32) {
	if team == nil {
		return
	}
	team.Score = score
	if noxflags.HasGame(noxflags.GameHost) {
		packet := server.EncodeTeamScoreReport_419090(team.ID(), score)
		sendTeamMembershipPacket(packet[:])
	}
}
