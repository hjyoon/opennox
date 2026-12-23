package legacy

import (
	"sync"

	"github.com/opennox/libs/strman"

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

type serverOptionModeTitles [len(serverOptionModeChoices_5A6A80)]*uint16

var serverOptionModeTitleCache_6D3DA8 struct {
	sync.Mutex
	catalog strman.CatalogSnapshot
	titles  serverOptionModeTitles
}

// GAME.EXE initializes all titles together and then reuses them. Resolve a
// fresh set when OpenNox switches to a different catalog during play.
func serverOptionModeTitlesForCatalog(initialize bool) serverOptionModeTitles {
	cache := &serverOptionModeTitleCache_6D3DA8
	cache.Lock()
	defer cache.Unlock()
	if !initialize && (cache.titles[0] == nil || GetServer == nil) {
		return serverOptionModeTitles{}
	}
	world := GetServer().S()
	catalog := world.Strings().Snapshot()
	if cache.titles[0] != nil && cache.catalog == catalog {
		return cache.titles
	}
	if !initialize {
		return serverOptionModeTitles{}
	}
	var titles serverOptionModeTitles
	for i, mode := range serverOptionModeChoices_5A6A80 {
		variant := world.OriginalCatalogVariant_40F1D0(catalog, mode.localizationKey, serverOptionsStringsFile)
		titles[i] = alloc.InternCString16(variant.Str)
	}
	cache.catalog, cache.titles = catalog, titles
	return titles
}

// loadServerOptionModeTitles_457410 initializes the cache for the active
// catalog. GAME.EXE PE32 offset 0x57410.
func loadServerOptionModeTitles_457410() serverOptionModeTitles {
	return serverOptionModeTitlesForCatalog(true)
}

// serverOptionModeTitle_4573C0 selects the title using the mode bits and uses
// Arena as the default. GAME.EXE PE32 offset 0x573C0.
func serverOptionModeTitle_4573C0(gameFlags noxflags.GameFlag) *uint16 {
	titles := loadServerOptionModeTitles_457410()
	modeFlags := noxflags.GameFlag(uint16(gameFlags)) & noxflags.GameModeMask
	for i, choice := range serverOptionModeChoices_5A6A80 {
		if choice.gameModeFlag == modeFlags {
			return titles[i]
		}
	}
	return titles[1]
}

// Nox_xxx_guiServerOptionsGetGametypeName_4573C0 resolves the mode in the active locale.
// GAME.EXE PE32 offset 0x0573C0.
func Nox_xxx_guiServerOptionsGetGametypeName_4573C0(mode noxflags.GameFlag) string {
	return alloc.GoString16(serverOptionModeTitle_4573C0(mode))
}

func LobbyJoinRequestPending_43B6D0() int { return LobbyJoinPending_69B558() }
