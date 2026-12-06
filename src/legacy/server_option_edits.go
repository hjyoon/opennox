package legacy

import (
	"unsafe"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/ifs"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func removeMapRuleFile_57A9F0(mapName, filename string) bool {
	return ifs.Remove("maps\\"+mapName+"\\"+filename) == nil
}

func serverOptionListRow(win *gui.Window, index uintptr) *uint16 {
	return (*uint16)(alloc.PointerFromNativeWord(serverOptionEvent(win, gui.EventListGetItemText, index, 0)))
}

func resetSelectedServerRules() int32 {
	activeGameSettingsIndex_416580()
	settings := (*server.Settings2)(activeGameSettingsRecord_4165B0())
	index := int(serverOptionEvent(serverOptionChildren.mapList, 16404, 0, 0))
	line := serverOptionListRow(serverOptionChildren.mapList, uintptr(index))
	text, free := alloc.Make([]uint16{}, 256)
	defer free()
	if line != nil {
		copy(text[:255], unsafe.Slice(line, alloc.StrLenN(line, 255)))
	}
	row := uintptr(int32(index))
	serverOptionEvent(serverOptionChildren.mapList, 16398, row, 0)
	serverOptionEvent(serverOptionChildren.mapList, 16402, row, 0)
	serverOptionText(serverOptionChildren.mapList, 16397, unsafe.Pointer(&text[0]), ^uintptr(0))
	serverOptionEvent(serverOptionChildren.mapList, 16403, row, 0)
	removeMapRuleFile_57A9F0(settings.MapName(), "user.rul")
	loadMapRuleDefaults_57A1E0(settings, alloc.InternCString("user.rul"), nil, MapRulesFromMap|MapRulesFromInternet, settings.GameFlags)
	applyServerOptionLabels_459880(settings)
	SetServerOptionsDirty_459D50(1)
	return 1
}

func fillServerOptionModeList() {
	win := serverOptionChild(serverWindows.options, 10120)
	if win == nil {
		return
	}
	serverOptionEvent(win, gui.EventListClear, 0, 0)
	for _, mode := range serverOptionModes {
		if !mode.hidden {
			serverOptionText(win, gui.EventListAddText, unsafe.Pointer(mode.localizedTitle()), ^uintptr(0))
		}
	}
}

func changeServerOptionList(win *gui.Window, row uintptr) {
	switch win.ID() {
	case 10114:
		if int32(serverOptionEvent(win, gui.EventListGetSelection, 0, 0)) < 0 {
			return
		}
		name := readServerOptionMapName_458485(serverOptionListRow(win, row))
		settings := (*server.Settings2)(activeGameSettingsRecord_4165B0())
		settings.SetMapName(name)
		loadMapRuleDefaults_57A1E0(settings, alloc.InternCString("user.rul"), nil, MapRulesFromMap|MapRulesFromUser|MapRulesFromInternet, settings.GameFlags)
		applyServerOptionLabels_459880(settings)
		SetServerOptionsDirty_459D50(1)
	case 10120:
		settings := (*server.Settings2)(activeGameSettingsRecord_4165B0())
		modeButton := serverOptionChild(serverWindows.options, 10119)
		selected := int32(serverOptionEvent(win, gui.EventListGetSelection, 0, 0))
		data := (*gui.ScrollListBoxData)(win.WidgetData)
		if data == nil || selected < 0 || selected >= int32(data.ItemCount) {
			return
		}
		title := serverOptionListRow(win, row)
		mode := serverOptionModeForTitle(title)
		if mode == 0 {
			return
		}
		setServerOptionModeCaption(modeButton, noxflags.GameFlag(mode), ^uintptr(0))
		mask := uint16(noxflags.GameModeMask)
		oldMode := settings.GameFlags & mask
		settings.GameFlags = settings.GameFlags&^mask | mode
		if settings.GameFlags&mask != oldMode {
			rebuildServerOptionMapList_458230(int32(settings.GameFlags), memmap.PtrUint8(0x5D4594, serverOptionDefaultMapNameOffset_6D3DB0), true)
		}
		win.Hide()
		win.Capture(false)
		settings.ScoreLimit = uint16(gameModeScoreLimit_40A020(int16(settings.GameFlags)))
		settings.TimeLimitMinutes = gameModeTimeLimitMinutes_40A180(int16(settings.GameFlags))
		applyServerOptionLimits(settings)
		SetServerOptionsDirty_459D50(1)
		if noxflags.GameFlag(settings.GameFlags).Has(noxflags.GameModeQuest) {
			GetServer().S().Spells.EnableAll()
			GetServer().S().EnableAllEquipmentTypes_4537F0()
			resetSelectedServerRules()
		}
		showServerOptionQuestControls(int32(bool2int(noxflags.GameFlag(settings.GameFlags).Has(noxflags.GameModeQuest))))
	}
}

func changeServerOptionField(eventArg, id uintptr) int32 {
	win := serverOptionChild(serverWindows.options, uint(int32(id)))
	settings := (*server.Settings2)(activeGameSettingsRecord_4165B0())
	if win == nil {
		return 0
	}
	if uint16(eventArg) == 1 {
		if id == 10101 {
			win.DrawData().TextColorVal = clientRenderColors.white
		}
		return 1
	}
	text := (*uint16)(alloc.PointerFromNativeWord(serverOptionEvent(win, gui.EventEntryGetData, 0, 0)))
	if text == nil {
		return 1
	}
	var narrow [200]byte
	copyLegacyCString(narrow[:], text)
	if narrow[0] == 0 {
		return 1
	}
	name := alloc.GoStringS(narrow[:])
	switch id {
	case 10101:
		win.DrawData().TextColorVal = noxcolor.RGB5551Color(230, 165, 65).Color32()
		alloc.StrCopy(settings.MapAndServerName[server.SettingsMapNameSize:], name)
		setServerName_40A440(unsafe.Pointer(&settings.MapAndServerName[server.SettingsMapNameSize]))
	case 10134:
		value, _ := server.ParseCRTDecimal32(name)
		settings.ScoreLimit = uint16(max(value, 0))
		SetServerOptionsDirty_459D50(1)
	case 10135:
		value, _ := server.ParseCRTDecimal32(name)
		value = max(value, 0)
		if value > 255 {
			value = 255
			serverOptionIntText(win, 255, ^uintptr(0))
		}
		settings.TimeLimitMinutes = uint8(value)
		SetServerOptionsDirty_459D50(1)
	}
	return 1
}
