package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func serverOptionEventCallback(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
	first, second := event.EventArgsC()
	return gui.RawEventResp(handleServerOptionEvent(event.EventCode(), first, second))
}

func handleServerOptionEvent(event int, first, second uintptr) int32 {
	switch event {
	case 23:
		return 0
	case 16387:
		return changeServerOptionField(first, second)
	case 16391:
		pressServerOptionButton(AsWindowP(alloc.PointerFromNativeWord(first)))
	case 16400:
		changeServerOptionList(AsWindowP(alloc.PointerFromNativeWord(first)), second)
	}
	return 1
}

func pressServerOptionButton(button *gui.Window) {
	id := button.ID()
	root := serverWindows.options
	Nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
	switch id {
	case 10119:
		modes := serverOptionChild(root, 10120)
		modes.SetHidden(false)
		modes.Capture(true)
		modes.ShowModal()
		fillServerOptionModeList()
	case 10122:
		enable := button.DrawData().StateFlags&4 != 0
		if !noxflags.HasGame(noxflags.GameIndividualLadder | noxflags.GameClanLadder) {
			serverOptionChildren.mapPanel.SetEnabled(enable)
			serverOptionChildren.matchSettingsPanel_6D3D7C.SetEnabled(enable)
		}
		SetServerOptionsDirty_459D50(1)
	case 10141:
		resetSelectedServerRules()
	case 10145:
		applyServerOptionsFromWindow()
	case 10146:
		settings := (*server.Settings2)(activeGameSettingsRecord_4165B0())
		if noxflags.HasGame(noxflags.GameModeChat) {
			if int16(settings.GameFlags) < 0 {
				GetServer().TeamsRemoveActive(true)
			}
			settings.GameFlags &= 0x3fff
		}
		closeServerOptionsWindow_4597E0(false)
	case 10149:
		closeServerOptionsWindow_4597E0(false)
	case 10152:
		openAdvancedServerOptions((*server.Settings2)(gameSettingsRecordPointer_416590(1)))
	case 10159, 10160:
		switchServerOptionPanel(button, id == 10159)
	case 10161, 10162:
		selectServerOptionTab_4593B0(int32(id - 10160))
	case 10163:
		selectServerOptionTab_4593B0(0)
	case 10330:
		panel := serverOptionChildren.teamSettingsPanel_6D3D80
		if noxflags.HasGamePlay(noxflags.GameplayUseTeams) {
			Nox_xxx_toggleAllTeamFlags_418690(0)
			GetServer().TeamsRemoveActive(true)
			enableServerOptionRange(panel, 10331, 10333, false)
		} else {
			Nox_xxx_wndGuiTeamCreate_4185B0()
			if noxflags.HasGamePlay(noxflags.GameplayAutoAssignTeams) {
				TeamAutoAssign4181F0(false)
			} else {
				Nox_xxx_toggleAllTeamFlags_418690(1)
			}
			enableServerOptionRange(panel, 10331, 10333, true)
		}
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

func refreshServerOptionsFromLive_459C30() int32 {
	settings := (*server.Settings2)(gameSettingsRecordPointer_416590(1))
	applyServerFilterSettings(settings)
	if serverWindows.options == nil {
		return 0
	}
	applyServerOptionLabels(settings)
	refreshOpenAdvancedServerOptions(settings)
	updateServerOptionMapList(int32(settings.GameFlags), alloc.InternCString(settings.MapName()), false)
	applyServerOptionLimits(settings)
	name := serverOptionModeTitle(noxflags.GameFlag(settings.GameFlags))
	return int32(serverOptionText(serverOptionChild(serverWindows.options, 10119), 16385, unsafe.Pointer(name), 0))
}
