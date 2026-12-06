package legacy

import (
	"strconv"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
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

func applyServerOptionLimits(settings *server.Settings2) int32 {
	serverOptionIntText(serverOptionChildren.lessonLimit, int32(settings.ScoreLimit), 0)
	return int32(serverOptionIntText(serverOptionChildren.timeLimit, int32(settings.TimeLimitMinutes), 0))
}

func enableServerOptionRange(root *gui.Window, first, last uint, enabled bool) {
	for id := first; id <= last; id++ {
		serverOptionChild(root, id).SetEnabled(enabled)
	}
}

func refreshServerOptionControls(input *server.Settings2) int32 {
	name, free := alloc.Make([]uint16{}, 100)
	defer free()
	copyLegacyCString(name, (*byte)(serverNamePtr_40A4C0()))
	serverOptionText(serverOptionsNameEntry_6D3D84, gui.EventEntrySetText, unsafe.Pointer(&name[0]), 0)
	updateServerTeamCountLabel_459CD0()
	root := serverWindows.options
	id := uint(10119)
	if noxflags.HasGame(noxflags.GameModeChat) {
		id = 10122
	}
	serverOptionChild(root, id).Hide()

	var data *server.Settings2
	pane := serverOptionChildren.teamSettingsPanel_6D3D80
	if noxflags.HasGame(noxflags.GameHost) {
		pane.SetEnabled(true)
		if noxflags.HasGame(noxflags.GameModeChat) {
			source := (*server.Settings2)(gameSettingsRecordPointer_416590(1))
			mode := source.GameFlags & 0x17f0
			rebuildServerOptionMapList_458230(int32(mode), alloc.InternCString(source.MapName()), true)
			data = (*server.Settings2)(activeGameSettingsRecord_4165B0())
			data.GameFlags = mode | (data.GameFlags & 0xe80f)
			if privateChatTeamsEnabled_40A740() != 0 {
				pane.SetEnabled(false)
			} else if noxflags.HasGamePlay(noxflags.GameplayUseTeams) {
				serverOptionChild(pane, 10330).DrawData().StateFlags |= 4
			} else {
				enableServerOptionRange(pane, 10331, 10333, false)
			}
		} else {
			if noxflags.HasGamePlay(noxflags.GameplayUseTeams) {
				enableServerOptionRange(pane, 10330, 10331, false)
			} else {
				enableServerOptionRange(pane, 10330, 10333, false)
			}
			data = input
			rebuildServerOptionMapList_458230(int32(data.GameFlags), alloc.InternCString(data.MapName()), false)
		}
		serverOptionIntText(serverOptionChildren.lessonLimit, int32(uint16(gameModeScoreLimit_40A020(int16(data.GameFlags)))), 0)
		serverOptionIntText(serverOptionChildren.timeLimit, int32(gameModeTimeLimitMinutes_40A180(int16(data.GameFlags))), 0)
		updateServerSettingsLabels_4580E0(alloc.InternCString(data.MapName()))
	} else {
		serverOptionChild(root, 10161).SetEnabled(false)
		serverOptionChildren.generalGameOptionsPanel_6D3D9C.SetEnabled(false)
		serverOptionChildren.generalGameOptionsPanel_6D3D9C.Flags |= 8
		serverOptionChildren.matchSettingsPanel_6D3D7C.SetEnabled(true)
		enableServerOptionRange(serverOptionChildren.matchSettingsPanel_6D3D7C, 10134, 10135, false)
		serverOptionChild(root, 10141).Hide()
		data = input
		rebuildServerOptionMapList_458230(int32(data.GameFlags), alloc.InternCString(data.MapName()), false)
		applyServerOptionLimits(data)
	}
	if noxflags.HasGamePlay(noxflags.GameplayAutoAssignTeams) {
		serverOptionChild(pane, 10331).DrawData().StateFlags |= 4
	}
	if noxflags.HasGamePlay(noxflags.GameplayTeamDamage) {
		serverOptionChild(pane, 10333).DrawData().StateFlags |= 4
	}
	setServerOptionModeCaption(serverOptionChild(root, 10119), noxflags.GameFlag(data.GameFlags), 0)
	applyServerOptionLabels_459880(data)
	return showServerOptionQuestControls(int32(data.GameFlags >> 12 & 1))
}

func setServerOptionModeCaption(win *gui.Window, mode noxflags.GameFlag, value uintptr) uintptr {
	title := serverOptionModeTitle(mode)
	result := serverOptionText(win, 16385, unsafe.Pointer(title), value)
	win.TrackTextSources(nil, gui.TextSources{Caption: func() string {
		return Nox_xxx_guiServerOptionsGetGametypeName_4573C0(mode)
	}})
	return result
}

func showServerOptionQuestControls(value int32) int32 {
	enabled := value != 1
	controls := serverOptionChildren
	serverOptionChild(controls.matchSettingsPanel_6D3D7C, 10152).SetEnabled(enabled)
	serverOptionChild(controls.matchSettingsPanel_6D3D7C, 10141).SetEnabled(enabled)
	controls.lessonLimit.SetEnabled(enabled)
	controls.timeLimit.SetEnabled(enabled)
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

func sizeServerOptionModeList() {
	win := serverOptionChild(serverWindows.options, 10120)
	if win == nil {
		return
	}
	render := GetClient().R2()
	font := render.GetFonts().AsFont(win.DrawData().FontC())
	var widest, count int
	for _, mode := range serverOptionModes {
		if mode.hidden {
			continue
		}
		count++
		widest = max(widest, render.GetStringSizeWrapped(font, alloc.GoString16(mode.localizedTitle()), 0).X)
	}
	height := count*(render.FontHeight(font)+1) + 2
	width := widest + 7
	win.EndPos.Y = win.Off.Y + height
	win.SizeVal.Y = height
	win.SizeVal.X = width
	win.Off.X = win.EndPos.X - width
}
