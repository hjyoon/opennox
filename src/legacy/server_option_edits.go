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

// resetSelectedServerMapRules_459700 restores the selected row's default color
// and removes its override before reloading the map rules. GAME.EXE PE32 offset 0x59700.
func resetSelectedServerMapRules_459700() int32 {
	activeGameSettingsIndex_416580()
	settings := (*server.GameSettingsRecord)(activeGameSettingsRecord_4165B0())
	selected := int32(serverOptionEvent(serverOptionChildren.mapList_6D3D74, gui.EventListGetSelection, 0, 0))
	if selected >= 0 {
		row := uintptr(selected)
		// GAME.EXE reloads the current list after each message.
		if rowText := serverOptionListRow(serverOptionChildren.mapList_6D3D74, row); rowText != nil {
			var text [256]uint16
			copyLegacyCString(text[:], rowText)
			serverOptionEvent(serverOptionChildren.mapList_6D3D74, gui.EventListDeleteItem, row, 0)
			serverOptionEvent(serverOptionChildren.mapList_6D3D74, gui.EventListSetInsertIndex, row, 0)
			serverOptionText(serverOptionChildren.mapList_6D3D74, gui.EventListAddText, unsafe.Pointer(&text[0]), ^uintptr(0))
			serverOptionEvent(serverOptionChildren.mapList_6D3D74, gui.EventListSetSelection, row, 0)
		}
	}
	removeMapRuleFile_57A9F0(settings.MapName(), "user.rul")
	loadMapRuleDefaults_57A1E0(settings, alloc.InternCString("user.rul"), nil, MapRulesFromMap|MapRulesFromInternet, settings.GameFlags)
	applyServerOptionLabels_459880(settings)
	SetServerOptionsDirty_459D50(1)
	return 1
}

// fillServerOptionModeList_4596A0 appends the localized modes in table order
// and skips Quest. GAME.EXE PE32 offset 0x596A0.
func fillServerOptionModeList_4596A0() {
	list := serverOptionChild(serverWindows.options, serverOptionModeListID)
	if list == nil {
		return
	}
	serverOptionEvent(list, gui.EventListClear, 0, 0)
	titles := serverOptionModeTitlesForCatalog(false)
	for i, mode := range serverOptionModeChoices_5A6A80 {
		if titles[i] == nil {
			break
		}
		if !mode.hiddenFromList {
			serverOptionText(list, gui.EventListAddText, unsafe.Pointer(titles[i]), ^uintptr(0))
		}
	}
}

// selectServerOptionMap_458F79 checks selection, then uses the row from the
// event to update the map and apply its rules. GAME.EXE PE32 offset 0x58F79.
func selectServerOptionMap_458F79(list *gui.Window, eventRow uintptr) {
	if int32(serverOptionEvent(list, gui.EventListGetSelection, 0, 0)) < 0 {
		return
	}
	rowText := serverOptionListRow(list, eventRow)
	if rowText == nil {
		return
	}
	settings := (*server.GameSettingsRecord)(activeGameSettingsRecord_4165B0())
	settings.SetMapName(readServerOptionMapName_458485(rowText))
	loadMapRuleDefaults_57A1E0(settings, alloc.InternCString("user.rul"), nil, MapRulesFromMap|MapRulesFromUser|MapRulesFromInternet, settings.GameFlags)
	applyServerOptionLabels_459880(settings)
	SetServerOptionsDirty_459D50(1)
}

// selectServerOptionMode_458E55 applies the chosen row and resets the limits
// from the mode defaults. GAME.EXE PE32 offset 0x58E55.
func selectServerOptionMode_458E55(list *gui.Window, eventRow uintptr) {
	settings := (*server.GameSettingsRecord)(activeGameSettingsRecord_4165B0())
	modeButton := serverOptionChild(serverWindows.options, serverOptionModeButtonID)
	selected := int32(serverOptionEvent(list, gui.EventListGetSelection, 0, 0))
	data := (*gui.ScrollListBoxData)(list.WidgetData)
	if data == nil || selected < 0 || selected >= int32(int16(data.ItemCount)) {
		return
	}
	rowTitle := serverOptionListRow(list, eventRow)
	if rowTitle == nil {
		return
	}
	serverOptionText(modeButton, gui.EventStaticTextSetText, unsafe.Pointer(rowTitle), ^uintptr(0))
	const modeMask = uint16(noxflags.GameModeMask)
	previousMode := settings.GameFlags & modeMask
	settings.GameFlags &^= modeMask
	mode := serverOptionModeForTitle_459650(rowTitle)
	settings.GameFlags |= mode
	if mode != 0 {
		trackServerOptionModeCaption(modeButton, noxflags.GameFlag(mode))
	}
	if settings.GameFlags&modeMask != previousMode {
		rebuildServerOptionMapList_458230(int32(settings.GameFlags), memmap.PtrUint8(0x5D4594, serverOptionDefaultMapNameOffset_6D3DB0), true)
	}
	list.Hide()
	list.Capture(false)
	settings.ScoreLimit = uint16(gameModeScoreLimit_40A020(int16(settings.GameFlags)))
	settings.TimeLimitMinutes = gameModeTimeLimitMinutes_40A180(int16(settings.GameFlags))
	applyServerOptionLimits_457460(settings)
	SetServerOptionsDirty_459D50(1)
	if noxflags.GameFlag(settings.GameFlags).Has(noxflags.GameModeQuest) {
		GetServer().S().Spells.EnableAll()
		GetServer().S().EnableAllEquipmentTypes_4537F0()
		resetSelectedServerMapRules_459700()
	}
	showServerOptionQuestControls_457F30(int32(settings.GameFlags >> 12 & 1))
}

// applyServerOptionEntryEdit_4585FF handles the PE32 focus word and commits a
// server name, score limit or time limit. GAME.EXE PE32 offset 0x585FF.
func applyServerOptionEntryEdit_4585FF(focusWord, controlID uintptr) int32 {
	id := uint(uint32(controlID))
	entry := serverOptionChild(serverWindows.options, id)
	settings := (*server.GameSettingsRecord)(activeGameSettingsRecord_4165B0())
	if entry == nil {
		return 0
	}
	if uint16(focusWord) == 1 {
		if id == serverOptionNameEntryID {
			entry.DrawData().TextColorVal = clientRenderColors.white
		}
		return 1
	}
	text := (*uint16)(alloc.PointerFromNativeWord(serverOptionEvent(entry, gui.EventEntryGetData, 0, 0)))
	if text == nil {
		return 1
	}
	var narrow [200]byte
	copyLegacyCString(narrow[:], text)
	if narrow[0] == 0 {
		return 1
	}
	input := alloc.GoStringS(narrow[:])
	switch id {
	case serverOptionNameEntryID:
		entry.DrawData().TextColorVal = noxcolor.RGB5551Color(230, 165, 65).Color32()
		alloc.StrCopy(settings.MapAndServerName[server.SettingsMapNameSize:], input)
		setServerName_40A440(unsafe.Pointer(&settings.MapAndServerName[server.SettingsMapNameSize]))
	case serverOptionScoreLimitID:
		value, _ := server.ParseCRTDecimal32(input)
		settings.ScoreLimit = uint16(max(value, 0))
		SetServerOptionsDirty_459D50(1)
	case serverOptionTimeLimitID:
		value, _ := server.ParseCRTDecimal32(input)
		value = max(value, 0)
		if value > 255 {
			value = 255
			serverOptionIntText(entry, 255, ^uintptr(0))
		}
		settings.TimeLimitMinutes = uint8(value)
		SetServerOptionsDirty_459D50(1)
	}
	return 1
}
