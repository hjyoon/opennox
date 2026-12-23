package legacy

import (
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
	titles := serverOptionModeTitlesForCatalog(false)
	for i, mode := range serverOptionModeChoices_5A6A80 {
		if titles[i] == nil {
			break
		}
		if equalLegacyWide(titles[i], title) {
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

// readServerOptionDecimal_56782E uses the 32-bit long of the original wide-string parser.
func readServerOptionDecimal_56782E(text *uint16) int32 {
	value, _, _ := scanLegacyLongWidth(text, 10, legacyLongPrefixes{}, 32)
	return int32(value)
}

func ReadServerGUISettings_459AA0(settings *server.GameSettingsRecord) {
	readServerGUISettings_459AA0(settings)
}

func readServerGUISettings_459AA0(settings *server.GameSettingsRecord) int32 {
	narrow, free := alloc.Make([]byte{}, 100)
	defer free()
	name := (*uint16)(alloc.PointerFromNativeWord(serverOptionEvent(serverOptionsNameEntry_6D3D84, gui.EventEntryGetData, 0, 0)))
	copyLegacyCString(narrow, name)
	nameBytes := settings.MapAndServerName[server.SettingsMapNameSize:]
	count := copy(nameBytes, narrow[:alloc.StrLenS(narrow)])
	clear(nameBytes[count:])
	settings.GameFlags = readServerOptionMode_459C10()
	settings.AllowedSpellMask = *serverSpellFilterMask_6D3984()
	settings.AllowedWeaponMask = *serverWeaponFilterMask_6D3960()
	settings.AllowedArmorMask = *serverArmorFilterMask_6D3964()
	text := (*uint16)(alloc.PointerFromNativeWord(serverOptionEvent(serverOptionChildren.scoreLimitEntry_6D3D88, gui.EventEntryGetData, 0, 0)))
	if *text != 0 {
		settings.ScoreLimit = uint16(readServerOptionDecimal_56782E(text))
	}
	text = (*uint16)(alloc.PointerFromNativeWord(serverOptionEvent(serverOptionChildren.timeLimitEntry_6D3D8C, gui.EventEntryGetData, 0, 0)))
	if *text != 0 {
		settings.TimeLimitMinutes = byte(readServerOptionDecimal_56782E(text))
	}
	settings.NewGame = byte(serverOptionChild(serverWindows.options, 10122).DrawData().StateFlags>>2) & 1
	result := int32(serverOptionEvent(serverOptionChildren.mapList_6D3D74, gui.EventListGetSelection, 0, 0))
	if result < 0 {
		settings.MapAndServerName[0] = 0
		return result
	}
	// 00459BA1 reloads the map list after the selection message.
	text = serverOptionListRow(serverOptionChildren.mapList_6D3D74, uintptr(result))
	copyLegacyCString(narrow, text)
	tokens := legacyByteTokens{next: &narrow[0]}
	if token := tokens.take("\t"); token != nil {
		alloc.StrCopyP(settings.MapAndServerName[:server.SettingsMapNameSize], token)
	} else {
		settings.MapAndServerName[0] = 0
	}
	return 0
}

func PublishChangedServerGUISettings_4DF020() { publishChangedServerGUISettings_4DF020() }

func publishChangedServerGUISettings_4DF020() int32 {
	// Empty GUI fields preserve the values saved in the options record.
	settings := *(*server.GameSettingsRecord)(gameSettingsRecordPointer_416590(server.GameSettingsOptionsRecordIndex))
	status := readServerGUISettings_459AA0(&settings)
	return publishServerGUISettingsDelta_4DF020(&settings, status)
}

// GAME.EXE 004DF042 compares the last published record at 00751FE2.
const lastPublishedServerGUISettingsOffset_751FE2 = 0x751FE2 - 0x5D4594

func publishServerGUISettingsDelta_4DF020(settings *server.GameSettingsRecord, status int32) int32 {
	serializedSettings := settings.PE32Bytes()
	lastPublishedSettings := memmap.PtrT[[server.SettingsRecordSizePE32]byte](0x5D4594, lastPublishedServerGUISettingsOffset_751FE2)
	if serializedSettings == *lastPublishedSettings {
		return status
	}
	world := GetServer().S()
	for player := world.Players.First(); player != nil; player = world.Players.Next(player) {
		if player.Index() != server.HostPlayerIndex {
			sendServerGUISettings_4DD9B0(server.GameSettingsOptionsRecordIndex, serializedSettings, player.Index())
		}
	}
	*lastPublishedSettings = serializedSettings
	return 0
}
