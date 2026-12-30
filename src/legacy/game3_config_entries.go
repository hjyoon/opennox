package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const (
	gameConfigMapNameOffset_713D78       = 0x713D78 - 0x5D4594
	gameConfigWOLLoginOffset_713BA0      = 0x713BA0 - 0x5D4594
	gameConfigWOLPasswordOffset_713C54   = 0x713C54 - 0x5D4594
	gameConfigModeOffset_713BAC          = 0x713BAC - 0x5D4594
	gameConfigTeamCountOffset_713DD8     = 0x713DD8 - 0x5D4594
	gameConfigTeam1NameOffset_713C38     = 0x713C38 - 0x5D4594
	gameConfigTeam2NameOffset_713C60     = 0x713C60 - 0x5D4594
	gameConfigLadderOffset_713BB0        = 0x713BB0 - 0x5D4594
	gameConfigStartPositionOffset_713DD0 = 0x713DD0 - 0x5D4594
	gameConfigServerIndexOffset_713DCC   = 0x713DCC - 0x5D4594
	gameConfigChatServerOffset_713BB4    = 0x713BB4 - 0x5D4594
	gameConfigQuadrantOffset_713C50      = 0x713C50 - 0x5D4594
	gameConfigModeTableOffset_5B0F50     = 0x5B0F50 - 0x587000
)

func storeGameConfigString(input *byte, offset uintptr, limit int) int32 {
	if input == nil {
		return 0
	}
	text := alloc.GoString(input)
	if limit >= 0 && len(text) > limit {
		return 0
	}
	dst := memmap.Slice(0x5D4594, offset)
	copy(dst[:len(text)+1], text)
	dst[len(text)] = 0
	return 1
}

func storeGameConfigNumber(input *byte, offset uintptr) int32 {
	if input == nil {
		return 0
	}
	value, _ := server.ParseCRTDecimal32(alloc.GoString(input))
	*memmap.PtrUint32(0x5D4594, offset) = uint32(value)
	return 1
}

func parseGameConfigMap_4A7A80(input *byte) int32 {
	return storeGameConfigString(input, gameConfigMapNameOffset_713D78, -1)
}

func parseGameConfigWOLLogin_4A7AC0(input *byte) int32 {
	return storeGameConfigString(input, gameConfigWOLLoginOffset_713BA0, -1)
}

func parseGameConfigWOLPassword_4A7B00(input *byte) int32 {
	return storeGameConfigString(input, gameConfigWOLPasswordOffset_713C54, -1)
}

func parseGameConfigMode_4A7B40(s *byte) int32 {
	if s == nil {
		return 0
	}
	for i := uintptr(0); ; i++ {
		row := gameConfigModeTableOffset_5B0F50 + 8*i
		name := *memmap.PtrPtr(0x587000, row)
		if name == nil {
			return 1
		}
		if compareLegacyStringBytes(name, unsafe.Pointer(s), -1) == 0 {
			*memmap.PtrUint32(0x5D4594, gameConfigModeOffset_713BAC) = *memmap.PtrUint32(0x587000, row+4)
			return 1
		}
	}
}

func parseGameConfigTeamCount_4A7BA0(input *byte) int32 {
	return storeGameConfigNumber(input, gameConfigTeamCountOffset_713DD8)
}

func parseGameConfigTeam1Name_4A7BC0(input *byte) int32 {
	return storeGameConfigString(input, gameConfigTeam1NameOffset_713C38, -1)
}

func parseGameConfigTeam2Name_4A7C00(input *byte) int32 {
	return storeGameConfigString(input, gameConfigTeam2NameOffset_713C60, -1)
}

func parseGameConfigLadder_4A7C40(input *byte) int32 {
	return storeGameConfigNumber(input, gameConfigLadderOffset_713BB0)
}

func parseGameConfigStartCoordinates_4A7C60(s *byte) int32 {
	if s == nil {
		return 0
	}
	start := wolDirectLaunchMapPoint_4A7EF0()
	start.Y = 0
	start.X = 0

	// These delimiters differ between the original first and second tokens.
	tokens := legacyByteTokens{next: s}
	if p := tokens.take(",\t\r\n"); p != nil {
		value, _ := server.ParseCRTDecimal32(alloc.GoString(p))
		start.X = value
	}
	if p := tokens.take(" \t\r\n"); p != nil {
		value, _ := server.ParseCRTDecimal32(alloc.GoString(p))
		start.Y = value
	}
	return int32(bool2int(start.X != 0 && start.Y != 0))
}

func parseGameConfigServerIndex_4A7CE0(input *byte) int32 {
	return storeGameConfigNumber(input, gameConfigServerIndexOffset_713DCC)
}

func parseGameConfigChatServer_4A7D00(input *byte) int32 {
	return storeGameConfigString(input, gameConfigChatServerOffset_713BB4, 128)
}

func parseNoxWorldLobbyQuadrant_4A7D50(input *byte) int32 {
	return storeGameConfigNumber(input, gameConfigQuadrantOffset_713C50)
}

func wolDirectLaunchMapPoint_4A7EF0() *ntype.Point32 {
	// GAME.EXE returns the address of the coordinate DWORDs at 00713DD0 and 00713DD4.
	return memmap.PtrT[ntype.Point32](0x5D4594, gameConfigStartPositionOffset_713DD0)
}

func SetColorSelectionUseDefaults_4A7A60(value int) {
	legacyWords.colorSelectionUseDefaults_5B0D7C = legacyUint32(value)
}
