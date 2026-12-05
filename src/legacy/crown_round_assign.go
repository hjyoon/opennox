package legacy

// AssignUnheldTeamCrowns_4D2160 gives each unheld team crown to a randomly
// selected member of its team during a King of the Realm map transition.
func AssignUnheldTeamCrowns_4D2160() {
	world := GetServer().S()
	players, teams := &world.Players, &world.Teams
	playerCount := int32(players.Count())
	for team := teams.First(); team != nil; team = teams.Next(team) {
		if teams.TeamFlag(team).InvHolder != nil || countTeamPlayers418BC0(world, team) == 0 {
			continue
		}
		for {
			index := commonRandomInt(0, playerCount-1)
			player := players.First()
			for player != nil && index != 0 {
				index--
				player = players.Next(player)
			}
			unit := player.PlayerUnit
			if unit == nil || Nox_xxx_teamCompare2_419180(&unit.TeamVal, team.IDVal) == 0 {
				continue
			}
			crown := teams.TeamFlag(team)
			crownPickupCall4F3400(world, player.PlayerUnit, crown, 1, 1)
			break
		}
	}
}
