package legacy

import (
	"encoding/binary"
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const serverAccessStrings = `C:\NoxPost\src\client\Gui\ServOpts\access.c`

// GAME.EXE 00454DC0 and 00454E3E store the disabled ping limit in either field.
const noServerAccessPingLimit = 0xffff

var serverAccessClassLabels = [...]string{"WARRIOR", "WIZARD", "CONJURER"}

// sizeServerAccessClassList_454640 measures the class labels and writes the list bounds.
// GAME.EXE PE32 file offset 0x054640.
func sizeServerAccessClassList_454640() int32 {
	list := serverAccessWindows.restrictedClasses_6D39C4
	if list == nil {
		return 0
	}
	render := GetClient().R2()
	font := render.GetFonts().AsFont(list.DrawData().FontC())
	height := 4*(int32(render.FontHeight(font))+1) + 2
	list.SizeVal.Y = int(height)
	list.EndPos.Y = int(int32(list.Off.Y) + height)
	widest := int32(math.MinInt32)
	for _, label := range serverAccessClassLabels {
		units := alloc.String16Units(loadLocalizedString(label, serverAccessStrings))
		size := measureWrappedUTF16_43F840(render, font, units, 0, noxrender.TextPlain)
		widest = max(widest, int32(size.X))
	}
	width := widest + 7
	right := int32(list.Off.X) + width
	list.SizeVal.X, list.EndPos.X = int(width), int(right)
	return right
}

// initializeServerAccessClassSelection_4549B4 stores the restricted classes in
// display order. GAME.EXE PE32 file offset 0x0549B4.
func initializeServerAccessClassSelection_4549B4(win *gui.Window, flags server.ServerFlags) {
	if win == nil || !flags.Has(server.ServerRestrictClasses) {
		return
	}
	slots := (*gui.ScrollListBoxData)(win.WidgetData).SelectionSlots()
	if len(slots) == 0 {
		return
	}
	// Go-owned lists reserve a separate terminator when all slots are used.
	count := 0
	for class := range serverAccessClassLabels {
		if count == len(slots) {
			break
		}
		if flags.Has(server.ServerFlags(1 << class)) {
			slots[count] = uint32(class)
			count++
		}
	}
	if count < len(slots) {
		slots[count] = ^uint32(0)
	}
}

func setServerAccessLatency(control, checkbox *gui.Window, value uint16) {
	if value != noServerAccessPingLimit {
		control.SetEnabled(true)
		checkbox.DrawData().StateFlags |= 4
		serverOptionIntText(control, int32(value), 0)
	}
}

func initializeServerAccessSettings_454740() {
	s := serverAccessWindows
	settings := PublishedServerSettings_416640()
	password := serverOptionChild(s.root, 10136)
	ownedServerWindowText(password, gui.EventEntrySetText, sysopPasswordPtr_40A630(), 0)
	setServerAccessLatency(s.minPingEntry_6D39E4, s.minPingCheckbox_6D39D4, binary.LittleEndian.Uint16(settings.RestrictedPingMin[:]))
	setServerAccessLatency(s.maxPingEntry_6D39E8, s.maxPingCheckbox_6D39D8, binary.LittleEndian.Uint16(settings.RestrictedPingMax[:]))
	if settings.DisplayModeAndFlags.Has(server.ServerLimitMaxRes) {
		serverOptionChild(s.root, 10124).DrawData().StateFlags |= 4
	}
	if settings.AccessFlags.Has(server.ServerPrivate) {
		s.passwordEntry_6D39C8.SetEnabled(true)
		s.privateCheckbox_6D39A8.DrawData().StateFlags |= 4
	}
	passwordWords := settings.JoinPassword
	passwordWords[len(passwordWords)-1] = 0
	ownedServerWindowText(s.passwordEntry_6D39C8, gui.EventEntrySetText, unsafe.Pointer(&passwordWords[0]), 0)
	closed := settings.AccessFlags.Has(server.ServerClosed)
	if SoloQuestSelectionWord_4D6F30() != 0 {
		s.closedCheckbox_6D39A4.SetEnabled(false)
	} else {
		s.closedCheckbox_6D39A4.SetEnabled(true)
		setOptionRadio(s.closedCheckbox_6D39A4, closed)
	}
	serverOptionChild(s.root, 10206).SetEnabled(closed)
	showServerAccessList(s, closed)
	for _, label := range serverAccessClassLabels {
		text := loadLocalizedString(label, serverAccessStrings)
		ownedServerWindowText(s.restrictedClasses_6D39C4, 16397, unsafe.Pointer(text), ^uintptr(0))
	}
	initializeServerAccessClassSelection_4549B4(s.restrictedClasses_6D39C4, settings.AccessFlags)
	serverOptionIntText(s.maxPlayersEntry_6D39EC, int32(settings.MaxPlayerCount), 0)
	players := &GetServer().S().Players
	for player := players.First(); player != nil; player = players.Next(player) {
		if player.Index() != server.HostPlayerIndex || !noxflags.HasEngine(noxflags.EngineNoRendering) {
			addServerAccessPlayer(&player.NameFinal[0])
		}
	}
	refreshServerAccessUI455800()
}

func init() {
	accessListRefreshUI416720 = refreshServerAccessUI455800
}

func refreshServerAccessUI455800() {
	s := serverAccessWindows
	if s.root == nil {
		return
	}
	serverOptionIntText(s.maxPlayersEntry_6D39EC, int32(serverPlayerLimit_409FA0()), 0)
	if !noxflags.HasGame(noxflags.GameHost) {
		return
	}
	ownedServerWindowEvent(s.bannedUsers_6D39AC, 16399, 0, 0)
	ownedServerWindowEvent(s.allowedUsers_6D39B0, 16399, 0, 0)
	for p := firstAllowedUser_4168E0(); p != nil; p = nextAllowedUser_4168F0(p) {
		entry := (*accessAllowed416720)(p)
		ownedServerWindowText(s.allowedUsers_6D39B0, 16397, unsafe.Pointer(&entry.Name[0]), ^uintptr(0))
	}
	for p := firstBannedUser_416900(); p != nil; p = nextBannedUser_416910(p) {
		entry := (*accessBanned416720)(p)
		if entry.Serial[0] != 0 {
			ownedServerWindowText(s.bannedUsers_6D39AC, 16397, unsafe.Pointer(&entry.Name[0]), ^uintptr(0))
		} else {
			buf, free := alloc.Make([]uint16{}, 26)
			buf[0] = '*'
			copyLegacyCString(buf[1:], &entry.Name[0])
			ownedServerWindowText(s.bannedUsers_6D39AC, 16397, unsafe.Pointer(&buf[0]), ^uintptr(0))
			free()
		}
	}
}

func editServerAccessSetting(entry *gui.Window, id uint) {
	settings := PublishedServerSettings_416640()
	text := accessInputText(entry)
	var value int32
	if text != nil && *text != 0 {
		value = max(0, readServerOptionDecimal_56782E(text))
	}
	switch id {
	case 10104:
		if text != nil {
			// GAME.EXE 004555F2 copies the text from the nine-word entry.
			copyLegacyCString(settings.JoinPassword[:], text)
		}
	case 10126, 10128:
		if value > 14 {
			value = 14
			serverOptionIntText(entry, value, ^uintptr(0))
		}
		limit := &settings.ExperienceLimits
		if id == 10126 {
			*limit = byte(value) | (*limit & 0xf0)
		} else {
			*limit = byte(value*16) | (*limit & 0x0f)
		}
	case 10130:
		binary.LittleEndian.PutUint16(settings.RestrictedPingMin[:], uint16(value))
	case 10132:
		binary.LittleEndian.PutUint16(settings.RestrictedPingMax[:], uint16(value))
	case 10133:
		clamped := min(max(value, 1), 32)
		if clamped != value {
			serverOptionIntText(entry, clamped, ^uintptr(0))
		}
		setServerPlayerLimit_409F80(clamped)
		settings.MaxPlayerCount = byte(clamped)
	case 10136:
		setSysopPassword_40A610(unsafe.Pointer(text))
	}
}
