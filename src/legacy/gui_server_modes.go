package legacy

import (
	"sync"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const serverOptionsStringsFile = "C:\\NoxPost\\src\\client\\Gui\\ServOpts\\guiserv.c"

type serverOptionMode struct {
	key    string
	flag   noxflags.GameFlag
	hidden bool
	title  *uint16
}

var serverOptionModes = [...]serverOptionMode{
	{key: "CTF", flag: noxflags.GameModeCTF},
	{key: "Arena", flag: noxflags.GameModeArena},
	{key: "Highlander", flag: noxflags.GameModeElimination},
	{key: "KotR", flag: noxflags.GameModeKOTR},
	{key: "Flagball", flag: noxflags.GameModeFlagBall},
	{key: "Quest", flag: noxflags.GameModeQuest, hidden: true},
	{key: "Noxworld.c:Chat", flag: noxflags.GameModeChat},
}

var loadServerOptionModes sync.Once

func loadServerOptionModeStrings() {
	loadServerOptionModes.Do(func() {
		for i := range serverOptionModes {
			mode := &serverOptionModes[i]
			mode.title = loadLocalizedString(mode.key, serverOptionsStringsFile)
		}
	})
}

func serverOptionModeTitle(mode noxflags.GameFlag) *uint16 {
	loadServerOptionModeStrings()
	flag := noxflags.GameFlag(uint16(mode)) & noxflags.GameModeMask
	for _, choice := range serverOptionModes {
		if choice.flag == flag {
			return choice.title
		}
	}
	return serverOptionModes[1].title
}

func Nox_xxx_guiServerOptionsGetGametypeName_4573C0(mode noxflags.GameFlag) string {
	return alloc.GoString16(serverOptionModeTitle(mode))
}

func LobbyJoinRequestPending_43B6D0() int { return LobbyJoinPending_69B558() }
