package legacy

import (
	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func EscapeMenuButton(win *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
	sender, _ := event.EventArgsC()
	return gui.RawEventResp(handleEscapeMenuButton(win, event.EventCode(), AsWindowP(alloc.PointerFromNativeWord(sender))))
}

func escapeMenuDescription(key string) string {
	return alloc.GoString16(loadLocalizedString(key, escapeMenuStringsFile))
}

func handleEscapeMenuButton(root *gui.Window, event int, control *gui.Window) int {
	if event != 16391 {
		return 0
	}
	id := control.ID()
	Nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
	switch id {
	case 9001:
		Sub_445C40()
		SetCoopPaused_413A00(1)
		if !noxflags.HasGame(noxflags.GameModeCoop) || Nox_xxx_playerAnimCheck_4372B0() != 0 {
			Sub_445B40()
		} else {
			message := escapeMenuDescription("GUIQuit.c:ReallyLoadMessage")
			title := escapeMenuDescription("SelChar.c:LoadLabel")
			Nox_xxx_dialogMsgBoxCreate_449A10(nil, title, message, 56,
				func() { Sub_445B40() }, func() { SetCoopPaused_413A00(0) })
		}
	case 9002:
		if quitMenuCanAutoSave445830() {
			Sub_445C40()
			if noxflags.HasGame(noxflags.GameModeCoop) {
				Nox_setSaveFileName_4DB130("AUTOSAVE")
				Sub_4DB170(true, nil, 0)
			}
		} else {
			legacyWindowChildByID(root, int32(id)).SetEnabled(false)
		}
	case 9003:
		Sub_445C40()
		if noxflags.HasGame(noxflags.GameModeCoop) {
			ShowCampaignSaveWindow_46D580()
		} else {
			Nox_xxx_netSavePlayer_41CE00()
		}
		if Sub_43C6E0() == 0 {
			Sub_43CF70()
		}
	case 9004:
		menu := quitMenuWindow
		menu.Capture(false)
		message := escapeMenuDescription("GUIQuit.c:ReallyQuitMessage")
		title := escapeMenuDescription("GUIQuit.c:ReallyQuitTitle")
		Nox_xxx_dialogMsgBoxCreate_449A10(menu, title, message, 56,
			func() { Nox_client_quit_4460C0(); Sub_445C40() }, func() { quitMenuWindow.Capture(true) })
	case 9005:
		Sub_445C40()
		showInGameOptions()
	case 9006:
		Sub_445C40()
	case 9007:
		if noxflags.HasGame(noxflags.GameHost) {
			player := lookupPlayerByNetCode417040(uint32(ClientPlayerNetCode()))
			handleClientConsole(player, 0, nil)
		} else {
			Nox_xxx_netServerCmd_440950(0, "")
		}
		Sub_445C40()
	case 9008:
		Sub_445C40()
		openServerOptionsWindow()
	case 9009:
		Sub_445C40()
		if noxflags.HasGame(noxflags.GameModeQuest) {
			openClientVoteWindow_48CB10(4)
		} else {
			openClientVoteWindow_48CB10(0)
		}
	}
	if control != nil {
		control.DrawData().Field0 &^= 2
	}
	return 0
}
