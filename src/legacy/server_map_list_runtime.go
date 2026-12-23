package legacy

import (
	"runtime"
	"strings"
	"unsafe"

	"github.com/opennox/libs/ifs"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const (
	serverOptionMapModeOffset_6D3DAC        = 0x6D3DAC - 0x5D4594
	serverOptionDefaultMapNameOffset_6D3DB0 = 0x6D3DB0 - 0x5D4594 // GAME.EXE 00458EF6 passes this name on a mode change.
	serverOptionMapRowCapacity              = 100
)

// serverOptionMapRuleColor_458299 compares stock and user allowance masks.
// GAME.EXE PE32 file offset 0x58299.
func serverOptionMapRuleColor_458299(lookup *ifs.PathLookup, mapName string, gameMode uint16) uintptr {
	var standard server.GameSettingsRecord
	standard.SetMapName(mapName)
	user := standard
	loadMapRuleDefaultsWith(lookup.Open, &standard, nil, nil, MapRulesFromMap, gameMode)
	loadMapRuleDefaultsWith(lookup.Open, &user, alloc.InternCString("user.rul"), nil, MapRulesFromMap|MapRulesFromUser, gameMode)
	if standard.AllowedSpellMask != user.AllowedSpellMask || standard.AllowedWeaponMask != user.AllowedWeaponMask || standard.AllowedArmorMask != user.AllowedArmorMask {
		return 6
	}
	return ^uintptr(0)
}

// readServerOptionMapName_458485 reads the first tab-delimited field of a row.
// GAME.EXE PE32 file offset 0x58485.
func readServerOptionMapName_458485(rowText *uint16) string {
	if rowText == nil {
		return ""
	}
	var narrow [200]byte
	copyLegacyCString(narrow[:], rowText)
	name, _, _ := strings.Cut(strings.TrimLeft(alloc.GoStringS(narrow[:]), "\t"), "\t")
	return name
}

// formatServerOptionMapRow_458357 supplies the map name and both unsigned
// player limits in stock order. GAME.EXE PE32 file offset 0x58357.
func formatServerOptionMapRow_458357(row *[serverOptionMapRowCapacity]uint16, format *uint16, entry *Nox_map_list_item) {
	values := [...]formatValue{
		{text: unsafe.Pointer(&entry.Name[0])},
		{number: int32(entry.MinRecommendedPlayers)},
		{number: int32(entry.MaxRecommendedPlayers)},
	}
	formatWithArgs(&row[0], uintptr(len(row)-1), format, formatArguments{values: values[:]})
	row[len(row)-1] = 0
}

func refreshServerOptionMapRowsText(list *gui.Window) {
	if list == nil || list.WidgetData == nil {
		return
	}
	data := (*gui.ScrollListBoxData)(list.WidgetData)
	if data.ItemCount == 0 {
		return
	}
	maps := make(map[string]*Nox_map_list_item)
	for entry := firstMapListEntry_4D09B0(); entry != nil; entry = nextMapListEntry_4D09C0(entry) {
		if entry.Available != 0 {
			maps[alloc.GoStringS(entry.Name[:])] = entry
		}
	}
	var title [serverOptionMapRowCapacity]uint16
	for row := uintptr(0); row < uintptr(data.ItemCount); row++ {
		name := readServerOptionMapName_458485(serverOptionListRow(list, row))
		if entry := maps[name]; entry != nil {
			format := loadOriginalLocalizedString_40F1D0("RecPlayers", serverOptionsStringsFile)
			formatServerOptionMapRow_458357(&title, format, entry)
			serverOptionText(list, gui.EventListSetItemText, unsafe.Pointer(&title[0]), row)
		}
	}
}

// rebuildServerOptionMapList_458230 accepts the raw name buffer used by the
// mode dropdown and the native ABI. GAME.EXE PE32 file offset 0x58230.
func rebuildServerOptionMapList_458230(gameMode int32, currentMapName *byte, applySelection bool) {
	rebuildServerOptionMapList(gameMode, func() *byte { return currentMapName }, applySelection)
}

func rebuildServerOptionMapListFromRecord(gameMode int32, settings *server.GameSettingsRecord, applySelection bool) {
	// Keep the name terminated within its field even for a full-width name.
	var name [server.SettingsMapNameSize + 1]byte
	rebuildServerOptionMapList(gameMode, func() *byte {
		copy(name[:], settings.MapAndServerName[:server.SettingsMapNameSize])
		return &name[0]
	}, applySelection)
}

func rebuildServerOptionMapList(gameMode int32, currentMapName func() *byte, applySelection bool) {
	serverOptionEvent(serverOptionChildren.mapList_6D3D74, gui.EventListClear, 0, 0)
	*memmap.PtrUint32(0x5D4594, serverOptionMapModeOffset_6D3DAC) = uint32(gameMode)
	matched := false
	row := uintptr(0)
	var title [serverOptionMapRowCapacity]uint16
	var lookup ifs.PathLookup
	for entry := firstMapListEntry_4D09B0(); entry != nil; entry = nextMapListEntry_4D09C0(entry) {
		if entry.Available == 0 || mapListGameModeFlags_4CFFC0(entry)&gameMode == 0 {
			continue
		}
		color := serverOptionMapRuleColor_458299(&lookup, alloc.GoStringS(entry.Name[:]), uint16(gameMode))
		format := loadOriginalLocalizedString_40F1D0("RecPlayers", serverOptionsStringsFile)
		formatServerOptionMapRow_458357(&title, format, entry)
		// 0045838B reloads the map list after rendering each row.
		serverOptionText(serverOptionChildren.mapList_6D3D74, gui.EventListAddText, unsafe.Pointer(&title[0]), color)
		// 004583A5 reads the name after sending the row's add message.
		if compareLegacyStringBytes(unsafe.Pointer(currentMapName()), unsafe.Pointer(&entry.Name[0]), -1) == 0 {
			matched = true
			selectServerOptionMapRow_4583BE(row)
		}
		row++
	}
	if !matched {
		selectServerOptionMapRow_4583BE(0)
	}
	if applySelection {
		applyServerOptionMapSelection_45844F(&lookup, uint16(gameMode))
	}
}

// selectServerOptionMapRow_4583BE selects the row and scrolls it into view.
// GAME.EXE PE32 file offset 0x583BE.
func selectServerOptionMapRow_4583BE(row uintptr) {
	serverOptionEvent(serverOptionChildren.mapList_6D3D74, gui.EventListSetSelection, row, 0)
	serverOptionEvent(serverOptionChildren.mapList_6D3D74, gui.EventListScrollToRow, row, 0)
}

// selectedServerOptionMapName_458454 interprets the selection as a signed
// PE32 row index. GAME.EXE PE32 file offset 0x58454.
func selectedServerOptionMapName_458454() string {
	row := int32(serverOptionEvent(serverOptionChildren.mapList_6D3D74, gui.EventListGetSelection, 0, 0))
	if row < 0 {
		return ""
	}
	return readServerOptionMapName_458485(serverOptionListRow(serverOptionChildren.mapList_6D3D74, uintptr(row)))
}

// applyServerOptionMapSelection_45844F stores the chosen name before loading
// rules and refreshing the settings labels. GAME.EXE PE32 file offset 0x5844F.
func applyServerOptionMapSelection_45844F(lookup *ifs.PathLookup, gameMode uint16) {
	settings := (*server.GameSettingsRecord)(activeGameSettingsRecord_4165B0())
	settings.SetMapName(selectedServerOptionMapName_458454())
	loadMapRuleDefaultsWith(lookup.Open, settings, alloc.InternCString("user.rul"), nil, MapRulesFromMap|MapRulesFromUser|MapRulesFromInternet, gameMode)
	applyServerOptionLabels_459880(settings)
}

// applyServerOptionLabels_459880 updates the options widgets before publishing
// the spell, weapon, and armor masks. GAME.EXE PE32 file offset 0x59880.
func applyServerOptionLabels_459880(settings *server.GameSettingsRecord) int32 {
	mode := noxflags.GameFlag(settings.GameFlags)
	unlocked := settings.NewGame == 0
	labelKey := "Servopts.wnd:KillLimit"
	switch {
	case mode.Has(noxflags.GameModeCTF):
		labelKey = "Servopts.wnd:CaptureLimit"
	case mode.Has(noxflags.GameModeElimination):
		labelKey = "Servopts.wnd:DeathLimit"
	}
	if unlocked && noxflags.HasGame(noxflags.GameHost) &&
		(mode&(noxflags.GameModeCTF|noxflags.GameModeElimination) != 0 ||
			!noxflags.HasGame(noxflags.GameIndividualLadder|noxflags.GameClanLadder)) {
		serverOptionChildren.scoreLimitEntry_6D3D88.SetEnabled(true)
		serverOptionChildren.timeLimitEntry_6D3D8C.SetEnabled(true)
	}
	if serverOptionChildren.scoreLimitEntry_6D3D88 != nil {
		resolve := func() string {
			return GetServer().S().OriginalLocalizedText_40F1D0(labelKey, serverOptionsStringsFile)
		}
		caption := resolve()
		// 0045997D reads the score entry after resolving its caption.
		serverOptionChildren.scoreLimitEntry_6D3D88.SetLocalizedCaption(caption, resolve)
	}
	updateServerSettingsLabelsFromRecord(settings)
	setServerOptionName_459A40(&settings.MapAndServerName[server.SettingsMapNameSize])
	if noxflags.HasGame(noxflags.GameHost) && !noxflags.HasGame(noxflags.GameIndividualLadder|noxflags.GameClanLadder) {
		serverOptionChildren.mapListPanel_6D3D78.SetEnabled(settings.NewGame == 0)
		serverOptionChildren.matchSettingsPanel_6D3D7C.SetEnabled(settings.NewGame == 0)
	}
	toggle := serverOptionChild(serverWindows.options, 10122)
	if settings.NewGame != 0 {
		toggle.DrawData().StateFlags |= 4
	} else {
		toggle.DrawData().StateFlags &^= 4
	}
	applyServerFilterSettings(settings)
	return int32(settings.AllowedArmorMask)
}

func serverOptionText(win *gui.Window, event int, text unsafe.Pointer, value uintptr) uintptr {
	reply := win.DispatchWindowMessage(gui.AsWindowPointerEvent(event, text, value))
	runtime.KeepAlive(text)
	if reply == nil {
		return 0
	}
	return reply.EventRespC()
}

// setServerOptionName_459A40 displays the 15-byte server name field.
// GAME.EXE PE32 file offset 0x59A40.
func setServerOptionName_459A40(name *byte) uintptr {
	wide, free := alloc.Make([]uint16{}, 100)
	defer free()
	copyLegacyCString(wide[:server.SettingsServerNameSize+1], name)
	return serverOptionText(serverOptionsNameEntry_6D3D84, gui.EventEntrySetText, unsafe.Pointer(&wide[0]), 0)
}
