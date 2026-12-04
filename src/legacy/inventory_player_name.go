package legacy

import (
	"strconv"
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
)

const inventoryPlayerNameSource = `C:\NoxPost\src\Client\Gui\guiinv.c`

func Nox_xxx_j_inventoryNameSignInit_467460() int {
	title := memmap.PtrUint16(0x5D4594, 1062588)
	copyLegacyWide(title, memmap.PtrUint16(0x5D4594, 1063676))
	player := LocalClientPlayer_853BB0()
	var level int32
	if noxflags.HasGame(noxflags.GameModeQuest) || *legacyQuestStateWord(QuestModeSelectionOffset_750454) != 0 || *legacyQuestStateWord(QuestJoinSelectionOffset_750458) != 0 {
		level = min(int32(legacyWords.inventoryQuestLevel_6D4A88), 10)
	} else {
		if player == nil {
			return 0
		}
		level = int32(player.Level)
	}
	if player != nil {
		names := [...]string{"Warrior", "Wizard", "Conjurer"}
		class := int(player.PlayerClass())
		if class < len(names) {
			key := "experience:" + names[class] + strconv.Itoa(int(level))
			levelName := loadLocalizedString(key, inventoryPlayerNameSource)
			format := loadLocalizedString("ElaborateNameFormat", inventoryPlayerNameSource)
			name := &player.NameFinal[0]
			values := [...]formatValue{{text: unsafe.Pointer(name)}, {text: unsafe.Pointer(levelName)}}
			return int(formatWithArgs(title, 0x3fffffff, format, formatArguments{values: values[:]}))
		}
	}
	return int(level)
}

func SetInventoryQuestLevel_465DE0(value int) { updateInventoryPlayerLevel(int32(value)) }

func updateInventoryPlayerLevel(value int32) int {
	legacyWords.inventoryQuestLevel_6D4A88 = legacyUint32(value)
	return Nox_xxx_j_inventoryNameSignInit_467460()
}
