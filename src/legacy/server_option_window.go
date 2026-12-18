package legacy

import (
	"context"
	"image"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const (
	serverOptionLadderLabelID               = 10210
	serverOptionsResourceNamesOffset_5A6AE0 = 129760 // GAME.EXE 0x45757F looks up the window file by language.
	serverOptionNameEntryID                 = 10101
	serverOptionMapListID                   = 10114
	serverOptionModeButtonID                = 10119
	serverOptionModeListID                  = 10120
	serverOptionScoreLimitID                = 10134
	serverOptionTimeLimitID                 = 10135
	serverOptionResetRulesButtonID          = 10141
)

var serverOptionProcC, serverOptionKeyC, serverOptionDrawC unsafe.Pointer
var serverOptionsAutoAssignTipC, serverOptionsTeamDamageTipC unsafe.Pointer

func Nox_xxx_guiServerOptsLoad_457500() { openServerOptionsWindow_457500() }

func openServerOptionsWindow_457500() int {
	if EscapeMenuVisible_446360() != 0 {
		return 1
	}
	if serverWindows.options != nil {
		Nox_xxx_clientPlaySoundSpecial_452D80(231, 100)
		Nox_xxx_guiServerOptionsTryHide_4574D0()
		return 1
	}
	if noxflags.HasGame(noxflags.GameHost) {
		SetServerOptionsDirty_459D50(1)
		if legacyWords.serverOptionRulesNeedInit_5A6A78 != 0 {
			intrusiveListClear425760(serverOptionsRuleNotes_6D3B58)
		}
	}
	render := GetClient().R2()
	language := int32(GetServer().S().Strings().Lang())
	if int32(render.FontHeight(render.GetFonts().AsFont(nil))) > 10 {
		language = 2
	}
	if language < 0 || language >= 9 {
		language = 0
	}
	resource := alloc.GoString((*byte)(*memmap.PtrPtr(0x587000, serverOptionsResourceNamesOffset_5A6AE0+4*uintptr(language))))
	initializer := serverOptionEventCallback
	if serverOptionProcC != nil {
		initializer = gui.WrapFuncC(serverOptionProcC)
	}
	root := Nox_new_window_from_file(resource, initializer)
	if root != nil && serverOptionProcC != nil {
		root.SetMessageProcC(serverOptionProcC)
	}
	serverWindows.options = root
	if root == nil {
		return 0
	}
	render.SetTabWidth(100)
	root.SetPos(image.Pt(int(int32(clientDisplayStorageNative.width)-int32(root.SizeVal.X)-10), 0))
	if serverOptionKeyC != nil {
		root.SetInputProcC(serverOptionKeyC)
	} else {
		root.SetInputProc(func(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
			first, second := event.EventArgsC()
			return gui.RawEventResp(serverOptionWindowKey(event.EventCode(), first, second))
		})
	}
	if serverOptionDrawC != nil {
		root.SetDrawC(serverOptionDrawC)
	} else {
		root.SetDraw(drawServerOptionsFrame)
	}
	serverOptionsNameEntry_6D3D84 = root.ChildByID(serverOptionNameEntryID)
	children := &serverOptionChildren
	children.mapList_6D3D74 = root.ChildByID(serverOptionMapListID)
	children.mapListPanel_6D3D78 = root.ChildByID(10183)
	children.matchSettingsPanel_6D3D7C = root.ChildByID(10197)
	children.teamSettingsPanel_6D3D80 = root.ChildByID(10199)
	children.gamePanel_6D3D90 = root.ChildByID(10150)
	children.scoreLimitEntry_6D3D88 = root.ChildByID(serverOptionScoreLimitID)
	children.timeLimitEntry_6D3D8C = root.ChildByID(serverOptionTimeLimitID)
	children.generalGameOptionsPanel_6D3D9C = root.ChildByID(10153)
	installServerOptionTooltip(root.ChildByID(10331), serverOptionsAutoAssignTipC, "AutoAssignOnTT", "AutoAssignOffTT")
	installServerOptionTooltip(root.ChildByID(10333), serverOptionsTeamDamageTipC, "TeamDamageOnTT", "TeamDamageOffTT")

	panels := [...]*gui.Window{children.gamePanel_6D3D90, children.playersTab, children.generalGameOptionsPanel_6D3D9C,
		children.mapListPanel_6D3D78, children.matchSettingsPanel_6D3D7C, children.teamSettingsPanel_6D3D80}
	for _, panel := range panels {
		if panel != nil {
			panel.DrawData().Window = root
		}
	}
	for _, panel := range panels {
		if panel == nil {
			continue
		}
		if serverOptionProcC != nil {
			panel.SetMessageProcC(serverOptionProcC)
		} else {
			panel.SetMessageProc(serverOptionEventCallback)
		}
	}
	*memmap.PtrPtr(0x5D4594, serverOptionsTabImage1Offset_6D3CE4) = unsafe.Pointer(Nox_xxx_gLoadImg("UITabs1").C())
	serverOptionsTabImage2 = Nox_xxx_gLoadImg("UITabs2").C()
	serverOptionsTabImage3 = Nox_xxx_gLoadImg("UITabs3").C()
	slider, lit := Nox_xxx_gLoadImg("UISlider").C(), Nox_xxx_gLoadImg("UISliderLit").C()
	configureServerListScrollbar(children.mapListPanel_6D3D78, children.mapList_6D3D74, 10182, 10180, 10181, slider, lit)

	root.ChildByID(10160).DrawData().StateFlags |= 4
	settings := (*server.GameSettingsRecord)(selectGameSettingsRecord_4165D0(0))
	if noxflags.HasGame(noxflags.GameHost) {
		refreshGameSettings_4161E0()
	}
	refreshServerOptionControls_457B60(settings)
	sizeServerOptionModeList_457A10()
	if noxflags.HasGame(noxflags.GameHost) {
		copyGameSettingsRecord_4165F0(0, 1)
		selectGameSettingsRecord_4165D0(1)
	} else {
		team := root.ChildByID(10159)
		team.SetLocalizedText(func() string {
			return alloc.GoString16(loadLocalizedString("servopts.wnd:teams", serverOptionsStringsFile))
		})
		teamTooltip := func() string {
			return alloc.GoString16(loadLocalizedString("servopts.wnd:TeamTT", serverOptionsStringsFile))
		}
		sm := GetClient().Cli().Strings()
		team.DrawData().SetTooltip(sm, teamTooltip())
		team.TrackTextSources(sm, gui.TextSources{Tooltip: teamTooltip})
		root.ChildByID(10149).SetHidden(false)
		children.teamSettingsPanel_6D3D80.SetHidden(true)
		hideServerOptionRange(root, 10145, 10146, true)
	}
	if legacyWords.serverOptionRulesNeedInit_5A6A78 != 0 {
		if SoloQuestSelectionWord_4D6F30() != 0 || *legacyQuestStateWord(QuestModeSelectionOffset_750454) != 0 {
			ExecConsoleCmd(context.Background(), "execrul OTQuest.rul")
		} else if noxflags.HasEngine(noxflags.EngineNoRendering) {
			ExecConsoleCmd(context.Background(), "execrul server.rul")
		}
	}
	legacyWords.serverOptionRulesNeedInit_5A6A78 = 0
	return 1
}

func installServerOptionTooltip(win *gui.Window, callback unsafe.Pointer, active, inactive string) {
	if win == nil {
		return
	}
	if callback != nil {
		win.SetTooltipFunc(callback)
		return
	}
	win.SetTooltip(func(_ *gui.Window, draw *gui.WindowData, _ uintptr) {
		key := inactive
		if draw.StateFlags&4 != 0 {
			key = active
		}
		SetCursorTooltipUTF16_4776B0(loadLocalizedString(key, serverOptionsStringsFile))
	})
}

// RefreshLocalizedServerOptionLists remeasures the mode menu and updates
// populated rows after the game's translation table changes.
func RefreshLocalizedServerOptionLists() {
	root := serverWindows.options
	if root == nil {
		return
	}
	if modes := root.ChildByID(serverOptionModeListID); modes != nil {
		sizeServerOptionModeList_457A10()
		var row uintptr
		for _, mode := range serverOptionModeChoices_5A6A80 {
			if mode.hiddenFromList {
				continue
			}
			serverOptionText(modes, gui.EventListSetItemText, unsafe.Pointer(mode.localizedTitle()), row)
			row++
		}
	}
	refreshServerOptionMapRowsText(serverOptionChildren.mapList_6D3D74)
}
