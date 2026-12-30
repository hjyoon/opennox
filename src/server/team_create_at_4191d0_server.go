package server

import "github.com/opennox/libs/noxnet/netmsg"

func (s *Server) SendClientFriendListReset_4D97E0(recipient int) int {
	packet := [1]byte{byte(netmsg.MSG_RESET_FRIENDS)}
	return s.QueueSequencedImportantPacket_4E5390(recipient, packet[:], nil, 1)
}

// TeamCreateAtRuntime4191D0 supplies client/online effects that sit between
// the native team link and the original member-count publication point.
type TeamCreateAtRuntime4191D0 struct {
	ClientNetCode   uint32
	SelectLocalTeam func(TeamID)
	AfterAttach     func(*Team, *ObjectTeam, int32, uint32, int32, uint16)
}

// TeamCreateAtImpl4191D0 is the native-width binding for GAME.EXE 004191D0.
func (s *Server) TeamCreateAtImpl4191D0(
	teamID TeamID,
	value *ObjectTeam,
	active int32,
	netCode uint32,
	flags int32,
	runtime TeamCreateAtRuntime4191D0,
) {
	teamCreateAt4191D0(uint8(teamID), value, active, netCode, flags, teamCreateAtHooks4191D0[
		*ObjectTeam,
		*Object,
		*Team,
		*Player,
	]{
		loadGameBallType: func() uint16 {
			return uint16(s.Types.GameBallID())
		},
		findTeam: func(id uint8) *Team {
			return s.Teams.ByID(TeamID(id))
		},
		containsTeam: func(value *ObjectTeam, id uint8) bool {
			return s.Teams.ContainsLinkedObject_419180(value, TeamID(id))
		},
		createTeam: func(id uint8) *Team {
			return s.Teams.Create(TeamID(id))
		},
		linkTeam: func(value *ObjectTeam, team *Team) bool {
			return s.Teams.LinkObject(value, team.ID()) != nil
		},
		loadTeamID: func(team *Team) uint8 {
			return uint8(team.ID())
		},
		clientNetCode: func() uint32 {
			return runtime.ClientNetCode
		},
		selectLocalTeam: func(id uint8) {
			if runtime.SelectLocalTeam != nil {
				runtime.SelectLocalTeam(TeamID(id))
			}
		},
		afterAttach: func(team *Team, value *ObjectTeam, active int32, netCode uint32, flags int32, gameBallType uint16) {
			if runtime.AfterAttach != nil {
				runtime.AfterAttach(team, value, active, netCode, flags, gameBallType)
			}
		},
		commitMemberCount: s.Teams.CommitObjectAttach,
		firstPlayerUnit:   s.Players.FirstUnit,
		nextPlayerUnit:    s.Players.NextUnit,
		loadNetCode: func(unit *Object) uint32 {
			return unit.NetCode
		},
		loadPlayer: func(unit *Object) *Player {
			data := unit.UpdateDataPlayer()
			if data == nil {
				return nil
			}
			return data.Player
		},
		loadPlayerIndex: func(player *Player) uint8 {
			return player.PlayerInd
		},
		resetPlayer: func(playerIndex uint8) {
			s.SendClientFriendListReset_4D97E0(int(playerIndex))
		},
		rebuildMasks: func(playerIndex uint8) {
			_ = s.RebuildPlayerFriendListState_4E8110(int32(playerIndex))
		},
		markUpdate: s.RefreshObjectFriendList_4E8020,
		firstOwned: func(unit *Object) *Object {
			return unit.OwnedFirst
		},
		nextOwned: func(unit *Object) *Object {
			return unit.OwnedNext
		},
		loadClassLow: func(unit *Object) uint8 {
			return uint8(unit.ObjClass)
		},
	})
}
