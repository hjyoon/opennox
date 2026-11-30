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

func PlayerInfoStructParser_0(record unsafe.Pointer) int {
	return PlayerInfoStructParser_1(record, nil)
}

func PlayerInfoStructParser_1(record unsafe.Pointer, teamOut *unsafe.Pointer) int {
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
