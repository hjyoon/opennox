package legacy

import (
	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func serverOptionEventCallback(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
	first, second := event.EventArgsC()
	return gui.RawEventResp(handleServerOptionEvent_4585D0(event.EventCode(), first, second))
}

// handleServerOptionEvent_4585D0 dispatches server options widget messages.
// GAME.EXE PE32 offset 0x585D0.
func handleServerOptionEvent_4585D0(event int, firstWord, secondWord uintptr) int32 {
	switch event {
	case gui.EventWindowFocus:
		return 0
	case gui.EventControlFocusChanged:
		return applyServerOptionEntryEdit_4585FF(firstWord, secondWord)
	case gui.EventControlActivated:
		pressServerOptionButton_45878B(AsWindowP(alloc.PointerFromNativeWord(firstWord)))
	case gui.EventListSelection:
		list := AsWindowP(alloc.PointerFromNativeWord(firstWord))
		switch list.ID() {
		case serverOptionMapListID:
			selectServerOptionMap_458F79(list, secondWord)
		case serverOptionModeListID:
			selectServerOptionMode_458E55(list, secondWord)
		}
	}
	return 1
}

// pressServerOptionButton_45878B plays the activation sound before handling
// the control ID. GAME.EXE PE32 offset 0x5878B.
func pressServerOptionButton_45878B(button *gui.Window) {
	id := button.ID()
	Nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
	switch id {
	case serverOptionModeButtonID:
		// 00458D7D reads the current options window after the sound call.
		modes := serverOptionChild(serverWindows.options, serverOptionModeListID)
		modes.SetHidden(false)
		modes.Capture(true)
		modes.ShowModal()
		fillServerOptionModeList_4596A0()
	case 10122:
		enable := button.DrawData().StateFlags&4 != 0
		if !noxflags.HasGame(noxflags.GameIndividualLadder | noxflags.GameClanLadder) {
			serverOptionChildren.mapListPanel_6D3D78.SetEnabled(enable)
			serverOptionChildren.matchSettingsPanel_6D3D7C.SetEnabled(enable)
		}
		SetServerOptionsDirty_459D50(1)
	case serverOptionResetRulesButtonID:
		resetSelectedServerMapRules_459700()
	case serverOptionGoButtonID:
		applyServerOptionsFromWindow_458A46()
	case serverOptionCancelButtonID:
		settings := (*server.GameSettingsRecord)(activeGameSettingsRecord_4165B0())
		if noxflags.HasGame(noxflags.GameModeChat) {
			if int16(settings.GameFlags) < 0 {
				GetServer().TeamsRemoveActive(true)
			}
			settings.GameFlags &= 0x3fff
		}
		closeServerOptionsWindow_4597E0(false)
	case serverOptionOKButtonID:
		closeServerOptionsWindow_4597E0(false)
	case 10152:
		openAdvancedServerOptions((*server.GameSettingsRecord)(gameSettingsRecordPointer_416590(1)))
	case serverOptionServerTabID, serverOptionGameTabID:
		switchServerOptionPanel_4587E9(button, id == serverOptionServerTabID)
	case serverOptionAccessTabID, serverOptionPlayersTabID:
		selectServerOptionTab_4593B0(int32(id - serverOptionGameTabID))
	case serverOptionGeneralTabID:
		selectServerOptionTab_4593B0(serverOptionGeneralTab)
	case 10330:
		toggleServerOptionUseTeams_458C3E()
	case 10331:
		if noxflags.HasGamePlay(noxflags.GameplayAutoAssignTeams) {
			noxflags.UnsetGamePlay(noxflags.GameplayAutoAssignTeams)
			Nox_xxx_toggleAllTeamFlags_418690(1)
		} else {
			Nox_xxx_toggleAllTeamFlags_418690(0)
			enableTeamAutoAssign_418390()
		}
	case 10332:
		TeamAutoAssign4181F0(true)
	case 10333:
		if noxflags.HasGamePlay(noxflags.GameplayTeamDamage) {
			noxflags.UnsetGamePlay(noxflags.GameplayTeamDamage)
		} else {
			noxflags.SetGamePlay(noxflags.GameplayTeamDamage)
		}
	}
}

func toggleServerOptionUseTeams_458C3E() {
	enabling := !noxflags.HasGamePlay(noxflags.GameplayUseTeams)
	if enabling {
		Nox_xxx_wndGuiTeamCreate_4185B0()
		if noxflags.HasGamePlay(noxflags.GameplayAutoAssignTeams) {
			TeamAutoAssign4181F0(false)
		} else {
			Nox_xxx_toggleAllTeamFlags_418690(1)
		}
	} else {
		Nox_xxx_toggleAllTeamFlags_418690(0)
		GetServer().TeamsRemoveActive(true)
	}
	// GAME.EXE 00458C5A and 00458CA8 read the panel after the team updates.
	enableServerOptionRange(serverOptionChildren.teamSettingsPanel_6D3D80, 10331, 10333, enabling)
}

func refreshServerOptionsFromRecord_459C30() int32 {
	settings := (*server.GameSettingsRecord)(gameSettingsRecordPointer_416590(server.GameSettingsOptionsRecordIndex))
	applyServerFilterSettings(settings)
	if serverWindows.options == nil {
		return 0
	}
	applyServerOptionLabels_459880(settings)
	refreshOpenAdvancedServerOptions_4BDF70(settings)
	rebuildServerOptionMapListFromRecord(int32(settings.GameFlags), settings, false)
	applyServerOptionLimits_457460(settings)
	if ConnectionMode_43AF70() == 1 {
		updateServerLadderLabel_457FE0()
	}
	return int32(setServerOptionModeCaption(serverOptionChild(serverWindows.options, serverOptionModeButtonID), noxflags.GameFlag(settings.GameFlags), 0))
}
