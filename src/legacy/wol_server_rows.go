package legacy

import (
	"strconv"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const (
	wolMapPingThresholdsOffset_59C5BC = 0x59C5BC - 0x587000
	wolMapPingTierCount               = 3
)

var wolServerIcons [2][wolMapPingTierCount][2]*noxrender.Image
var wolMapRowEventC unsafe.Pointer

func wolCopyBytesToWide[T ~uint16](dst []T, src string) *T {
	for i := range len(src) {
		dst[i] = T(src[i])
	}
	dst[len(src)] = 0
	return &dst[0]
}

func wolAppendListText(win *gui.Window, text *uint16) {
	if win != nil {
		win.DispatchWindowMessage(gui.AsWindowPointerEvent(16397, unsafe.Pointer(text), 4))
	}
}

func wolRowAddress(record *Nox_gui_server_ent_t) string {
	return record.Addr() + ":" + strconv.Itoa(record.Port())
}

// ClipWOLRowLabel_43BC10 shortens the UTF-16 units before the terminator in
// a writable row label. GAME.EXE PE32 file offset 0x03BC10.
func ClipWOLRowLabel_43BC10(text []uint16, columnWidth int, measure func([]uint16) int) {
	limit := int(uint8(columnWidth)) - 10
	if measure(text) <= limit {
		return
	}
	// The first retry writes the existing terminator before measuring again.
	for measure(text) > limit && len(text) != 0 {
		end := len(text) - 1
		text[end] = 0
		text = text[:end]
	}
}

func wolAppendLANRow(record *Nox_gui_server_ent_t) {
	position := memmap.PtrUint16(0x587000, 91164)
	wolAppendListText(wolWindowStorage.gameList, position)
	columns := wolWindowStorage.gameColumns
	buffer, release := alloc.New([128]uint16{})
	defer release()
	text := &buffer[0]
	label := record.ServerName()
	if record.ServerNameText[0] == memmap.Uint8(0x5D4594, 815120) {
		label = wolRowAddress(record)
	}
	wolCopyBytesToWide(buffer[:], label)
	render := GetClient().R2()
	ClipWOLRowLabel_43BC10(alloc.String16Units(text), 100, func(label []uint16) int {
		return measureWrappedUTF16_43F840(render, nil, label, 0, noxrender.TextPlain).X
	})
	wolAppendListText(columns[0], text)

	population := strconv.Itoa(record.Players()) + "/" + strconv.Itoa(record.MaxPlayers())
	wolAppendListText(columns[1], wolCopyBytesToWide(buffer[:], population))

	mode := wolGameModeLabel(noxflags.GameFlag(uint16(record.Flags())))
	if record.Flags().Has(noxflags.GameModeQuest) {
		dst := memmap.PtrUint16(0x5D4594, 814772)
		copyLegacyWide(dst, mode)
		appendLegacyWide(dst, alloc.InternCString16(" "+strconv.Itoa(record.QuestLevel())))
		mode = dst
	}
	wolAppendListText(columns[2], mode)

	ping := "--"
	if record.Ping() != 9999 {
		ping = strconv.Itoa(record.Ping())
	}
	wolAppendListText(columns[3], wolCopyBytesToWide(buffer[:], ping))

	const source = `C:\NoxPost\src\client\shell\noxworld.c`
	*text = 0
	if record.Status()&0x20 != 0 {
		appendLegacyWide(text, loadLocalizedString("Noxworld.wnd:private", source))
	}
	if record.Status()&0x10 != 0 {
		if *text != 0 {
			appendLegacyWide(text, alloc.InternCString16("+"))
		}
		appendLegacyWide(text, loadLocalizedString("Noxworld.wnd:closed", source))
	}
	if *text == 0 {
		key := "Open"
		if record.Players() >= record.MaxPlayers() {
			key = "Full"
		}
		appendLegacyWide(text, loadLocalizedString(key, source))
	}
	wolAppendListText(columns[4], text)
}

func wolCreateMapRow(record *Nox_gui_server_ent_t) *gui.Window {
	draw := gui.WindowData{Style: 257, Window: wolWindowStorage.root}
	region := LobbySelectedRegion_59C574()
	if region == -1 {
		region = LobbyMapRegionAt_437860(int(record.MapX), int(record.MapY))
		offset := uintptr(lobbyRegionBoundsOffset_59C5E8 + 8*region)
		record.MapX = (record.MapX - memmap.Int16(0x587000, offset)) >> 1
		record.MapY = (record.MapY - memmap.Int16(0x587000, offset+2)) >> 1
		parent := legacyWindowChildByID(wolWindowStorage.regionPanel, int32(region+10054))
		return NewButtonOrCheckbox(parent, 1185, int(record.MapX)-5, int(record.MapY)-5, 10, 10, &draw)
	}
	offset := uintptr(lobbyRegionBoundsOffset_59C5E8 + 8*region)
	record.MapX -= memmap.Int16(0x587000, offset)
	record.MapY -= memmap.Int16(0x587000, offset+2)
	return NewButtonOrCheckbox(wolWindowStorage.mapPanel, 1192, int(record.MapX)-10, int(record.MapY)-10, 20, 20, &draw)
}

func wolNodeFromRecord(record *Nox_gui_server_ent_t) *wolServerListNode {
	const offset = unsafe.Offsetof(wolServerListNode{}.record)
	return (*wolServerListNode)(unsafe.Add(unsafe.Pointer(record), -int(offset)))
}

func wolMapPingTier_437327(pingMilliseconds int32) int {
	thresholds := memmap.PtrT[[wolMapPingTierCount]uint32](0x587000, wolMapPingThresholdsOffset_59C5BC)
	for tier, upperLimit := range thresholds {
		// GAME.EXE 0043732F compares the packed latency DWORD as unsigned.
		if uint32(pingMilliseconds) <= upperLimit {
			return tier
		}
	}
	return wolMapPingTierCount - 1
}

func updateWOLMapRowIcon_437320(record *Nox_gui_server_ent_t) int32 {
	if record == nil {
		return 0
	}
	row := wolNodeFromRecord(record).row
	if row == nil {
		return 0
	}
	tier := wolMapPingTier_437327(record.PingMilliseconds)
	small := bool2int(LobbySelectedRegion_59C574() == -1)
	images := wolServerIcons[small][tier]
	draw := row.DrawData()
	draw.SetBackgroundImage(images[0])
	draw.SetHighlightImage(images[1])
	draw.SetDisabledImage(images[0])
	return 1
}

func addWOLServerRow(record *Nox_gui_server_ent_t) {
	if LobbyListMode_59C570() != 0 {
		wolAppendLANRow(record)
		return
	}
	node := wolNodeFromRecord(record)
	if node.row != nil {
		updateWOLMapRowIcon_437320(record)
		return
	}
	row := wolCreateMapRow(record)
	if row == nil {
		return
	}
	node.row = row
	updateWOLMapRowIcon_437320(record)
	label := record.ServerName()
	if label == "" {
		label = wolRowAddress(record)
	}
	suffix := " -- ms"
	if record.Ping() != 9999 {
		suffix = " " + strconv.Itoa(record.Ping()) + "ms"
	}
	var tip [128]uint16
	wolCopyBytesToWide(tip[:], label+suffix)
	row.DrawData().SetTooltip(GetClient().Cli().Strings(), alloc.GoString16S(tip[:]))
	if wolMapRowEventC != nil {
		row.SetMessageProcC(wolMapRowEventC)
	} else {
		row.SetMessageProc(wolMapRowEvent)
	}
	row.SetID(uint(int32(record.ResultIndex) + 10070))
}

func RefreshLobbyMapRows_4A0360() {
	for item := intrusiveListFirstSafe425890(lobbyServerListHead_4A0020()); item != nil; item = intrusiveListNextSafe4258A0(item) {
		addWOLServerRow(&(*wolServerListNode)(unsafe.Pointer(item)).record)
	}
}

func wolMapRowEvent(win *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
	if event.EventCode() == 23 {
		return gui.RawEventResp(1)
	}
	if root := wolWindowStorage.root; root != nil && root != win {
		return root.DispatchWindowMessage(event)
	}
	return nil
}
