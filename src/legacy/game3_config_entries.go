package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type game3ConfigEntry func(*byte) int32

const (
	gameConfigMapNameOffset_713D78     = 0x713D78 - 0x5D4594
	gameConfigWOLLoginOffset_713BA0    = 0x713BA0 - 0x5D4594
	gameConfigWOLPasswordOffset_713C54 = 0x713C54 - 0x5D4594
	gameConfigModeOffset_713BAC        = 0x713BAC - 0x5D4594
	gameConfigTeamCountOffset_713DD8   = 0x713DD8 - 0x5D4594
	gameConfigTeam1NameOffset_713C38   = 0x713C38 - 0x5D4594
	gameConfigTeam2NameOffset_713C60   = 0x713C60 - 0x5D4594
	gameConfigLadderOffset_713BB0      = 0x713BB0 - 0x5D4594
	gameConfigStartXOffset_713DD0      = 0x713DD0 - 0x5D4594
	gameConfigStartYOffset_713DD4      = 0x713DD4 - 0x5D4594
	gameConfigServerIndexOffset_713DCC = 0x713DCC - 0x5D4594
	gameConfigChatServerOffset_713BB4  = 0x713BB4 - 0x5D4594
	gameConfigQuadrantOffset_713C50    = 0x713C50 - 0x5D4594
	gameConfigModeTableOffset_5B0F50   = 0x5B0F50 - 0x587000
)

var game3ConfigCallbacks = map[unsafe.Pointer]game3ConfigEntry{
	game3ConfigIDs[0]:  game3ConfigString(gameConfigMapNameOffset_713D78, -1),
	game3ConfigIDs[1]:  game3ConfigString(gameConfigWOLLoginOffset_713BA0, -1),
	game3ConfigIDs[2]:  game3ConfigString(gameConfigWOLPasswordOffset_713C54, -1),
	game3ConfigIDs[3]:  parseGameConfigMode_4A7B40,
	game3ConfigIDs[4]:  game3ConfigNumber(gameConfigTeamCountOffset_713DD8),
	game3ConfigIDs[5]:  game3ConfigString(gameConfigTeam1NameOffset_713C38, -1),
	game3ConfigIDs[6]:  game3ConfigString(gameConfigTeam2NameOffset_713C60, -1),
	game3ConfigIDs[7]:  game3ConfigNumber(gameConfigLadderOffset_713BB0),
	game3ConfigIDs[8]:  parseGameConfigStartCoordinates_4A7C60,
	game3ConfigIDs[9]:  game3ConfigNumber(gameConfigServerIndexOffset_713DCC),
	game3ConfigIDs[10]: game3ConfigString(gameConfigChatServerOffset_713BB4, 128),
	game3ConfigIDs[11]: game3ConfigNumber(gameConfigQuadrantOffset_713C50),
}

func game3ConfigString(off uintptr, limit int) game3ConfigEntry {
	return func(s *byte) int32 {
		if s == nil {
			return 0
		}
		text := alloc.GoString(s)
		if limit >= 0 && len(text) > limit {
			return 0
		}
		dst := memmap.Slice(0x5D4594, off)
		copy(dst[:len(text)+1], text)
		dst[len(text)] = 0
		return 1
	}
}

func game3ConfigNumber(off uintptr) game3ConfigEntry {
	return func(s *byte) int32 {
		if s == nil {
			return 0
		}
		value, _ := server.ParseCRTDecimal32(alloc.GoString(s))
		*memmap.PtrUint32(0x5D4594, off) = uint32(value)
		return 1
	}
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

func parseGameConfigStartCoordinates_4A7C60(s *byte) int32 {
	if s == nil {
		return 0
	}
	startY := memmap.PtrUint32(0x5D4594, gameConfigStartYOffset_713DD4)
	startX := memmap.PtrUint32(0x5D4594, gameConfigStartXOffset_713DD0)
	*startY = 0
	*startX = 0

	// These delimiters differ between the original first and second tokens.
	tokens := legacyByteTokens{next: s}
	if p := tokens.take(",\t\r\n"); p != nil {
		value, _ := server.ParseCRTDecimal32(alloc.GoString(p))
		*startX = uint32(value)
	}
	if p := tokens.take(" \t\r\n"); p != nil {
		value, _ := server.ParseCRTDecimal32(alloc.GoString(p))
		*startY = uint32(value)
	}
	return int32(bool2int(*startX != 0 && *startY != 0))
}

func SetColorSelectionUseDefaults_4A7A60(value int) {
	legacyWords.colorSelectionUseDefaults_5B0D7C = legacyUint32(value)
}
