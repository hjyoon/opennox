package legacy

import (
	"unicode/utf16"

	"github.com/opennox/libs/noxnet"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

const (
	ChapterEndScreenIndexOffset_81B120    = 0x81B120 - 0x5D4594 // GAME.EXE 005165A9 reads the screen index for the chapter-end packet.
	ChapterEndTransitionFlagOffset_81B124 = 0x81B124 - 0x5D4594 // GAME.EXE 005165A3 reads the startup-screen transition flag.
)

var sendChapterEndPacket4D9560 = func(recipient int32, packet [3]byte) int32 {
	return int32(GetServer().S().QueueUnsequencedImportantPacket_4E5420(int(recipient), packet[:], nil, 1))
}

// sendChapterEnd encodes the low screen byte and the exact transition
// predicate at GAME.EXE 004D9560. PE32 file offset 0x0D9560.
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

// finishChapter_516570 selects the controlling host or the final controlling
// player from the original player chain. GAME.EXE PE32 file offset 0x116570.
func finishChapter_516570() int32 {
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
	stage := memmap.Uint8(0x5D4594, ChapterEndScreenIndexOffset_81B120)
	endState := memmap.Int32(0x5D4594, ChapterEndTransitionFlagOffset_81B124)
	SetWorldDrawSuppressed_85B7C4(1)
	if player == nil {
		return 0
	}
	return sendChapterEnd(int32(player.PlayerInd), stage, endState)
}

func FinishChapter_516570() {
	finishChapter_516570()
}

// PrepareScriptStartupScreen_516600 uses the controlling host's unit,
// drops journal types matching mask 0xE, and marks carried keys for deletion.
// GAME.EXE PE32 file offset 0x116600.
func PrepareScriptStartupScreen_516600() {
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
	*memmap.PtrUint32(0x5D4594, ChapterEndTransitionFlagOffset_81B124) = 1
}
func Nox_xxx_netSendChat_528AC0(speaker *server.Object, message string, duration uint16) {
	GetServer().S().NetSendChat528AC0(speaker, message, duration)
}

func PrintToPlayers(text string) {
	words := append(utf16.Encode([]rune(text)), 0)
	broadcastFormattedPlayerText(0, &words[0], formatArguments{})
}

// PrintLocalizedToPlayers sends an ASCII string-table ID. GAME.EXE 00491ABE
// (PE32 file offset 0x91ABE) resolves this MSG_TEXT_MESSAGE form on the client.
func PrintLocalizedToPlayers(id strman.ID) {
	words := append(utf16.Encode([]rune(id)), 0)
	broadcastPlayerText(byte(noxnet.TextLocalized), &words[0])
}
