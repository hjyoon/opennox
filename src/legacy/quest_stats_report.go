package legacy

import (
	"encoding/binary"
	"math/bits"
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type questStatsColumnStorage struct {
	names   **byte
	ips     *uint32
	classes *uint8
	scores  [8]*uint32
}

const (
	questStatsHeaderOffset_688DD8      = 0x688DD8 - 0x5D4594
	questStatsPacketSizeOffset_689548  = 0x689548 - 0x5D4594
	questStatsPlayerIndexOffset_6896B4 = 0x6896B4 - 0x5D4594
	questStatsSequenceOffset_6896BC    = 0x6896BC - 0x5D4594
	questStatsHeaderSizePE32           = 0x244
)

// Offsets into the Quest report header at PE32 00688DD8.
const (
	questStatsPlayerCountFieldOffset = 0x00  // PLRS, WORD
	questStatsWOLGameIDFieldOffset   = 0x04  // IDNO
	questStatsProductSKUFieldOffset  = 0x08  // GSKU
	questStatsGameTypeFieldOffset    = 0x0C  // GSTY
	questStatsTournamentFieldOffset  = 0x10  // TRNY
	questStatsDurationFieldOffset    = 0x14  // DURA
	questStatsScenarioFieldOffset    = 0x18  // SCEN
	questStatsServerNameFieldOffset  = 0x118 // GNAM
)

const (
	questStatsPlayerNameTag_598778  = 0x598778 - statsFieldTagBase_587000 // LGLS
	questStatsPlayerIPTag_598780    = 0x598780 - statsFieldTagBase_587000 // IPLS
	questStatsPlayerClassTag_598788 = 0x598788 - statsFieldTagBase_587000 // CLLS
	questStatsFirstScoreTag_598790  = 0x598790 - statsFieldTagBase_587000 // CSTS
	questStatsSequenceTag_598948    = 0x598948 - statsFieldTagBase_587000 // SEQU
)

var (
	questStatsColumns, _ = alloc.New(questStatsColumnStorage{})
	questStatsNameCount  int
)

func questStatsHeader() []byte {
	return memmap.Slice(0x5D4594, questStatsHeaderOffset_688DD8)[:questStatsHeaderSizePE32]
}

// fillQuestStatsHeader_426320 uses the published ID but the live game's name and flags.
func fillQuestStatsHeader_426320() {
	settings := (*server.Settings)(serverSettingsAddress_416640())
	game := (*server.Settings2)(gameSettingsRecordPointer_416590(server.GameSettingsLiveRecordIndex))
	header := questStatsHeader()
	binary.NativeEndian.PutUint16(header[questStatsPlayerCountFieldOffset:], uint16(CountRoundParticipants_40A770()))
	binary.NativeEndian.PutUint32(header[questStatsWOLGameIDFieldOffset:], settings.WOLGameID)
	binary.NativeEndian.PutUint32(header[questStatsProductSKUFieldOffset:], wolProductSKU_4200E0())
	ladder := noxflags.GameFlag(game.GameFlags).Has(noxflags.GameIndividualLadder | noxflags.GameClanLadder)
	header[questStatsTournamentFieldOffset] = byte(bool2int(ladder))
	const questGameType = 5
	binary.NativeEndian.PutUint32(header[questStatsGameTypeFieldOffset:], questGameType)
	statsCopyStringField(header[questStatsServerNameFieldOffset:][:server.SettingsServerNameSize+1], game.MapAndServerName[server.SettingsMapNameSize:])
	statsCopyStringField(header[questStatsScenarioFieldOffset:][:server.SettingsMapNameSize], game.MapAndServerName[:server.SettingsMapNameSize-1])
	clearQuestStatsColumns()
}

func statsCopyStringField(dst, src []byte) {
	n := copy(dst, src[:alloc.StrLenS(src)])
	clear(dst[n:])
}

func clearQuestStatsColumns() unsafe.Pointer {
	columns := questStatsColumns
	if columns.names != nil {
		names := unsafe.Slice(columns.names, questStatsNameCount)
		for i, name := range names {
			alloc.FreeWithCRT(unsafe.Pointer(name))
			names[i] = nil
		}
		alloc.FreeWithCRT(unsafe.Pointer(columns.names))
		columns.names = nil
	}
	questStatsNameCount = 0
	alloc.FreeWithCRT(unsafe.Pointer(columns.ips))
	alloc.FreeWithCRT(unsafe.Pointer(columns.classes))
	columns.ips, columns.classes = nil, nil
	lastScoreColumn := unsafe.Pointer(columns.scores[7])
	for i, score := range columns.scores {
		alloc.FreeWithCRT(unsafe.Pointer(score))
		columns.scores[i] = nil
	}
	return lastScoreColumn
}

func questStatsPlayerCount(header []byte) int {
	return int(int16(binary.NativeEndian.Uint16(header[questStatsPlayerCountFieldOffset:])))
}

func buildQuestStatsPlayers(columns *questStatsColumnStorage, header []byte) {
	binary.NativeEndian.PutUint16(header[questStatsPlayerCountFieldOffset:], uint16(CountQuestPlayers_4E3CE0()))
	count := questStatsPlayerCount(header)
	if count > 0 {
		clearQuestStatsColumns()
		questStatsNameCount = count
		columns.names = (**byte)(alloc.CallocC(uintptr(count), unsafe.Sizeof((*byte)(nil))))
		names := unsafe.Slice(columns.names, count)
		// The stored player name can occupy the full fixed-width field.
		const nameSize = len(server.Player{}.WOLLoginNameBuf) + 1
		for i := range names {
			names[i] = (*byte)(alloc.CallocC(uintptr(nameSize), 1))
		}
		columns.ips = (*uint32)(alloc.CallocC(uintptr(count), 4))
		columns.classes = (*uint8)(alloc.CallocC(uintptr(count), 1))
		var scores [8][]uint32
		for i := range columns.scores {
			columns.scores[i] = (*uint32)(alloc.CallocC(uintptr(count), 4))
			scores[i] = unsafe.Slice(columns.scores[i], count)
		}
		ips, classes := unsafe.Slice(columns.ips, count), unsafe.Slice(columns.classes, count)
		index := 0
		srv := GetServer().S()
		for player := srv.Players.First(); player != nil; player = srv.Players.Next(player) {
			if player.QuestParticipation == 0 {
				continue
			}
			dst := unsafe.Slice((*byte)(unsafe.Pointer(names[index])), nameSize)
			copy(dst, player.WOLLoginName())
			ips[index] = bits.ReverseBytes32(connectionIPWord554200(uint32(player.PlayerInd) + 1))
			classes[index] = uint8(player.PlayerClass())
			for column, value := range player.QuestStatsReportColumns() {
				scores[column][index] = value
			}
			scores[7][index] = srv.QuestPlayerScore4D6540(ntype.PlayerInd(player.PlayerInd), questStatsExponent4D66E0())
			index++
		}
	}
	statsReportedPlayerCount = uint32(questStatsPlayerCount(header))
}

func buildQuestStatsPacket(columns *questStatsColumnStorage, header []byte, length *uint32) []byte {
	var head *nativeStatsField
	fields := [...]struct {
		tag    uintptr
		kind   uint16
		offset int
	}{
		{0x598908 - statsFieldTagBase_587000, 6, questStatsWOLGameIDFieldOffset},
		{0x598910 - statsFieldTagBase_587000, 6, questStatsProductSKUFieldOffset},
		{0x598918 - statsFieldTagBase_587000, 6, questStatsGameTypeFieldOffset},
		{0x598920 - statsFieldTagBase_587000, 7, questStatsScenarioFieldOffset},
		{0x598928 - statsFieldTagBase_587000, 7, questStatsServerNameFieldOffset},
		{0x598930 - statsFieldTagBase_587000, 6, questStatsDurationFieldOffset},
		{0x598938 - statsFieldTagBase_587000, 2, questStatsTournamentFieldOffset},
		{0x598940 - statsFieldTagBase_587000, 3, questStatsPlayerCountFieldOffset},
	}
	for _, field := range fields {
		head = statsFieldFromHeader(head, statsFieldTag(field.tag), field.kind, header[field.offset:])
	}
	sequence := memmap.PtrUint32(0x5D4594, questStatsSequenceOffset_6896BC)
	head = statsFieldUint32(head, statsFieldTag(questStatsSequenceTag_598948), *sequence)
	current := memmap.PtrUint32(0x5D4594, questStatsPlayerIndexOffset_6896B4)
	*current = 0
	for count := questStatsPlayerCount(header); int(*current) < count; *current++ {
		index := *current
		name := unsafe.Slice(columns.names, count)[index]
		head = statsPrependField(head, statsPlayerTag(questStatsPlayerNameTag_598778, index), 7, 0, unsafe.Pointer(name))
		head = statsFieldUint32(head, statsPlayerTag(questStatsPlayerIPTag_598780, index), unsafe.Slice(columns.ips, count)[index])
		head = statsFieldUint8(head, statsPlayerTag(questStatsPlayerClassTag_598788, index), unsafe.Slice(columns.classes, count)[index])
		for i, score := range columns.scores {
			tag := statsPlayerTag(questStatsFirstScoreTag_598790+8*uintptr(i), index)
			head = statsFieldUint32(head, tag, unsafe.Slice(score, count)[index])
		}
	}
	packet := statsSerializeFields(head, length)
	*sequence++
	return packet
}

func finishQuestStatsReport() int32 {
	header := questStatsHeader()
	columns := questStatsColumns
	buildQuestStatsPlayers(columns, header)
	length := memmap.PtrUint32(0x5D4594, questStatsPacketSizeOffset_689548)
	packet := buildQuestStatsPacket(columns, header, length)
	return encodeStatsReportNative(packet, length, 0)
}
