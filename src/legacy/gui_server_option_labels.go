package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

var serverLadderLabelFormat = alloc.InternCString16("%s %s")

const (
	serverOptionMapCaptionID                 = 10121
	serverOptionGameTypeCaptionID            = 10118
	serverOptionCommandHintID                = 10117
	serverOptionTeamCountCaptionID           = 10110
	serverOptionLadderCaptionOffset_6D3A58   = 0x6D3A58 - 0x5D4594
	serverOptionMapCaptionOffset_6D3B64      = 0x6D3B64 - 0x5D4594
	serverOptionGameTypeCaptionOffset_6D3BE4 = 0x6D3BE4 - 0x5D4594
	serverOptionCommandHintOffset_6D3C64     = 0x6D3C64 - 0x5D4594
	serverOptionTeamCountOffset_6D3CF0       = 0x6D3CF0 - 0x5D4594
)

func serverOptionsTextBuffer(offset uintptr) *uint16 {
	return (*uint16)(memmap.PtrOff(0x5D4594, offset))
}

func formatServerOptionLabel(dst, format *uint16, values ...formatValue) {
	formatWithArgs(dst, 0x3fffffff, format, formatArguments{values: values})
}

func putServerOptionsLabel(win *gui.Window, text *uint16, resolve func() *uint16) int32 {
	result := serverOptionText(win, gui.EventStaticTextSetText, unsafe.Pointer(text), ^uintptr(0))
	win.TrackTextSources(nil, gui.TextSources{StaticText: func() string {
		return alloc.GoString16(resolve())
	}})
	return int32(result)
}

// updateServerLadderLabel_457FE0 captures the Westwood label before loading
// its strings. GAME.EXE PE32 file offset 0x57FE0.
func updateServerLadderLabel_457FE0() int32 {
	win := serverOptionChild(serverWindows.options, serverOptionLadderLabelID)
	resolve := func() *uint16 {
		text := serverOptionsTextBuffer(serverOptionLadderCaptionOffset_6D3A58)
		var kindKey string
		switch {
		case noxflags.HasGame(noxflags.GameIndividualLadder):
			kindKey = "Servopts.wnd:Individual"
		case noxflags.HasGame(noxflags.GameClanLadder):
			kindKey = "Servopts.wnd:Clan"
		default:
			formatServerOptionLabel(text, loadOriginalLocalizedString_40F1D0("WindowDir:Empty", serverOptionsStringsFile))
			return text
		}
		kind := loadOriginalLocalizedString_40F1D0(kindKey, serverOptionsStringsFile)
		ladder := loadOriginalLocalizedString_40F1D0("Servopts.wnd:Ladder", serverOptionsStringsFile)
		formatServerOptionLabel(text, serverLadderLabelFormat, formatValue{text: unsafe.Pointer(ladder)}, formatValue{text: unsafe.Pointer(kind)})
		return text
	}
	return putServerOptionsLabel(win, resolve(), resolve)
}

// updateServerSettingsLabels_4580E0 formats the map, game type and command
// hint labels. GAME.EXE PE32 file offset 0x580E0.
func updateServerSettingsLabels_4580E0(name *byte) int32 {
	return updateServerSettingsLabels(func() *byte {
		if name == nil {
			return nil
		}
		return alloc.InternCString(alloc.GoString(name))
	})
}

func updateServerSettingsLabelsFromRecord(settings *server.GameSettingsRecord) int32 {
	return updateServerSettingsLabels(func() *byte {
		return alloc.InternCString(settings.MapName())
	})
}

// formatServerOptionMapCaption_458104 fills the map caption from its resolved
// format and the name to display. GAME.EXE PE32 file offset 0x58104.
func formatServerOptionMapCaption_458104(format *uint16, mapName *byte) *uint16 {
	text := serverOptionsTextBuffer(serverOptionMapCaptionOffset_6D3B64)
	formatServerOptionLabel(text, format, formatValue{text: unsafe.Pointer(mapName)})
	return text
}

func updateServerSettingsLabels(readMapName func() *byte) int32 {
	mapFormat := loadOriginalLocalizedString_40F1D0("SettingsMsg", serverOptionsStringsFile)
	// 00458104 reads the name through the caller's pointer after localization.
	// Keep that name for later language changes.
	mapName := readMapName()
	mapLabel := formatServerOptionMapCaption_458104(mapFormat, mapName)
	resolveMap := func() *uint16 {
		return formatServerOptionMapCaption_458104(loadOriginalLocalizedString_40F1D0("SettingsMsg", serverOptionsStringsFile), mapName)
	}
	resolveMode := func() *uint16 {
		text := serverOptionsTextBuffer(serverOptionGameTypeCaptionOffset_6D3BE4)
		if noxflags.HasGame(noxflags.GameModeChat) {
			formatServerOptionLabel(text, loadOriginalLocalizedString_40F1D0("GameType", serverOptionsStringsFile))
		} else {
			title := serverOptionModeTitle_4573C0(noxflags.GetGame())
			formatServerOptionLabel(text, loadOriginalLocalizedString_40F1D0("GameTypeIs", serverOptionsStringsFile), formatValue{text: unsafe.Pointer(title)})
		}
		return text
	}
	resolveHint := func() *uint16 {
		text := serverOptionsTextBuffer(serverOptionCommandHintOffset_6D3C64)
		key := "OptsMessage"
		if noxflags.HasGame(noxflags.GameHost) {
			key = "GoMessage"
		}
		formatServerOptionLabel(text, loadOriginalLocalizedString_40F1D0(key, serverOptionsStringsFile))
		return text
	}
	// 004581B8 has formatted all three buffers when it looks up the first
	// control. Each later send uses the live root and its current buffer.
	modeLabel, hintLabel := resolveMode(), resolveHint()
	putServerOptionsLabel(serverOptionChild(serverWindows.options, serverOptionMapCaptionID), mapLabel, resolveMap)
	putServerOptionsLabel(serverOptionChild(serverWindows.options, serverOptionGameTypeCaptionID), modeLabel, resolveMode)
	return putServerOptionsLabel(serverOptionChild(serverWindows.options, serverOptionCommandHintID), hintLabel, resolveHint)
}

// updateServerTeamCountLabel_459CD0 formats the team count before finding the
// current label. GAME.EXE PE32 file offset 0x59CD0.
func updateServerTeamCountLabel_459CD0() int32 {
	if serverWindows.options == nil {
		return 0
	}
	resolve := func() *uint16 {
		var count uint8
		if PrivateChatTeamsEnabled_40A740() != 0 || noxflags.HasGame(noxflags.GameClanLadder) {
			count = uint8(RegisteredTeamCount_417DE0())
		} else {
			count = uint8(GetServer().S().Teams.Count())
		}
		text := serverOptionsTextBuffer(serverOptionTeamCountOffset_6D3CF0)
		formatServerOptionLabel(text, loadOriginalLocalizedString_40F1D0("NumTeamsMsg", serverOptionsStringsFile), formatValue{number: int32(count)})
		return text
	}
	text := resolve()
	return putServerOptionsLabel(serverOptionChild(serverWindows.options, serverOptionTeamCountCaptionID), text, resolve)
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
