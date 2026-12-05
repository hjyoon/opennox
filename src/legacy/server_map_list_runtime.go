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

func serverOptionMapRowColor(lookup *ifs.PathLookup, name string, mode uint16) uintptr {
	var standard server.Settings2
	standard.SetMapName(name)
	user := standard
	loadMapRuleDefaultsWith(lookup.Open, &standard, nil, nil, MapRulesFromMap, mode)
	loadMapRuleDefaultsWith(lookup.Open, &user, alloc.InternCString("user.rul"), nil, MapRulesFromMap|MapRulesFromUser, mode)
	if standard.AllowedSpellMask != user.AllowedSpellMask || standard.AllowedWeaponMask != user.AllowedWeaponMask || standard.AllowedArmorMask != user.AllowedArmorMask {
		return 6
	}
	return ^uintptr(0)
}

func readServerOptionMapName(text *uint16) string {
	if text == nil {
		return ""
	}
	var narrow [200]byte
	copyLegacyCString(narrow[:], text)
	name, _, _ := strings.Cut(strings.TrimLeft(alloc.GoStringS(narrow[:]), "\t"), "\t")
	return name
}

func updateServerOptionMapList(mode int32, current *byte, apply bool) {
	list := serverOptionChildren.mapList
	serverOptionEvent(list, 16399, 0, 0)
	*memmap.PtrUint32(0x5D4594, 1046552) = uint32(mode)
	matched := false
	row := uintptr(0)
	var title [100]uint16
	var lookup ifs.PathLookup
	for mapInfo := firstMapListEntry_4D09B0(); mapInfo != nil; mapInfo = nextMapListEntry_4D09C0(mapInfo) {
		if mapInfo.Available == 0 || mapListGameModeFlags_4CFFC0(mapInfo)&mode == 0 {
			continue
		}
		name := &mapInfo.Name[0]
		color := serverOptionMapRowColor(&lookup, alloc.GoString(name), uint16(mode))
		format := loadLocalizedString("RecPlayers", serverOptionsStringsFile)
		formatServerOptionLabel(&title[0], format, formatValue{text: unsafe.Pointer(name)}, formatValue{number: int32(mapInfo.MinRecommendedPlayers)}, formatValue{number: int32(mapInfo.MaxRecommendedPlayers)})
		serverOptionText(list, 16397, unsafe.Pointer(&title[0]), color)
		if compareLegacyStringBytes(unsafe.Pointer(current), unsafe.Pointer(name), -1) == 0 {
			matched = true
			serverOptionEvent(list, 16403, row, 0)
			serverOptionEvent(list, 16412, row, 0)
		}
		row++
	}
	if !matched {
		serverOptionEvent(list, 16403, 0, 0)
		serverOptionEvent(list, 16412, 0, 0)
	}
	if !apply {
		return
	}

	record := activeGameSettingsRecord_4165B0()
	settings := (*server.Settings2)(record)
	name := ""
	selected := serverOptionEvent(list, 16404, 0, 0)
	if int(selected) >= 0 {
		name = readServerOptionMapName((*uint16)(alloc.PointerFromNativeWord(serverOptionEvent(list, 16406, selected, 0))))
	}
	settings.SetMapName(name)
	loadMapRuleDefaultsWith(lookup.Open, settings, alloc.InternCString("user.rul"), nil, MapRulesFromMap|MapRulesFromUser|MapRulesFromInternet, uint16(mode))
	applyServerOptionLabels(settings)
}

func applyServerOptionLabels(settings *server.Settings2) int32 {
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
		serverOptionChildren.lessonLimit.SetEnabled(true)
		serverOptionChildren.timeLimit.SetEnabled(true)
	}
	title := loadLocalizedString(labelKey, serverOptionsStringsFile)
	copyLegacyWide(serverOptionChildren.lessonLimit.DrawData().TextUTF16(), title)
	updateServerSettingsLabels(alloc.InternCString(settings.MapName()))
	setServerOptionName(&settings.MapAndServerName[server.SettingsMapNameSize])
	if noxflags.HasGame(noxflags.GameHost) && !noxflags.HasGame(noxflags.GameIndividualLadder|noxflags.GameClanLadder) {
		serverOptionChildren.mapPanel.SetEnabled(settings.NewGame == 0)
		serverOptionChildren.matchSettingsPanel_6D3D7C.SetEnabled(settings.NewGame == 0)
	}
	toggle := serverOptionChild(serverWindows.options, 10122)
	if settings.NewGame != 0 {
		toggle.DrawData().StateFlags |= 4
	} else {
		toggle.DrawData().StateFlags &^= 4
	}
	*memmap.PtrT[server.Settings3](0x5D4594, serverSpellFilterMaskOffset_6D3984) = settings.AllowedSpellMask
	*memmap.PtrT[[4]byte](0x5D4594, serverWeaponFilterMaskOffset_6D3960) = settings.AllowedWeaponMask
	mask := settings.AllowedArmorMask
	*memmap.PtrUint32(0x5D4594, serverArmorFilterMaskOffset_6D3964) = mask
	return int32(mask)
}

func serverOptionText(win *gui.Window, event int, text unsafe.Pointer, value uintptr) uintptr {
	reply := win.DispatchWindowMessage(gui.AsWindowPointerEvent(event, text, value))
	runtime.KeepAlive(text)
	if reply == nil {
		return 0
	}
	return reply.EventRespC()
}

func setServerOptionName(name *byte) uintptr {
	wide, free := alloc.Make([]uint16{}, 100)
	defer free()
	copyLegacyCString(wide[:16], name)
	return serverOptionText(serverOptionsNameEntry_6D3D84, gui.EventEntrySetText, unsafe.Pointer(&wide[0]), 0)
}
