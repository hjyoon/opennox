package legacy

import (
	"encoding/binary"
	"math/bits"
	"unsafe"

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
	questStatsHeaderBase = 739396
	questStatsHeaderSize = 580
)

var (
	questStatsColumns, _ = alloc.New(questStatsColumnStorage{})
	questStatsNameCount  int
)

func questStatsHeader() []byte {
	return memmap.Slice(0x5D4594, questStatsHeaderBase)[:questStatsHeaderSize]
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
	return int(int16(binary.NativeEndian.Uint16(header)))
}

func buildQuestStatsPlayers(columns *questStatsColumnStorage, header []byte) {
	binary.NativeEndian.PutUint16(header, uint16(CountQuestPlayers_4E3CE0()))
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
		{71944, 6, 4}, {71952, 6, 8}, {71960, 6, 12}, {71968, 7, 24},
		{71976, 7, 280}, {71984, 6, 20}, {71992, 2, 16}, {72000, 3, 0},
	}
	for _, field := range fields {
		tag, data := statsFieldTag(field.tag), header[field.offset:]
		switch field.kind {
		case 6:
			head = statsFieldUint32(head, tag, binary.NativeEndian.Uint32(data))
		case 3:
			head = statsFieldUint16(head, tag, binary.NativeEndian.Uint16(data))
		case 7:
			head = statsPrependField(head, tag, 7, 0, unsafe.Pointer(&data[0]))
		case 2:
			head = statsFieldUint8(head, tag, data[0])
		}
	}
	sequence := memmap.PtrUint32(0x5D4594, 741672)
	head = statsFieldUint32(head, statsFieldTag(72008), *sequence)
	current := memmap.PtrUint32(0x5D4594, 741664)
	*current = 0
	for count := questStatsPlayerCount(header); int(*current) < count; *current++ {
		index := *current
		name := unsafe.Slice(columns.names, count)[index]
		head = statsPrependField(head, statsPlayerTag(71544, index), 7, 0, unsafe.Pointer(name))
		head = statsFieldUint32(head, statsPlayerTag(71552, index), unsafe.Slice(columns.ips, count)[index])
		head = statsFieldUint8(head, statsPlayerTag(71560, index), unsafe.Slice(columns.classes, count)[index])
		for i, score := range columns.scores {
			tag := statsPlayerTag(71568+8*uintptr(i), index)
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
	length := memmap.PtrUint32(0x5D4594, 741300)
	packet := buildQuestStatsPacket(columns, header, length)
	return encodeStatsReportNative(packet, length, 0)
}
