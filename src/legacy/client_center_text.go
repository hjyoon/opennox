package legacy

import (
	"unicode/utf16"
	"unsafe"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const (
	centerMessageBase                         = 0x5D4594
	centerMessageCount                        = 3
	centerMessageWords                        = 318
	centerMessageStride                       = 0x284
	centerMessageTextOffset_69D790            = 0x69D790 - centerMessageBase
	centerMessageExpirationFrameOffset_69DA0C = 0x69DA0C - centerMessageBase
	centerMessageTrailingByteOffset_69DA10    = 0x69DA10 - centerMessageBase
)

var (
	GetConsole           func() *console.Console
	centerMessageMemory  = memmap.PtrOff
	centerMessageSources [centerMessageCount]strman.ID
)

func printCenteredText445490(text *uint16) {
	printCenteredTextFromSource_445490(text, "")
}

func printCenteredTextFromSource_445490(text *uint16, source strman.ID) {
	if text == nil {
		return
	}
	index := clientItemStorageNative.centerMessageIndex + 1
	if index >= centerMessageCount {
		index = 0
	}
	clientItemStorageNative.centerMessageIndex = index
	centerMessageSources[index] = source
	offset := centerMessageStride * uintptr(index)
	destination := (*[centerMessageWords]uint16)(centerMessageMemory(centerMessageBase, centerMessageTextOffset_69D790+offset))
	alloc.StrCopyZero16P(destination[:], text)
	*(*uint32)(centerMessageMemory(centerMessageBase, centerMessageExpirationFrameOffset_69DA0C+offset)) = gameFrame() + 4*gameFPS() + gameFPS()
	*(*byte)(centerMessageMemory(centerMessageBase, centerMessageTrailingByteOffset_69DA10+offset)) = 0

	format := loadLocalizedString("systemmsg", `C:\NoxPost\src\Client\Gui\guimsg.c`)
	var message [512]uint16
	values := [...]formatValue{{text: unsafe.Pointer(text)}}
	formatWithArgs(&message[0], uintptr(len(message)-1), format, formatArguments{values: values[:]})
	GetConsole().Print(console.ColorRed, alloc.GoString16S(message[:]))
}

func Nox_xxx_printCentered_445490(text string) {
	PrintCenteredMessage_445490(text, "")
}

// PrintCenteredMessage_445490 keeps the string-table ID alongside the existing
// HUD slot. A blank ID marks a message supplied as literal text.
func PrintCenteredMessage_445490(text string, source strman.ID) {
	units := append(utf16.Encode([]rune(text)), 0)
	printCenteredTextFromSource_445490(&units[0], source)
}

// RefreshLocalizedCenterMessages updates the text of active HUD notices in place.
func RefreshLocalizedCenterMessages(sm *strman.StringManager) {
	for index, source := range centerMessageSources {
		if source == "" {
			continue
		}
		offset := centerMessageStride * uintptr(index)
		expires := (*uint32)(centerMessageMemory(centerMessageBase, centerMessageExpirationFrameOffset_69DA0C+offset))
		if *expires < gameFrame() {
			continue
		}
		destination := (*[centerMessageWords]uint16)(centerMessageMemory(centerMessageBase, centerMessageTextOffset_69D790+offset))
		alloc.StrCopyZero16(destination[:], sm.GetStringInFile(source, "cdecode.c"))
	}
}
