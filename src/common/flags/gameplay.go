package noxflags

var (
	gameplayFlags_654D60 GameplayFlag
)

const (
	GameplayFlag1 = GameplayFlag(0x1)
	GameplayFlag2 = GameplayFlag(0x2)
	GameplayFlag4 = GameplayFlag(0x4)
)

type GameplayFlag uint

func GetGamePlay() GameplayFlag {
	return gameplayFlags_654D60
}

func HasGamePlay(flags GameplayFlag) bool {
	return gameplayFlags_654D60&flags != 0
}

func SetGamePlay(flags GameplayFlag) {
	gameplayFlags_654D60 |= flags
}

func UnsetGamePlay(flags GameplayFlag) {
	gameplayFlags_654D60 &^= flags
}
