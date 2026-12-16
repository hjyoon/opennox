package legacy

import (
	"unsafe"

	noxcolor "github.com/opennox/libs/color"

	"github.com/opennox/opennox/v1/common/memmap"
)

const (
	defaultDarkGrayColorOffset_85297C   = 0x85297C - 0x852978
	defaultLightGrayColorOffset_84EA00  = 0x84EA00 - 0x5D4594
	DefaultRedColorOffset_85B7A8        = 0x85B7A8 - 0x85B3FC
	DefaultDarkGreenColorOffset_85B7D4  = 0x85B7D4 - 0x85B3FC
	defaultDarkBlueColorOffset_85B7AC   = 0x85B7AC - 0x85B3FC
	defaultPaleYellowColorOffset_852978 = 0

	// 004A9604 publishes the first pointer in the PE32 table of 17 colors.
	defaultRenderColorRefsOffset_85B480 = 0x85B480 - 0x85B3FC
	defaultRenderColorCount             = 17
)

// GAME.EXE 004A9604 through 004A96A4 bind each list color index to a live word.
func defaultRenderColorWords() [defaultRenderColorCount]*uint32 {
	return [defaultRenderColorCount]*uint32{
		&clientRenderColors.black, // 0085B7B4.
		memmap.PtrUint32(0x852978, defaultDarkGrayColorOffset_85297C),
		memmap.PtrUint32(0x85B3FC, DefaultGrayColorOffset_85B7B8),
		memmap.PtrUint32(0x5D4594, defaultLightGrayColorOffset_84EA00),
		&clientRenderColors.white,  // 0083C8C0.
		&clientRenderColors.violet, // 0084EB10, dark red.
		memmap.PtrUint32(0x85B3FC, DefaultRedColorOffset_85B7A8),
		&clientRenderColors.red, // 0084C9E4, light red.
		memmap.PtrUint32(0x85B3FC, DefaultDarkGreenColorOffset_85B7D4),
		&worldWordStorage.clientHighlightColor_853BAC,
		&clientRenderColors.green, // 00852990, light green.
		memmap.PtrUint32(0x85B3FC, defaultDarkBlueColorOffset_85B7AC),
		&clientRenderColors.cyan,   // 0085B470, blue.
		&clientRenderColors.blue,   // 0085B7D0, sky blue.
		&clientRenderColors.orange, // 00852984.
		&clientRenderColors.yellow, // 0084C9E0.
		memmap.PtrUint32(0x852978, defaultPaleYellowColorOffset_852978),
	}
}

// InitializeDefaultRenderColors_4A94A0 initializes the colors, then publishes
// their references at PE32 address 0085B480 in the same order.
func InitializeDefaultRenderColors_4A94A0(colors [defaultRenderColorCount]noxcolor.RGBA5551) {
	words := defaultRenderColorWords()
	for index, color := range colors {
		*words[index] = color.Color32()
	}
	for index, word := range words {
		*memmap.PtrPtr(0x85B3FC, defaultRenderColorRefsOffset_85B480+4*uintptr(index)) = unsafe.Pointer(word)
	}
}

// DefaultListBoxColor_85B480 is shared by the list insertion at 004A3AE8 and
// roster recoloring at 00457208. Read the current reference and its color.
func DefaultListBoxColor_85B480(index int) (uint32, bool) {
	if index < 0 || index >= defaultRenderColorCount {
		return 0, false
	}
	word := *memmap.PtrPtr(0x85B3FC, defaultRenderColorRefsOffset_85B480+4*uintptr(index))
	if word == nil {
		// Roster and native widget callers can read the backing words before video startup.
		return *defaultRenderColorWords()[index], true
	}
	return *(*uint32)(word), true
}
