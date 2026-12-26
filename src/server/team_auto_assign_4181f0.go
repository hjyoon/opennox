package server

type teamAutoAssignHooks4181F0[P, O, U, T comparable] struct {
	resetTeams           bool
	resetTeam            func(T)
	firstPlayer          func() P
	nextPlayer           func(P) P
	loadUnit             func(P) O
	loadRosterNetCode    func(P) uint32
	loadUnitNetCode      func(O) uint32
	loadUnitUpdate       func(O) U
	loadStatus           func(P) uint32
	hasTeam              func(O) bool
	clientNetCode        func() uint32
	noRendering          func() bool
	randomInt            func(int, int) int
	preferConfiguredTeam func() bool
	configuredTeam       func(U) T
	firstTeam            func() T
	nextTeam             func(T) T
	teamPlayerCount      func(T) int
	teamID               func(T) TeamID
	attach               func(TeamID, O, uint32, int32)
}

// teamAutoAssign4181F0 preserves the player selection, shuffle, and team
// choice performed by GAME.EXE 004181F0. Units and teams remain typed so
// the original PE32 scratch array cannot truncate their addresses.
func teamAutoAssign4181F0[P, O, U, T comparable](hooks teamAutoAssignHooks4181F0[P, O, U, T]) {
	var zeroTeam T
	if hooks.resetTeams {
		for team := hooks.firstTeam(); team != zeroTeam; team = hooks.nextTeam(team) {
			hooks.resetTeam(team)
		}
	}

	var units [32]O
	count := 0
	var zeroPlayer P
	var zeroObject O
	for player := hooks.firstPlayer(); player != zeroPlayer; player = hooks.nextPlayer(player) {
		unit := hooks.loadUnit(player)
		if unit == zeroObject {
			continue
		}
		if hooks.loadRosterNetCode(player) == hooks.clientNetCode() && hooks.noRendering() {
			continue
		}
		status := hooks.loadStatus(player)
		if (status&1 != 0 && status&0x20 == 0) || hooks.hasTeam(unit) {
			continue
		}
		if count == len(units) {
			break
		}
		// 00418283 reloads the unit after the team check and saves it for the shuffle.
		units[count] = hooks.loadUnit(player)
		count++
	}
	if count == 0 {
		return
	}
	if count > 1 {
		for i := 0; i < 50; i++ {
			first := hooks.randomInt(0, count-1)
			second := hooks.randomInt(0, count-1)
			units[first], units[second] = units[second], units[first]
		}
	}

	for _, unit := range units[:count] {
		update := hooks.loadUnitUpdate(unit)
		var team T
		flags := int32(1)
		if hooks.preferConfiguredTeam() {
			team = hooks.configuredTeam(update)
			flags = 0
		} else {
			minimum := 32
			for candidate := hooks.firstTeam(); candidate != zeroTeam; candidate = hooks.nextTeam(candidate) {
				playerCount := hooks.teamPlayerCount(candidate)
				if playerCount < minimum {
					minimum = playerCount
					team = candidate
				}
			}
		}
		if team != zeroTeam {
			netCode := hooks.loadUnitNetCode(unit)
			hooks.attach(hooks.teamID(team), unit, netCode, flags)
		}
	}
}

// TeamAutoAssignRuntime4181F0 supplies the client and network operations that
// remain outside the server package.
type TeamAutoAssignRuntime4181F0 struct {
	ResetTeam            func(*Team)
	ClientNetCode        func() uint32
	NoRendering          func() bool
	PreferConfiguredTeam func() bool
	TeamPlayerCount      func(*Team) int
	Attach               func(TeamID, *ObjectTeam, int32, uint32, int32)
}

// TeamAutoAssign4181F0 assigns every eligible teamless player without routing
// Object, Player, or Team pointers through the legacy integer ABI.
func (s *Server) TeamAutoAssign4181F0(resetTeams bool, runtime TeamAutoAssignRuntime4181F0) {
	teamAutoAssign4181F0(teamAutoAssignHooks4181F0[*Player, *Object, *PlayerUpdateData, *Team]{
		resetTeams:  resetTeams,
		resetTeam:   runtime.ResetTeam,
		firstPlayer: s.Players.First,
		nextPlayer:  s.Players.Next,
		loadUnit: func(player *Player) *Object {
			return player.PlayerUnit
		},
		loadRosterNetCode: func(player *Player) uint32 {
			return player.NetCodeVal
		},
		loadUnitNetCode: func(unit *Object) uint32 {
			return unit.NetCode
		},
		loadUnitUpdate: (*Object).PlayerSlotUpdateData,
		loadStatus: func(player *Player) uint32 {
			return player.StatusFlags
		},
		hasTeam: func(unit *Object) bool {
			return unit.TeamVal.Has()
		},
		clientNetCode:        runtime.ClientNetCode,
		noRendering:          runtime.NoRendering,
		randomInt:            s.Rand.Logic.IntClamp,
		preferConfiguredTeam: runtime.PreferConfiguredTeam,
		configuredTeam: func(update *PlayerUpdateData) *Team {
			if update == nil {
				return nil
			}
			player := update.Player
			if player == nil {
				return nil
			}
			privateTeamID := player.PrivateTeamID
			if privateTeamID == 0 {
				return nil
			}
			return s.Teams.ByPrivateTeamID_418AE0(int(privateTeamID))
		},
		firstTeam:       s.Teams.First,
		nextTeam:        s.Teams.Next,
		teamPlayerCount: runtime.TeamPlayerCount,
		teamID: func(team *Team) TeamID {
			return team.ID()
		},
		attach: func(teamID TeamID, unit *Object, netCode uint32, flags int32) {
			runtime.Attach(teamID, &unit.TeamVal, 1, netCode, flags)
		},
	})
}
