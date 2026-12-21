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
	centerMessageBase                   = 0x5D4594
	centerMessageSlotCount              = 3
	centerMessageSlotSize               = 0x284
	centerMessageTextCapacity           = 318
	centerMessageSlotsOffset_69D790     = 0x69D790 - centerMessageBase
	centerMessageEmptyTextOffset_69DF20 = 0x69DF20 - centerMessageBase
	centerMessageConsoleStringsFile     = `C:\NoxPost\src\Client\Gui\guimsg.c`
)

// centerMessageSlot is the PE32 record indexed at GAME.EXE 004454BD.
type centerMessageSlot struct {
	text            [centerMessageTextCapacity]uint16 // +0x000. UTF-16 text copied at 004454C5.
	expirationFrame uint32                            // +0x27C. The unsigned frame gate at 00445581 reads this word.
	reserved        byte                              // +0x280. Cleared at 0044546D and 00445504.
	_               [3]byte
}

var (
	_ = [1]struct{}{}[unsafe.Sizeof(centerMessageSlot{})-centerMessageSlotSize]
	_ = [1]struct{}{}[unsafe.Offsetof(centerMessageSlot{}.expirationFrame)-(0x69DA0C-0x69D790)]
	_ = [1]struct{}{}[unsafe.Offsetof(centerMessageSlot{}.reserved)-(0x69DA10-0x69D790)]
)

type centerMessageTranslation struct {
	id   strman.ID
	file string
}

var (
	GetConsole           func() *console.Console
	centerMessageMemory  = memmap.PtrOff
	centerMessageSources [centerMessageSlotCount]centerMessageTranslation
)

func centerMessageSlotAt_69D790(memory func(uintptr, uintptr) unsafe.Pointer, index uint32) *centerMessageSlot {
	return (*centerMessageSlot)(memory(centerMessageBase, centerMessageSlotsOffset_69D790+centerMessageSlotSize*uintptr(index)))
}

func printCenteredText445490(text *uint16) {
	printCenteredTextFromSource_445490(text, centerMessageTranslation{})
}

func printLocalizedCenterMessage(key, file string) {
	translation := centerMessageTranslation{id: strman.ID(key), file: file}
	printCenteredTextFromSource_445490(loadLocalizedString(key, file), translation)
}

func printOriginalLocalizedCenterMessage_445490(key, file string) {
	translation := centerMessageTranslation{id: strman.ID(key), file: file}
	printCenteredTextFromSource_445490(loadOriginalLocalizedString_40F1D0(key, file), translation)
}

// printCenteredTextFromSource_445490 advances the three-slot notification ring
// and echoes the original text to the console. GAME.EXE PE32 offset 0x045490.
func printCenteredTextFromSource_445490(text *uint16, translation centerMessageTranslation) {
	if text == nil {
		return
	}
	slotIndex := clientItemStorageNative.newestCenterMessageSlot_69DF1C + 1
	if slotIndex >= centerMessageSlotCount {
		slotIndex = 0
	}
	clientItemStorageNative.newestCenterMessageSlot_69DF1C = slotIndex
	centerMessageSources[slotIndex] = translation
	slot := centerMessageSlotAt_69D790(centerMessageMemory, slotIndex)
	alloc.StrCopyZero16P(slot.text[:], text)
	frame, framesPerSecond := gameFrame(), gameFPS()
	slot.expirationFrame = frame + 5*framesPerSecond
	slot.reserved = 0

	format := loadOriginalLocalizedString_40F1D0("systemmsg", centerMessageConsoleStringsFile)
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
	PrintCenteredMessageUTF16_445490(&units[0], source)
}

// PrintCenteredMessageUTF16_445490 publishes an existing WCHAR message buffer.
// GAME.EXE PE32 file offset 0x045490.
func PrintCenteredMessageUTF16_445490(text *uint16, source strman.ID) {
	printCenteredTextFromSource_445490(text, centerMessageTranslation{id: source, file: clientDecodeStringsFile})
}

// RefreshLocalizedCenterMessages updates the text of active HUD notices in place.
func RefreshLocalizedCenterMessages(sm *strman.StringManager) {
	for index, translation := range centerMessageSources {
		if translation.id == "" {
			continue
		}
		slot := centerMessageSlotAt_69D790(centerMessageMemory, uint32(index))
		if slot.expirationFrame < gameFrame() {
			continue
		}
		if localized, ok := sm.GetVariantInFile(translation.id, translation.file); ok {
			alloc.StrCopyZero16(slot.text[:], localized.Str)
		}
	}
}
