package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type game3ConfigEntry func(*byte) int32

var game3ConfigCallbacks = map[unsafe.Pointer]game3ConfigEntry{
	game3ConfigIDs[0]:  game3ConfigString(1308644, -1),
	game3ConfigIDs[1]:  game3ConfigString(1308172, -1),
	game3ConfigIDs[2]:  game3ConfigString(1308352, -1),
	game3ConfigIDs[3]:  game3ConfigEnum4A7B40,
	game3ConfigIDs[4]:  game3ConfigNumber(1308740),
	game3ConfigIDs[5]:  game3ConfigString(1308324, -1),
	game3ConfigIDs[6]:  game3ConfigString(1308364, -1),
	game3ConfigIDs[7]:  game3ConfigNumber(1308188),
	game3ConfigIDs[8]:  game3ConfigPair4A7C60,
	game3ConfigIDs[9]:  game3ConfigNumber(1308728),
	game3ConfigIDs[10]: game3ConfigString(1308192, 128),
	game3ConfigIDs[11]: game3ConfigNumber(1308348),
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

func game3ConfigEnum4A7B40(s *byte) int32 {
	if s == nil {
		return 0
	}
	for i := uintptr(0); ; i++ {
		name := *memmap.PtrPtr(0x587000, 171856+8*i)
		if name == nil {
			return 1
		}
		if compareLegacyStringBytes(name, unsafe.Pointer(s), -1) == 0 {
			*memmap.PtrUint32(0x5D4594, 1308184) = *memmap.PtrUint32(0x587000, 171860+8*i)
			return 1
		}
	}
}

func game3ConfigPair4A7C60(s *byte) int32 {
	if s == nil {
		return 0
	}
	second := memmap.PtrUint32(0x5D4594, 1308736)
	first := memmap.PtrUint32(0x5D4594, 1308732)
	*second = 0
	*first = 0

	// These delimiters differ between the original first and second tokens.
	tokens := legacyByteTokens{next: s}
	if p := tokens.take(",\t\r\n"); p != nil {
		value, _ := server.ParseCRTDecimal32(alloc.GoString(p))
		*first = uint32(value)
	}
	if p := tokens.take(" \t\r\n"); p != nil {
		value, _ := server.ParseCRTDecimal32(alloc.GoString(p))
		*second = uint32(value)
	}
	return int32(bool2int(*first != 0 && *second != 0))
}

func SetColorSelectionUseDefaults_4A7A60(value int) {
	legacyWords.colorSelectionUseDefaults_5B0D7C = legacyUint32(value)
}
