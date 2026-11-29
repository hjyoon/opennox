package legacy

import (
	"unicode/utf16"
	"unsafe"

	"github.com/opennox/libs/console"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const centerMessageWords = 318

var (
	GetConsole          func() *console.Console
	centerMessageMemory = memmap.PtrOff
)

func printCenteredText445490(text *uint16) {
	if text == nil {
		return
	}
	index := clientItemStorageNative.centerMessageIndex + 1
	if index >= 3 {
		index = 0
	}
	clientItemStorageNative.centerMessageIndex = index
	offset := 644 * uintptr(index)
	destination := (*[centerMessageWords]uint16)(centerMessageMemory(0x5D4594, 823804+offset))
	alloc.StrCopyZero16P(destination[:], text)
	*(*uint32)(centerMessageMemory(0x5D4594, 824440+offset)) = gameFrame() + 4*gameFPS() + gameFPS()
	*(*byte)(centerMessageMemory(0x5D4594, 824444+offset)) = 0

	format := loadLocalizedString("systemmsg", `C:\NoxPost\src\Client\Gui\guimsg.c`)
	var message [512]uint16
	values := [...]formatValue{{text: unsafe.Pointer(text)}}
	formatWithArgs(&message[0], uintptr(len(message)-1), format, formatArguments{values: values[:]})
	GetConsole().Print(console.ColorRed, alloc.GoString16S(message[:]))
}

func Nox_xxx_printCentered_445490(text string) {
	units := append(utf16.Encode([]rune(text)), 0)
	printCenteredText445490(&units[0])
}
