package legacy

import "unsafe"

// GameEx's optional name messages compare the low bytes of the approved UTF-16 name.
func gameExPlayerNameMatches(query *byte, name []uint16) bool {
	for i, unit := range name {
		got := *(*byte)(unsafe.Add(unsafe.Pointer(query), i))
		if got != byte(unit) {
			return false
		}
		if got == 0 {
			return true
		}
	}
	return *(*byte)(unsafe.Add(unsafe.Pointer(query), len(name))) == 0
}

func LookupGameExPlayerInfo(record unsafe.Pointer) int {
	return LookupGameExPlayerInfoWithTeam_10001E10(record, nil)
}

// LookupGameExPlayerInfoWithTeam_10001E10 follows the GameEx.dll record layout.
// The PE32 record stores player class at +0x00, team ID at +0x01 and approved name at +0x02.
func LookupGameExPlayerInfoWithTeam_10001E10(record unsafe.Pointer, teamOut *unsafe.Pointer) int {
	if record == nil || uintptr(record) == ^uintptr(1) {
		return 0
	}
	name := (*byte)(unsafe.Add(record, 2))
	players := &GetServer().S().Players
	for player := players.First(); player != nil; player = players.Next(player) {
		if !gameExPlayerNameMatches(name, player.NameFinal[:]) {
			continue
		}
		team := teamObjectByNetCode418C80(player.NetCodeVal)
		if team == nil {
			return 0
		}
		if teamOut != nil {
			*teamOut = unsafe.Pointer(team)
		}
		result := unsafe.Slice((*byte)(record), 2)
		result[1] = byte(team.ID)
		result[0] = byte(player.PlayerClass())
		return 1
	}
	return 0
}
