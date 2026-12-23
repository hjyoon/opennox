package legacy

import (
	"strconv"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func serverOptionIntText(win *gui.Window, value int32, sentinel uintptr) uintptr {
	text, free := alloc.Make([]uint16{}, 16)
	defer free()
	alloc.StrCopy16(text, strconv.FormatInt(int64(value), 10))
	return serverOptionText(win, gui.EventEntrySetText, unsafe.Pointer(&text[0]), sentinel)
}

// applyServerOptionLimits_457460 displays the score and time limits from PE32
// settings offsets 0x36 and 0x38. GAME.EXE PE32 file offset 0x57460.
func applyServerOptionLimits_457460(settings *server.GameSettingsRecord) int32 {
	serverOptionIntText(serverOptionChildren.scoreLimitEntry_6D3D88, int32(settings.ScoreLimit), 0)
	return int32(serverOptionIntText(serverOptionChildren.timeLimitEntry_6D3D8C, int32(settings.TimeLimitMinutes), 0))
}

func enableServerOptionRange(root *gui.Window, first, last uint, enabled bool) {
	for id := first; id <= last; id++ {
		serverOptionChild(root, id).SetEnabled(enabled)
	}
}

// refreshServerOptionControls_457B60 loads the settings into the host or
// remote client controls. GAME.EXE PE32 file offset 0x57B60.
func refreshServerOptionControls_457B60(input *server.GameSettingsRecord) int32 {
	name, free := alloc.Make([]uint16{}, 100)
	defer free()
	copyLegacyCString(name, (*byte)(serverNamePtr_40A4C0()))
	serverOptionText(serverOptionsNameEntry_6D3D84, gui.EventEntrySetText, unsafe.Pointer(&name[0]), 0)
	updateServerTeamCountLabel_459CD0()
	children := &serverOptionChildren
	id := uint(serverOptionModeButtonID)
	if noxflags.HasGame(noxflags.GameModeChat) {
		id = 10122
	}
	serverOptionChild(serverWindows.options, id).Hide()

	var data *server.GameSettingsRecord
	if noxflags.HasGame(noxflags.GameHost) {
		children.teamSettingsPanel_6D3D80.SetEnabled(true)
		if noxflags.HasGame(noxflags.GameModeChat) {
			source := (*server.GameSettingsRecord)(gameSettingsRecordPointer_416590(1))
			mode := source.GameFlags & 0x17f0
			rebuildServerOptionMapList_458230(int32(mode), alloc.InternCString(source.MapName()), true)
			data = (*server.GameSettingsRecord)(activeGameSettingsRecord_4165B0())
			data.GameFlags = mode | (data.GameFlags & 0xe80f)
			// GAME.EXE 00457C58 reads the team pane after the map messages.
			pane := children.teamSettingsPanel_6D3D80
			if privateChatTeamsEnabled_40A740() != 0 {
				pane.SetEnabled(false)
			} else if noxflags.HasGamePlay(noxflags.GameplayUseTeams) {
				serverOptionChild(pane, 10330).DrawData().StateFlags |= 4
			} else {
				enableServerOptionRange(pane, 10331, 10333, false)
			}
		} else {
			if noxflags.HasGamePlay(noxflags.GameplayUseTeams) {
				enableServerOptionRange(children.teamSettingsPanel_6D3D80, 10330, 10331, false)
			} else {
				enableServerOptionRange(children.teamSettingsPanel_6D3D80, 10330, 10333, false)
			}
			data = input
			rebuildServerOptionMapList_458230(int32(data.GameFlags), alloc.InternCString(data.MapName()), false)
		}
		serverOptionIntText(children.scoreLimitEntry_6D3D88, int32(uint16(gameModeScoreLimit_40A020(int16(data.GameFlags)))), 0)
		serverOptionIntText(children.timeLimitEntry_6D3D8C, int32(gameModeTimeLimitMinutes_40A180(int16(data.GameFlags))), 0)
		updateServerSettingsLabels_4580E0(alloc.InternCString(data.MapName()))
	} else {
		serverOptionChild(serverWindows.options, 10161).SetEnabled(false)
		children.generalGameOptionsPanel_6D3D9C.SetEnabled(false)
		children.generalGameOptionsPanel_6D3D9C.Flags |= 8
		children.matchSettingsPanel_6D3D7C.SetEnabled(true)
		enableServerOptionRange(children.matchSettingsPanel_6D3D7C, serverOptionScoreLimitID, serverOptionTimeLimitID, false)
		serverOptionChild(serverWindows.options, serverOptionResetRulesButtonID).Hide()
		data = input
		rebuildServerOptionMapList_458230(int32(data.GameFlags), alloc.InternCString(data.MapName()), false)
		applyServerOptionLimits_457460(data)
		// GAME.EXE 00457E62 shows the ladder label only in Westwood mode.
		if ConnectionMode_43AF70() == 1 {
			serverOptionChild(serverWindows.options, serverOptionLadderLabelID).Show()
			updateServerLadderLabel_457FE0()
		}
	}
	if noxflags.HasGamePlay(noxflags.GameplayAutoAssignTeams) {
		serverOptionChild(children.teamSettingsPanel_6D3D80, 10331).DrawData().StateFlags |= 4
	}
	if noxflags.HasGamePlay(noxflags.GameplayTeamDamage) {
		serverOptionChild(children.teamSettingsPanel_6D3D80, 10333).DrawData().StateFlags |= 4
	}
	setServerOptionModeCaption(serverOptionChild(serverWindows.options, serverOptionModeButtonID), noxflags.GameFlag(data.GameFlags), 0)
	applyServerOptionLabels_459880(data)
	return showServerOptionQuestControls_457F30(int32(data.GameFlags >> 12 & 1))
}

func setServerOptionModeCaption(win *gui.Window, mode noxflags.GameFlag, value uintptr) uintptr {
	title := serverOptionModeTitle_4573C0(mode)
	result := serverOptionText(win, gui.EventStaticTextSetText, unsafe.Pointer(title), value)
	trackServerOptionModeCaption(win, mode)
	return result
}

func trackServerOptionModeCaption(win *gui.Window, mode noxflags.GameFlag) {
	win.TrackTextSources(nil, gui.TextSources{Caption: func() string {
		return Nox_xxx_guiServerOptionsGetGametypeName_4573C0(mode)
	}})
}

// showServerOptionQuestControls_457F30 updates the limits, rule buttons and
// map controls for Quest. GAME.EXE PE32 file offset 0x57F30.
func showServerOptionQuestControls_457F30(value int32) int32 {
	enabled := value != 1
	controls := serverOptionChildren
	serverOptionChild(controls.matchSettingsPanel_6D3D7C, 10152).SetEnabled(enabled)
	serverOptionChild(controls.matchSettingsPanel_6D3D7C, serverOptionResetRulesButtonID).SetEnabled(enabled)
	controls.scoreLimitEntry_6D3D88.SetEnabled(enabled)
	controls.timeLimitEntry_6D3D8C.SetEnabled(enabled)
	root := serverWindows.options
	if value == 1 {
		if win := serverOptionChild(root, 10122); win != nil && !win.GetFlags().IsHidden() {
			win.Hide()
		}
	}
	win := serverOptionChild(root, 10183)
	if win == nil {
		return -2
	}
	win.SetHidden(value != 0)
	return 0
}

// sizeServerOptionModeList_457A10 fits six displayed rows and measures every
// title in the original table, including Quest. GAME.EXE PE32 offset 0x57A10.
func sizeServerOptionModeList_457A10() {
	win := serverOptionChild(serverWindows.options, serverOptionModeListID)
	if win == nil {
		return
	}
	render := GetClient().R2()
	font := render.GetFonts().AsFont(win.DrawData().FontC())
	var widest int
	for _, text := range serverOptionModeTitlesForCatalog(false) {
		title := alloc.String16Units(text)
		size := measureWrappedUTF16_43F840(render, font, title, 0, noxrender.TextPlain)
		widest = max(widest, size.X)
	}
	const displayedRows = 6
	height := displayedRows*(render.FontHeight(font)+1) + 2
	width := widest + 7
	win.EndPos.Y = win.Off.Y + height
	win.SizeVal.Y = height
	win.SizeVal.X = width
	win.Off.X = win.EndPos.X - width
}
