package legacy

import (
	"context"
	"image"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

const (
	serverOptionLadderLabelID      = 10210
	serverOptionNameEntryID        = 10101
	serverOptionMapListID          = 10114
	serverOptionModeButtonID       = 10119
	serverOptionModeListID         = 10120
	serverOptionScoreLimitID       = 10134
	serverOptionTimeLimitID        = 10135
	serverOptionResetRulesButtonID = 10141
	serverOptionGoButtonID         = 10145
	serverOptionCancelButtonID     = 10146
	serverOptionOKButtonID         = 10149
	serverOptionTeamPanelID        = 10199
)

var serverOptionsWindowFiles_5A6AE0 = serverOptionWindowFiles{regular: "servopts.wnd", tall: "lservopt.wnd"}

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
	resource := serverOptionsWindowFiles_5A6AE0.forLanguage(serverOptionWindowLanguage())
	if resource == "" {
		resource = serverOptionsWindowFiles_5A6AE0.regular
	}
	root := Nox_new_window_from_file(resource, serverOptionEventCallback)
	serverWindows.options = root
	if root == nil {
		return 0
	}
	GetClient().R2().SetTabWidth(100)
	root.SetPos(image.Pt(int(int32(clientDisplayStorageNative.width)-int32(root.SizeVal.X)-10), 0))
	root.SetInputProc(serverOptionWindowInput)
	root.SetDraw(drawServerOptionsFrame_458500)
	serverOptionsNameEntry_6D3D84 = root.ChildByID(serverOptionNameEntryID)
	children := &serverOptionChildren
	children.mapList_6D3D74 = root.ChildByID(serverOptionMapListID)
	children.mapListPanel_6D3D78 = root.ChildByID(10183)
	children.matchSettingsPanel_6D3D7C = root.ChildByID(10197)
	children.teamSettingsPanel_6D3D80 = root.ChildByID(serverOptionTeamPanelID)
	children.gamePanel_6D3D90 = root.ChildByID(10150)
	children.scoreLimitEntry_6D3D88 = root.ChildByID(serverOptionScoreLimitID)
	children.timeLimitEntry_6D3D8C = root.ChildByID(serverOptionTimeLimitID)
	children.generalGameOptionsPanel_6D3D9C = root.ChildByID(10153)
	installServerOptionTooltip(root.ChildByID(10331), showServerAutoAssignTooltip_457AA0)
	installServerOptionTooltip(root.ChildByID(10333), showServerTeamDamageTooltip_457B00)

	panels := [...]*gui.Window{children.gamePanel_6D3D90, children.playersTab, children.generalGameOptionsPanel_6D3D9C,
		children.mapListPanel_6D3D78, children.matchSettingsPanel_6D3D7C, children.teamSettingsPanel_6D3D80}
	for _, panel := range panels {
		if panel != nil {
			panel.DrawData().Window = root
		}
	}
	for _, panel := range panels {
		panel.SetMessageProc(serverOptionEventCallback)
	}
	*memmap.PtrPtr(0x5D4594, serverOptionsTabImage1Offset_6D3CE4) = unsafe.Pointer(Nox_xxx_gLoadImg("UITabs1").C())
	serverOptionsTabImage2 = Nox_xxx_gLoadImg("UITabs2").C()
	serverOptionsTabImage3 = Nox_xxx_gLoadImg("UITabs3").C()
	slider, lit := Nox_xxx_gLoadImg("UISlider").C(), Nox_xxx_gLoadImg("UISliderLit").C()
	configureServerListScrollbar(children.mapListPanel_6D3D78, children.mapList_6D3D74, 10182, 10180, 10181, slider, lit)

	root.ChildByID(serverOptionGameTabID).DrawData().StateFlags |= 4
	settings := (*server.GameSettingsRecord)(selectGameSettingsRecord_4165D0(0))
	if noxflags.HasGame(noxflags.GameHost) {
		refreshGameSettings_4161E0()
	}
	loadServerOptionModeTitles_457410()
	refreshServerOptionControls_457B60(settings)
	sizeServerOptionModeList_457A10()
	if noxflags.HasGame(noxflags.GameHost) {
		copyGameSettingsRecord_4165F0(0, 1)
		selectGameSettingsRecord_4165D0(1)
	} else {
		configureGuestServerOptionControls_45790D()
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

// configureGuestServerOptionControls_45790D labels the Teams tab, then shows
// the guest buttons in the current options window. GAME.EXE PE32 offset 0x5790D.
func configureGuestServerOptionControls_45790D() {
	tab := serverOptionChild(serverWindows.options, serverOptionServerTabID)
	caption := func() string {
		return GetServer().S().OriginalLocalizedText_40F1D0("servopts.wnd:teams", serverOptionsStringsFile)
	}
	tab.DispatchWindowMessage(&gui.StaticTextSetText{Str: caption(), Val: -1})
	tooltip := func() string {
		return GetServer().S().OriginalLocalizedText_40F1D0("servopts.wnd:TeamTT", serverOptionsStringsFile)
	}
	text := tooltip()
	catalog := GetClient().Cli().Strings()
	tab.DrawData().SetTooltip(catalog, text)
	tab.TrackTextSources(catalog, gui.TextSources{Caption: caption, Tooltip: tooltip})
	serverOptionChild(serverWindows.options, serverOptionOKButtonID).Show()
	serverOptionChildren.teamSettingsPanel_6D3D80.Hide()
	hideServerOptionRange(serverWindows.options, serverOptionGoButtonID, serverOptionCancelButtonID, true)
}

func installServerOptionTooltip(win *gui.Window, show func(flags uint32)) {
	win.SetTooltip(func(_ *gui.Window, draw *gui.WindowData, _ uintptr) {
		show(draw.StateFlags)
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
		titles := loadServerOptionModeTitles_457410()
		sizeServerOptionModeList_457A10()
		var row uintptr
		for i, mode := range serverOptionModeChoices_5A6A80 {
			if mode.hiddenFromList {
				continue
			}
			serverOptionText(modes, gui.EventListSetItemText, unsafe.Pointer(titles[i]), row)
			row++
		}
	}
	refreshServerOptionMapRowsText(serverOptionChildren.mapList_6D3D74)
}
