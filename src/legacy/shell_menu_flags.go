package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// MouseSparksDisabledOffset_69BAAC is relative to the original 0x5D4594 region.
const MouseSparksDisabledOffset_69BAAC = 816408

func SetMouseSparksDisabled_43E8C0(value int) {
	*memmap.PtrUint32(0x5D4594, MouseSparksDisabledOffset_69BAAC) = uint32(value)
}

// GAME.EXE 004A7385 tests this word before popping the previous character selection state.
const characterSelectionExtraPopOffset_713B9C = 1308168

func SetCharacterSelectionExtraPop_4A7A70(value int) {
	*memmap.PtrUint32(0x5D4594, characterSelectionExtraPopOffset_713B9C) = uint32(value)
}

var lastFlagStart_74E688 unsafe.Pointer

func SetLastFlagStart_74E688(flag unsafe.Pointer) { lastFlagStart_74E688 = flag }
