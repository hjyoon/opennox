package legacy

import (
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

func wolGameModeLabel(flags noxflags.GameFlag) *uint16 {
	const source = `C:\NoxPost\src\client\shell\noxworld.c`
	for _, choice := range [...]struct {
		flags noxflags.GameFlag
		id    string
	}{
		{noxflags.GameModeQuest, "Quest"},
		{noxflags.GameModeCTF, "CTF"},
		{noxflags.GameModeElimination, "Highlander"},
		{noxflags.GameModeKOTR, "KotR"},
		{noxflags.GameModeFlagBall, "Flagball"},
		{noxflags.GameModeChat, "Chat"},
	} {
		if flags.Has(choice.flags) {
			return loadLocalizedString(choice.id, source)
		}
	}
	return loadLocalizedString("Arena", source)
}

func compareWOLModeLabels(first, second *uint16) int32 {
	// Mode labels are interned and their ordering uses ordinal UTF-16.
	for offset := uintptr(0); ; offset += 2 {
		left := *(*uint16)(unsafe.Add(unsafe.Pointer(first), offset))
		right := *(*uint16)(unsafe.Add(unsafe.Pointer(second), offset))
		if left == 0 || left != right {
			return int32(left) - int32(right)
		}
	}
}
