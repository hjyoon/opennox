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

func serverOptionModeForTitle(title *uint16) uint16 {
	loadServerOptionModeStrings()
	for _, mode := range serverOptionModes {
		if equalLegacyWide(mode.title, title) {
			return uint16(mode.flag)
		}
	}
	return 0
}

func readServerOptionMode() uint16 {
	if win := serverOptionChild(serverWindows.options, 10119); win != nil {
		return serverOptionModeForTitle(win.DrawData().TextUTF16())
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
	nameBytes := unsafe.Slice((*byte)(unsafe.Add(output, server.SettingsMapNameSize)), 15)
	count := copy(nameBytes, narrow[:alloc.StrLenS(narrow)])
	clear(nameBytes[count:])
	*(*uint16)(unsafe.Add(output, 52)) = readServerOptionMode()
	copy(unsafe.Slice((*byte)(unsafe.Add(output, 24)), 20), memmap.PtrT[[20]byte](0x5D4594, serverSpellFilterMaskOffset_6D3984)[:])
	*(*uint32)(unsafe.Add(output, 44)) = memmap.Uint32(0x5D4594, serverWeaponFilterMaskOffset_6D3960)
	*(*uint32)(unsafe.Add(output, 48)) = memmap.Uint32(0x5D4594, serverArmorFilterMaskOffset_6D3964)
	text := (*uint16)(alloc.PointerFromNativeWord(serverOptionEvent(serverOptionChildren.lessonLimit, gui.EventEntryGetData, 0, 0)))
	if *text != 0 {
		*(*uint16)(unsafe.Add(output, 54)) = uint16(readServerOptionDecimal(text))
	}
	text = (*uint16)(alloc.PointerFromNativeWord(serverOptionEvent(serverOptionChildren.timeLimit, gui.EventEntryGetData, 0, 0)))
	if *text != 0 {
		*(*byte)(unsafe.Add(output, 56)) = byte(readServerOptionDecimal(text))
	}
	*(*byte)(unsafe.Add(output, 57)) = byte(serverOptionChild(serverWindows.options, 10122).DrawData().StateFlags>>2) & 1
	list := serverOptionChildren.mapList
	result := int32(serverOptionEvent(list, 16404, 0, 0))
	if result < 0 {
		*(*byte)(output) = 0
		return result
	}
	text = (*uint16)(alloc.PointerFromNativeWord(serverOptionEvent(list, 16406, uintptr(result), 0)))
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
	// Empty GUI fields preserve the values in the live settings.
	settings := *(*server.Settings2)(cliGamedataNative416590(1))
	status := readServerGUISettings_459AA0(unsafe.Pointer(&settings))
	return publishServerGUISettingsDelta_4DF020(&settings, status)
}

func publishServerGUISettingsDelta_4DF020(settings *server.Settings2, status int32) int32 {
	const lastPublishedServerGUISettingsOffset_751FE2 = 1563214 // Compared at 004DF042.
	wire := unsafe.Slice((*byte)(unsafe.Pointer(settings)), serverGUISettingsWireSize)
	last := memmap.Slice(0x5D4594, lastPublishedServerGUISettingsOffset_751FE2)[:serverGUISettingsWireSize]
	if bytes.Equal(wire, last) {
		return status
	}
	world := GetServer().S()
	for player := world.Players.First(); player != nil; player = world.Players.Next(player) {
		if player.Index() != server.HostPlayerIndex {
			SendServerGUISettings_4DD9B0(1, settings, player.Index())
		}
	}
	copy(last, wire)
	return 0
}
