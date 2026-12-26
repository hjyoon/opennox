package legacy

import "github.com/opennox/opennox/v1/server"

// AssignUnheldTeamCrowns_4D2160 gives each unheld team crown to a randomly
// selected member of its team during a King of the Realm map transition.
func AssignUnheldTeamCrowns_4D2160() {
	AssignUnheldTeamCrownsInWorld_4D2160(GetServer().S())
}

// AssignUnheldTeamCrownsInWorld_4D2160 uses the world that loaded the map for
// both the roster search and the original rejection sampling.
func AssignUnheldTeamCrownsInWorld_4D2160(world *server.Server) {
	players, teams := &world.Players, &world.Teams
	playerCount := int32(players.Count())
	for team := teams.First(); team != nil; team = teams.Next(team) {
		if teams.TeamFlag(team).InvHolder != nil || countTeamPlayers418BC0(world, team) == 0 {
			continue
		}
		for {
			index := world.RandomInt415FA0(0, playerCount-1)
			player := players.First()
			for player != nil && index != 0 {
				index--
				player = players.Next(player)
			}
			unit := player.PlayerUnit
			if unit == nil || !teams.ContainsLinkedObject_419180(&unit.TeamVal, team.ID()) {
				continue
			}
			crown := teams.TeamFlag(team)
			PickupCrown_4F3400(world, player.PlayerUnit, crown, 1, 1)
			break
		}
	}
}
