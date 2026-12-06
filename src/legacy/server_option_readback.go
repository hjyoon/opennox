package legacy

import (
	"bytes"
	"runtime"
	"strconv"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func serverOptionChild(root *gui.Window, id uint) *gui.Window {
	return legacyWindowChildByID(root, int32(id))
}

func serverOptionEvent(win *gui.Window, event int, a, b uintptr) uintptr {
	reply := win.DispatchWindowMessage(gui.AsWindowEvent(event, a, b))
	if reply == nil {
		return 0
	}
	return reply.EventRespC()
}

// serverOptionModeForTitle_459650 compares the full UTF-16 title against the
// table. GAME.EXE PE32 file offset 0x59650.
func serverOptionModeForTitle_459650(title *uint16) uint16 {
	for _, mode := range serverOptionModeChoices_5A6A80 {
		if equalLegacyWide(mode.localizedTitle(), title) {
			return uint16(mode.gameModeFlag)
		}
	}
	return 0
}

// readServerOptionMode_459C10 derives the mode from the dropdown caption.
// GAME.EXE PE32 file offset 0x59C10.
func readServerOptionMode_459C10() uint16 {
	if win := serverOptionChild(serverWindows.options, serverOptionModeButtonID); win != nil {
		return serverOptionModeForTitle_459650(win.DrawData().TextUTF16())
	}
	return 0
}

func readServerOptionDecimal(text *uint16) int64 {
	bits := uintptr(strconv.IntSize)
	if runtime.GOOS == "windows" {
		bits = 32
	}
	value, _, _ := scanLegacyLongWidth(text, 10, legacyLongPrefixes{}, bits)
	return value
}

func ReadServerGUISettings_459AA0(settings *server.Settings2) {
	readServerGUISettings_459AA0(unsafe.Pointer(settings))
}

func readServerGUISettings_459AA0(output unsafe.Pointer) int32 {
	narrow, free := alloc.Make([]byte{}, 100)
	defer free()
	name := (*uint16)(alloc.PointerFromNativeWord(serverOptionEvent(serverOptionsNameEntry_6D3D84, gui.EventEntryGetData, 0, 0)))
	copyLegacyCString(narrow, name)
	nameBytes := unsafe.Slice((*byte)(unsafe.Add(output, server.SettingsMapNameSize)), server.SettingsServerNameSize)
	count := copy(nameBytes, narrow[:alloc.StrLenS(narrow)])
	clear(nameBytes[count:])
	*(*uint16)(unsafe.Add(output, server.SettingsModeFlagsOffset)) = readServerOptionMode_459C10()
	const spellMaskSize = server.SettingsWeaponMaskOffset - server.SettingsSpellMaskOffset
	copy(unsafe.Slice((*byte)(unsafe.Add(output, server.SettingsSpellMaskOffset)), spellMaskSize),
		memmap.PtrT[[spellMaskSize]byte](0x5D4594, serverSpellFilterMaskOffset_6D3984)[:])
	*(*uint32)(unsafe.Add(output, server.SettingsWeaponMaskOffset)) = memmap.Uint32(0x5D4594, serverWeaponFilterMaskOffset_6D3960)
	*(*uint32)(unsafe.Add(output, server.SettingsArmorMaskOffset)) = memmap.Uint32(0x5D4594, serverArmorFilterMaskOffset_6D3964)
	text := (*uint16)(alloc.PointerFromNativeWord(serverOptionEvent(serverOptionChildren.scoreLimitEntry_6D3D88, gui.EventEntryGetData, 0, 0)))
	if *text != 0 {
		*(*uint16)(unsafe.Add(output, server.SettingsScoreLimitOffset)) = uint16(readServerOptionDecimal(text))
	}
	text = (*uint16)(alloc.PointerFromNativeWord(serverOptionEvent(serverOptionChildren.timeLimitEntry_6D3D8C, gui.EventEntryGetData, 0, 0)))
	if *text != 0 {
		*(*byte)(unsafe.Add(output, server.SettingsTimeLimitOffset)) = byte(readServerOptionDecimal(text))
	}
	*(*byte)(unsafe.Add(output, server.SettingsNewGameOffset)) = byte(serverOptionChild(serverWindows.options, 10122).DrawData().StateFlags>>2) & 1
	list := serverOptionChildren.mapList_6D3D74
	result := int32(serverOptionEvent(list, gui.EventListGetSelection, 0, 0))
	if result < 0 {
		*(*byte)(output) = 0
		return result
	}
	text = serverOptionListRow(list, uintptr(result))
	copyLegacyCString(narrow, text)
	tokens := legacyByteTokens{next: &narrow[0]}
	if token := tokens.take("\t"); token != nil {
		mapName := (*[server.SettingsMapNameSize]byte)(output)
		alloc.StrCopyP(mapName[:], token)
	} else {
		*(*byte)(output) = 0
	}
	return 0
}

func PublishChangedServerGUISettings_4DF020() { publishChangedServerGUISettings_4DF020() }

func publishChangedServerGUISettings_4DF020() int32 {
	// Empty GUI fields preserve the values saved in the options record.
	settings := *(*server.Settings2)(gameSettingsRecordPointer_416590(server.GameSettingsOptionsRecordIndex))
	status := readServerGUISettings_459AA0(unsafe.Pointer(&settings))
	return publishServerGUISettingsDelta_4DF020(&settings, status)
}

func publishServerGUISettingsDelta_4DF020(settings *server.Settings2, status int32) int32 {
	// GAME.EXE 004DF042 (PE32 file offset 0xDF042) compares the last published record.
	const lastPublishedServerGUISettingsOffset_751FE2 = 0x751FE2 - 0x5D4594
	serializedSettings := unsafe.Slice((*byte)(unsafe.Pointer(settings)), server.SettingsRecordSizePE32)
	lastPublishedSettings := memmap.Slice(0x5D4594, lastPublishedServerGUISettingsOffset_751FE2)[:server.SettingsRecordSizePE32]
	if bytes.Equal(serializedSettings, lastPublishedSettings) {
		return status
	}
	world := GetServer().S()
	for player := world.Players.First(); player != nil; player = world.Players.Next(player) {
		if player.Index() != server.HostPlayerIndex {
			SendServerGUISettings_4DD9B0(server.GameSettingsOptionsRecordIndex, settings, player.Index())
		}
	}
	copy(lastPublishedSettings, serializedSettings)
	return 0
}
