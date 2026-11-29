package legacy

import (
	"unicode/utf16"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

var sendChapterEndPacket4D9560 = func(recipient int32, packet [3]byte) int32 {
	return sendImportantPacketNative(recipient, unsafe.Pointer(&packet[0]), int32(len(packet)), nil, 1, 0)
}

func sendChapterEnd(recipient int32, stage byte, endState int32) int32 {
	packet := [3]byte{0xd6, stage}
	if endState == 1 {
		packet[2] = 1
	}
	return sendChapterEndPacket4D9560(recipient, packet)
}

type chapterEndUnits516570 struct {
	first func() *server.Object
	next  func(*server.Object) *server.Object
}

var chapterEndPlayerUnits516570 = func() chapterEndUnits516570 {
	s := GetServer().S()
	return chapterEndUnits516570{first: s.Players.FirstUnit, next: s.Players.NextUnit}
}

func finishChapter() int32 {
	units := chapterEndPlayerUnits516570()
	var player *server.Player
	for unit := units.first(); unit != nil; unit = units.next(unit) {
		player = nil
		if update := unit.UpdateDataPlayer(); update != nil {
			player = update.Player
		}
		if player != nil && player.PlayerInd == server.HostPlayerIndex {
			break
		}
	}
	stage := memmap.Uint8(0x5D4594, 2386828)
	endState := memmap.Int32(0x5D4594, 2386832)
	Set_nox_gameDisableMapDraw_5d4594_2650672(1)
	if player == nil {
		return 0
	}
	return sendChapterEnd(int32(player.PlayerInd), stage, endState)
}

func Sub_516570() {
	finishChapter()
}
func Nox_script_StartupScreen_516600_A() {
	runtime := GetServer()
	s := runtime.S()
	var host *server.Object
	for unit := s.Players.FirstUnit(); unit != nil; unit = s.Players.NextUnit(unit) {
		update := unit.UpdateDataPlayer()
		if update != nil && update.Player != nil && update.Player.PlayerInd == server.HostPlayerIndex {
			host = unit
			break
		}
	}
	server.JournalEntriesRemoveByMask4277B0(host, 0xE)
	for item := host.FirstItem(); item != nil; {
		next := item.NextItem()
		if item.Class().Has(object.ClassKey) {
			runtime.DelayedDelete(item)
		}
		item = next
	}
	*memmap.PtrUint32(0x5D4594, 2386832) = 1
}
func Nox_xxx_netSendChat_528AC0(a1 *server.Object, a2 string, a3 uint16) {
	GetServer().S().NetSendChat528AC0(a1, a2, a3)
}

func PrintToPlayers(text string) {
	words := append(utf16.Encode([]rune(text)), 0)
	broadcastFormattedPlayerText(0, &words[0], formatArguments{})
}
