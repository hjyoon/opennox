package legacy

import (
	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func EscapeMenuButton(win *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
	sender, _ := event.EventArgsC()
	return gui.RawEventResp(handleEscapeMenuButton_445840(win, event.EventCode(), AsWindowP(alloc.PointerFromNativeWord(sender))))
}

func escapeMenuDescription(key string) string {
	return alloc.GoString16(loadLocalizedString(key, escapeMenuStringsFile))
}

func resumeCoopAfterAutosaveCancel_445BA0() { SetCoopPaused_413A00(0) }

func handleEscapeMenuButton_445840(root *gui.Window, event int, control *gui.Window) int {
	if event != 16391 {
		return 0
	}
	id := control.ID()
	Nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
	switch id {
	case 9001:
		ToggleEscapeMenu_445C40()
		SetCoopPaused_413A00(1)
		if !noxflags.HasGame(noxflags.GameModeCoop) || Nox_xxx_playerAnimCheck_4372B0() != 0 {
			LoadCoopAutosave_445B40()
		} else {
			message := escapeMenuDescription("GUIQuit.c:ReallyLoadMessage")
			title := escapeMenuDescription("SelChar.c:LoadLabel")
			OpenModalDialog_449A10(nil, title, message, 56,
				func() { LoadCoopAutosave_445B40() }, resumeCoopAfterAutosaveCancel_445BA0)
		}
	case 9002:
		if canAutoSaveFromEscapeMenu_445A81() {
			ToggleEscapeMenu_445C40()
			if noxflags.HasGame(noxflags.GameModeCoop) {
				SetCoopSaveSlotName_4DB130("AUTOSAVE")
				SetCoopSaveRequest_4DB170(true, nil, 0)
			}
		} else {
			legacyWindowChildByID(root, int32(id)).SetEnabled(false)
		}
	case 9003:
		ToggleEscapeMenu_445C40()
		if noxflags.HasGame(noxflags.GameModeCoop) {
			ShowCampaignSaveWindow_46D580()
		} else {
			RequestPlayerSave_41CE00()
		}
		if ClientConnectionResponsive_43C6E0() == 0 {
			RequestClientTimestampResync_43CF70()
		}
	case 9004:
		menu := escapeMenuWindow_69DF34
		menu.Capture(false)
		message := escapeMenuDescription("GUIQuit.c:ReallyQuitMessage")
		title := escapeMenuDescription("GUIQuit.c:ReallyQuitTitle")
		OpenModalDialog_449A10(menu, title, message, 56,
			func() { RequestClientQuit_4460C0(); ToggleEscapeMenu_445C40() }, func() { escapeMenuWindow_69DF34.Capture(true) })
	case 9005:
		ToggleEscapeMenu_445C40()
		showInGameOptions_4ADA40()
	case 9006:
		ToggleEscapeMenu_445C40()
	case 9007:
		if noxflags.HasGame(noxflags.GameHost) {
			player := lookupPlayerByNetCode417040(uint32(ClientPlayerNetCode()))
			handlePlayerConsoleAction_443E90(player, 0, nil)
		} else {
			Nox_xxx_netServerCmd_440950(0, "")
		}
		ToggleEscapeMenu_445C40()
	case 9008:
		ToggleEscapeMenu_445C40()
		openServerOptionsWindow_457500()
	case 9009:
		ToggleEscapeMenu_445C40()
		if noxflags.HasGame(noxflags.GameModeQuest) {
			openClientVoteWindow_48CB10(voteTopicSelectionMode_48CB55)
		} else {
			openClientVoteWindow_48CB10(server.VoteTypeArenaKick)
		}
	}
	if control != nil {
		control.DrawData().StateFlags &^= 2
	}
	return 0
}
