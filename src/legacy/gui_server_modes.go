package legacy

import (
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const serverOptionsStringsFile = "C:\\NoxPost\\src\\client\\Gui\\ServOpts\\guiserv.c"

type serverOptionMode struct {
	key    string
	flag   noxflags.GameFlag
	hidden bool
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

func (m serverOptionMode) localizedTitle() *uint16 {
	return loadLocalizedString(m.key, serverOptionsStringsFile)
}

// loadServerOptionModeStrings warms the active locale for the 00457410 entry.
func loadServerOptionModeStrings() {
	for _, mode := range serverOptionModes {
		mode.localizedTitle()
	}
}

func serverOptionModeTitle(mode noxflags.GameFlag) *uint16 {
	flag := noxflags.GameFlag(uint16(mode)) & noxflags.GameModeMask
	for _, choice := range serverOptionModes {
		if choice.flag == flag {
			return choice.localizedTitle()
		}
	}
	return serverOptionModes[1].localizedTitle()
}

// Nox_xxx_guiServerOptionsGetGametypeName_4573C0 resolves the mode in the active locale.
// GAME.EXE PE32 offset 0x0573C0.
func Nox_xxx_guiServerOptionsGetGametypeName_4573C0(mode noxflags.GameFlag) string {
	return alloc.GoString16(serverOptionModeTitle(mode))
}

func LobbyJoinRequestPending_43B6D0() int { return LobbyJoinPending_69B558() }
