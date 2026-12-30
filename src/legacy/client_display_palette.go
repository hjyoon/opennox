package legacy

import (
	"unsafe"

	noxcolor "github.com/opennox/libs/color"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

// The team material table at 00594548 points to the live client palette.
var teamRenderColorWords_594548 = [...]*uint32{
	server.TeamNone:   &clientRenderColors.white,
	server.TeamRed:    &clientRenderColors.lightRed,
	server.TeamBlue:   &clientRenderColors.skyBlue,
	server.TeamGreen:  &clientRenderColors.lightGreen,
	server.TeamCyan:   &clientRenderColors.blue,
	server.TeamYellow: &clientRenderColors.yellow,
	server.TeamViolet: &clientRenderColors.darkRed,
	server.TeamBlack:  &clientRenderColors.black,
	server.TeamWhite:  &clientRenderColors.white,
	server.TeamOrange: &clientRenderColors.orange,
}

func teamRenderColor_418D50(team *server.Team) *uint32 {
	if team == nil || int(team.ColorInd) >= len(teamRenderColorWords_594548) {
		return nil
	}
	return teamRenderColorWords_594548[team.ColorInd]
}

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
		&clientRenderColors.black,
		memmap.PtrUint32(0x852978, defaultDarkGrayColorOffset_85297C),
		memmap.PtrUint32(0x85B3FC, DefaultGrayColorOffset_85B7B8),
		memmap.PtrUint32(0x5D4594, defaultLightGrayColorOffset_84EA00),
		&clientRenderColors.white,
		&clientRenderColors.darkRed,
		memmap.PtrUint32(0x85B3FC, DefaultRedColorOffset_85B7A8),
		&clientRenderColors.lightRed,
		memmap.PtrUint32(0x85B3FC, DefaultDarkGreenColorOffset_85B7D4),
		&worldWordStorage.clientHighlightColor_853BAC,
		&clientRenderColors.lightGreen,
		memmap.PtrUint32(0x85B3FC, defaultDarkBlueColorOffset_85B7AC),
		&clientRenderColors.blue,
		&clientRenderColors.skyBlue,
		&clientRenderColors.orange,
		&clientRenderColors.yellow,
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

// SelectionRingColor_4773C0 reads the live palette word chosen by the cosmetic roll.
func SelectionRingColor_4773C0(hostile bool, roll int) uint32 {
	if hostile {
		if roll == 0 {
			return clientRenderColors.darkRed
		}
		return memmap.Uint32(0x85B3FC, DefaultRedColorOffset_85B7A8)
	}
	switch roll {
	case 0:
		return clientRenderColors.white
	case 1:
		return clientRenderColors.skyBlue
	default:
		return clientRenderColors.blue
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
