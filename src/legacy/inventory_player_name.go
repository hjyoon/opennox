package legacy

import (
	"strconv"
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
)

const (
	inventoryPlayerNameSource                = `C:\NoxPost\src\Client\Gui\guiinv.c`
	inventoryPlayerTitleOffset_6D7C50        = 0x6D7C50 - 0x5D4594
	inventoryDefaultPlayerTitleOffset_6D8090 = 0x6D8090 - 0x5D4594
)

// Player class resource names in the PE32 pointer table at 0058E310.
var playerClassResourceNames_58E310 = [...]string{"Warrior", "Wizard", "Conjurer"}

// UpdateInventoryPlayerTitle_4671E0 builds the inventory caption from the local
// player's approved name and localized class level. GAME.EXE PE32 file offset 0x0671E0.
func UpdateInventoryPlayerTitle_4671E0() int {
	title := memmap.PtrUint16(0x5D4594, inventoryPlayerTitleOffset_6D7C50)
	copyLegacyWide(title, memmap.PtrUint16(0x5D4594, inventoryDefaultPlayerTitleOffset_6D8090))
	player := LocalClientPlayer_853BB0()
	var level int
	if noxflags.HasGame(noxflags.GameModeQuest) || *legacyQuestStateWord(QuestModeSelectionOffset_750454) != 0 || *legacyQuestStateWord(QuestJoinSelectionOffset_750458) != 0 {
		level = int(min(legacyWords.inventoryQuestLevel_6D4A88, 10)) // 00467234 compares the quest level as an unsigned DWORD.
	} else {
		if player == nil {
			return 0
		}
		level = int(int8(player.Level)) // 00467223 sign-extends Player +0xE64.
	}
	if player == nil {
		return level
	}
	playerClass := int(player.PlayerClass())
	if playerClass >= len(playerClassResourceNames_58E310) {
		return level
	}
	key := "experience:" + playerClassResourceNames_58E310[playerClass] + strconv.Itoa(level)
	levelName := loadLocalizedString(key, inventoryPlayerNameSource)
	format := loadLocalizedString("ElaborateNameFormat", inventoryPlayerNameSource)
	values := [...]formatValue{{text: unsafe.Pointer(&player.NameFinal[0])}, {text: unsafe.Pointer(levelName)}}
	return int(formatWithArgs(title, 0x3fffffff, format, formatArguments{values: values[:]}))
}

// Nox_xxx_j_inventoryNameSignInit_467460 preserves the original jump entry.
func Nox_xxx_j_inventoryNameSignInit_467460() int {
	return UpdateInventoryPlayerTitle_4671E0()
}

func SetInventoryQuestLevel_465DE0(level int) { updateInventoryPlayerLevel(int32(level)) }

// updateInventoryPlayerLevel writes the quest level and rebuilds the caption.
// GAME.EXE 00465DE0 is at PE32 file offset 0x065DE0.
func updateInventoryPlayerLevel(level int32) int {
	legacyWords.inventoryQuestLevel_6D4A88 = legacyUint32(level)
	return Nox_xxx_j_inventoryNameSignInit_467460()
}
