package opennox

import (
	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/noxscript"
)

// changeScriptPlayerScore_516E30 applies the signed DWORD delta, then reports
// the team score and the player score. GAME.EXE PE32 file offset 0x116E30.
func changeScriptPlayerScore_516E30(vm noxscript.VM) int {
	script := vm.(*noxScript)
	scoreDelta := script.PopI32()
	playerUnit := script.PopObject()
	if playerUnit == nil || !playerUnit.Class().Has(object.ClassPlayer) {
		return 0
	}
	if scoreDelta > 0 {
		server.PlayerScoreAdd4D8E90(playerUnit, uint32(scoreDelta))
	} else {
		server.PlayerScoreSubtract4D8EC0(playerUnit, uint32(-scoreDelta))
	}
	if team := script.s.Teams.ByID_418AB0(uint32(playerUnit.TeamVal.ID)); team != nil {
		script.s.SetTeamScore_419090(team, int(team.Score+scoreDelta))
	}
	script.s.ReportPlayerScore_4D8EF0(playerUnit)
	return 0
}

// readScriptPlayerScore_516EA0 returns the controlling player's score DWORD
// from PE32 +0x858. GAME.EXE PE32 file offset 0x116EA0.
func readScriptPlayerScore_516EA0(vm noxscript.VM) int {
	script := vm.(*noxScript)
	var score int32
	if playerUnit := script.PopObject(); playerUnit != nil && playerUnit.Class().Has(object.ClassPlayer) {
		if player := playerUnit.ControllingPlayer(); player != nil {
			score = player.Score
		}
	}
	script.PushI32(score)
	return 0
}
