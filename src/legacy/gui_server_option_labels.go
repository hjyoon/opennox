package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const (
	serverOptionsIndividualLadder = noxflags.GameFlag(0x4000)
	serverOptionsClanLadder       = noxflags.GameFlag(0x8000)
)

var serverLadderLabelFormat = alloc.InternCString16("%s %s")

func serverOptionsTextBuffer(offset uintptr) *uint16 {
	return (*uint16)(memmap.PtrOff(0x5D4594, offset))
}

func formatServerOptionLabel(dst, format *uint16, values ...formatValue) {
	formatWithArgs(dst, 0x3fffffff, format, formatArguments{values: values})
}

func putServerOptionsLabel(id uint, text *uint16) int32 {
	root := serverWindows.options
	var win *gui.Window
	if root == nil {
		win = GetClient().Cli().GUI.ChildByID(id)
	} else {
		win = root.ChildByID(id)
	}
	result := win.DispatchWindowMessage(gui.AsWindowPointerEvent(16385, unsafe.Pointer(text), ^uintptr(0)))
	if result == nil {
		return 0
	}
	return int32(result.EventRespC())
}

func updateServerLadderLabel() int32 {
	text := serverOptionsTextBuffer(1045700)
	switch {
	case noxflags.HasGame(serverOptionsIndividualLadder):
		kind := loadLocalizedString("Servopts.wnd:Individual", serverOptionsStringsFile)
		ladder := loadLocalizedString("Servopts.wnd:Ladder", serverOptionsStringsFile)
		formatServerOptionLabel(text, serverLadderLabelFormat, formatValue{text: unsafe.Pointer(ladder)}, formatValue{text: unsafe.Pointer(kind)})
	case noxflags.HasGame(serverOptionsClanLadder):
		kind := loadLocalizedString("Servopts.wnd:Clan", serverOptionsStringsFile)
		ladder := loadLocalizedString("Servopts.wnd:Ladder", serverOptionsStringsFile)
		formatServerOptionLabel(text, serverLadderLabelFormat, formatValue{text: unsafe.Pointer(ladder)}, formatValue{text: unsafe.Pointer(kind)})
	default:
		formatServerOptionLabel(text, loadLocalizedString("WindowDir:Empty", serverOptionsStringsFile))
	}
	return putServerOptionsLabel(10210, text)
}

func updateServerSettingsLabels(name *byte) int32 {
	settings := serverOptionsTextBuffer(1045968)
	formatServerOptionLabel(settings, loadLocalizedString("SettingsMsg", serverOptionsStringsFile), formatValue{text: unsafe.Pointer(name)})
	mode := serverOptionsTextBuffer(1046096)
	if noxflags.HasGame(noxflags.GameModeChat) {
		formatServerOptionLabel(mode, loadLocalizedString("GameType", serverOptionsStringsFile))
	} else {
		title := serverOptionModeTitle(noxflags.GetGame())
		file := alloc.GoString((*byte)(memmap.PtrOff(0x587000, 131072)))
		formatServerOptionLabel(mode, loadLocalizedString("GameTypeIs", file), formatValue{text: unsafe.Pointer(title)})
	}
	message := serverOptionsTextBuffer(1046224)
	if noxflags.HasGame(noxflags.GameHost) {
		formatServerOptionLabel(message, loadLocalizedString("GoMessage", serverOptionsStringsFile))
	} else {
		formatServerOptionLabel(message, loadLocalizedString("OptsMessage", serverOptionsStringsFile))
	}
	putServerOptionsLabel(10121, settings)
	putServerOptionsLabel(10118, mode)
	return putServerOptionsLabel(10117, message)
}

func updateServerTeamCountLabel_459CD0() int32 {
	if serverWindows.options == nil {
		return 0
	}
	var count uint8
	if PrivateChatTeamsEnabled_40A740() != 0 || noxflags.HasGame(serverOptionsClanLadder) {
		count = uint8(RegisteredTeamCount_417DE0())
	} else {
		count = uint8(GetServer().S().Teams.Count())
	}
	text := serverOptionsTextBuffer(1046364)
	formatServerOptionLabel(text, loadLocalizedString("NumTeamsMsg", serverOptionsStringsFile), formatValue{number: int32(count)})
	return putServerOptionsLabel(10110, text)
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
