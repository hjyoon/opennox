package legacy

import (
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const serverOptionsStringsFile = "C:\\NoxPost\\src\\client\\Gui\\ServOpts\\guiserv.c"

type serverOptionMode struct {
	localizationKey string            // PE32 +0x00. The resolved title is cached at +0x04 in GAME.EXE.
	gameModeFlag    noxflags.GameFlag // PE32 +0x08. Compared at 004573E9 and 004596D4.
	hiddenFromList  bool              // 004596D4 compares the flag to GameModeQuest.
}

// serverOptionModeChoices_5A6A80 keeps the order and flags of the original
// 12-byte mode records.
// Titles resolve against the active language. GAME.EXE PE32 offset 0x1A6A80.
var serverOptionModeChoices_5A6A80 = [...]serverOptionMode{
	{localizationKey: "CTF", gameModeFlag: noxflags.GameModeCTF},
	{localizationKey: "Arena", gameModeFlag: noxflags.GameModeArena},
	{localizationKey: "Highlander", gameModeFlag: noxflags.GameModeElimination},
	{localizationKey: "KotR", gameModeFlag: noxflags.GameModeKOTR},
	{localizationKey: "Flagball", gameModeFlag: noxflags.GameModeFlagBall},
	{localizationKey: "Quest", gameModeFlag: noxflags.GameModeQuest, hiddenFromList: true},
	{localizationKey: "Noxworld.c:Chat", gameModeFlag: noxflags.GameModeChat},
}

func (m serverOptionMode) localizedTitle() *uint16 {
	return loadLocalizedString(m.localizationKey, serverOptionsStringsFile)
}

// loadServerOptionModeTitles_457410 resolves the mode keys against the active
// locale. GAME.EXE PE32 offset 0x57410.
func loadServerOptionModeTitles_457410() {
	for _, mode := range serverOptionModeChoices_5A6A80 {
		mode.localizedTitle()
	}
}

// serverOptionModeTitle_4573C0 selects the title using the mode bits and uses
// Arena as the default. GAME.EXE PE32 offset 0x573C0.
func serverOptionModeTitle_4573C0(gameFlags noxflags.GameFlag) *uint16 {
	modeFlags := noxflags.GameFlag(uint16(gameFlags)) & noxflags.GameModeMask
	for _, choice := range serverOptionModeChoices_5A6A80 {
		if choice.gameModeFlag == modeFlags {
			return choice.localizedTitle()
		}
	}
	return serverOptionModeChoices_5A6A80[1].localizedTitle()
}

// Nox_xxx_guiServerOptionsGetGametypeName_4573C0 resolves the mode in the active locale.
// GAME.EXE PE32 offset 0x0573C0.
func Nox_xxx_guiServerOptionsGetGametypeName_4573C0(mode noxflags.GameFlag) string {
	return alloc.GoString16(serverOptionModeTitle_4573C0(mode))
}

func LobbyJoinRequestPending_43B6D0() int { return LobbyJoinPending_69B558() }
