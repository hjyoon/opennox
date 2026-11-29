package legacy

import "github.com/opennox/opennox/v1/common/memmap"

var (
	Nox_server_questNextStageThreshold_4D74F0 func(lvl int32) int32
	Sub_4D6F30                                func() int
)

func legacyQuestStateWord(offset uintptr) *uint32 {
	return memmap.PtrUint32(0x5D4594, offset)
}

func setQuestPolygonCount4D72D0(stage int32) int32 {
	previous := uint32(legacyWords.dword_5d4594_1556128)
	*legacyQuestStateWord(1556132) = previous
	legacyWords.dword_5d4594_1556128 = legacyUint32(stage)
	return int32(previous)
}
