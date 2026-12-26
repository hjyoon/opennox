package noxflags

const (
	GameplayTeamDamage      = GameplayFlag(0x1) // Team Damage checkbox toggled at GAME.EXE 00458D3F.
	GameplayAutoAssignTeams = GameplayFlag(0x2) // Auto-Assign enabled at GAME.EXE 0041839E.
	GameplayUseTeams        = GameplayFlag(0x4) // Use Teams enabled at 004185B3 and cleared at 00419033.
)

const (
	// Deprecated: Use GameplayTeamDamage.
	GameplayFlag1 = GameplayTeamDamage
	// Deprecated: Use GameplayAutoAssignTeams.
	GameplayFlag2 = GameplayAutoAssignTeams
	// Deprecated: Use GameplayUseTeams.
	GameplayFlag4 = GameplayUseTeams
)

type GameplayFlag uint32

func GetGamePlay() GameplayFlag {
	return activeGameFlags.state.GameplayFlags_654D60
}

func HasGamePlay(flags GameplayFlag) bool {
	return GetGamePlay().Has(flags)
}

func (f GameplayFlag) Has(mask GameplayFlag) bool { return f&mask != 0 }

func SetGamePlay(flags GameplayFlag) {
	activeGameFlags.state.GameplayFlags_654D60 |= flags
}

func UnsetGamePlay(flags GameplayFlag) {
	activeGameFlags.state.GameplayFlags_654D60 &^= flags
}
