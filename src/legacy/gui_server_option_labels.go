package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

var serverLadderLabelFormat = alloc.InternCString16("%s %s")

const (
	serverOptionMapCaptionOffset_6D3B64      = 0x6D3B64 - 0x5D4594
	serverOptionGameTypeCaptionOffset_6D3BE4 = 0x6D3BE4 - 0x5D4594
	serverOptionCommandHintOffset_6D3C64     = 0x6D3C64 - 0x5D4594
)

func serverOptionsTextBuffer(offset uintptr) *uint16 {
	return (*uint16)(memmap.PtrOff(0x5D4594, offset))
}

func formatServerOptionLabel(dst, format *uint16, values ...formatValue) {
	formatWithArgs(dst, 0x3fffffff, format, formatArguments{values: values})
}

func putServerOptionsLabel(id uint, resolve func() *uint16) int32 {
	root := serverWindows.options
	var win *gui.Window
	if root == nil {
		win = GetClient().Cli().GUI.ChildByID(id)
	} else {
		win = root.ChildByID(id)
	}
	result := win.DispatchWindowMessage(gui.AsWindowPointerEvent(16385, unsafe.Pointer(resolve()), ^uintptr(0)))
	win.TrackTextSources(nil, gui.TextSources{StaticText: func() string {
		return alloc.GoString16(resolve())
	}})
	if result == nil {
		return 0
	}
	return int32(result.EventRespC())
}

// updateServerLadderLabel_457FE0 uses the current game flags to format the Westwood label.
func updateServerLadderLabel_457FE0() int32 {
	return putServerOptionsLabel(serverOptionLadderLabelID, func() *uint16 {
		const serverOptionLadderCaptionOffset_6D3A58 = 0x6D3A58 - 0x5D4594
		text := serverOptionsTextBuffer(serverOptionLadderCaptionOffset_6D3A58)
		switch {
		case noxflags.HasGame(noxflags.GameIndividualLadder):
			kind := loadLocalizedString("Servopts.wnd:Individual", serverOptionsStringsFile)
			ladder := loadLocalizedString("Servopts.wnd:Ladder", serverOptionsStringsFile)
			formatServerOptionLabel(text, serverLadderLabelFormat, formatValue{text: unsafe.Pointer(ladder)}, formatValue{text: unsafe.Pointer(kind)})
		case noxflags.HasGame(noxflags.GameClanLadder):
			kind := loadLocalizedString("Servopts.wnd:Clan", serverOptionsStringsFile)
			ladder := loadLocalizedString("Servopts.wnd:Ladder", serverOptionsStringsFile)
			formatServerOptionLabel(text, serverLadderLabelFormat, formatValue{text: unsafe.Pointer(ladder)}, formatValue{text: unsafe.Pointer(kind)})
		default:
			formatServerOptionLabel(text, loadLocalizedString("WindowDir:Empty", serverOptionsStringsFile))
		}
		return text
	})
}

// updateServerSettingsLabels_4580E0 formats the map, game type and command
// hint labels. GAME.EXE PE32 file offset 0x580E0.
func updateServerSettingsLabels_4580E0(name *byte) int32 {
	var mapName *byte
	if name != nil {
		mapName = alloc.InternCString(alloc.GoString(name))
	}
	putServerOptionsLabel(10121, func() *uint16 {
		text := serverOptionsTextBuffer(serverOptionMapCaptionOffset_6D3B64)
		formatServerOptionLabel(text, loadLocalizedString("SettingsMsg", serverOptionsStringsFile), formatValue{text: unsafe.Pointer(mapName)})
		return text
	})
	putServerOptionsLabel(10118, func() *uint16 {
		text := serverOptionsTextBuffer(serverOptionGameTypeCaptionOffset_6D3BE4)
		if noxflags.HasGame(noxflags.GameModeChat) {
			formatServerOptionLabel(text, loadLocalizedString("GameType", serverOptionsStringsFile))
		} else {
			title := serverOptionModeTitle_4573C0(noxflags.GetGame())
			file := alloc.GoString((*byte)(memmap.PtrOff(0x587000, 131072)))
			formatServerOptionLabel(text, loadLocalizedString("GameTypeIs", file), formatValue{text: unsafe.Pointer(title)})
		}
		return text
	})
	return putServerOptionsLabel(10117, func() *uint16 {
		text := serverOptionsTextBuffer(serverOptionCommandHintOffset_6D3C64)
		key := "OptsMessage"
		if noxflags.HasGame(noxflags.GameHost) {
			key = "GoMessage"
		}
		formatServerOptionLabel(text, loadLocalizedString(key, serverOptionsStringsFile))
		return text
	})
}

func updateServerTeamCountLabel_459CD0() int32 {
	if serverWindows.options == nil {
		return 0
	}
	return putServerOptionsLabel(10110, func() *uint16 {
		var count uint8
		if PrivateChatTeamsEnabled_40A740() != 0 || noxflags.HasGame(noxflags.GameClanLadder) {
			count = uint8(RegisteredTeamCount_417DE0())
		} else {
			count = uint8(GetServer().S().Teams.Count())
		}
		text := serverOptionsTextBuffer(1046364)
		formatServerOptionLabel(text, loadLocalizedString("NumTeamsMsg", serverOptionsStringsFile), formatValue{number: int32(count)})
		return text
	})
}

func RefreshServerTeamCountLabel_459CD0() { updateServerTeamCountLabel_459CD0() }

// The head is returned by address at the native settings boundary.
var serverOptionsRuleNotes_6D3B58 = func() *intrusiveListNode425760 {
	head, _ := alloc.New(intrusiveListNode425760{})
	intrusiveListClear425760(head)
	return head
}()

func ServerOptionsRuleNotes_459870() unsafe.Pointer {
	return unsafe.Pointer(serverOptionsRuleNotes_6D3B58)
}
