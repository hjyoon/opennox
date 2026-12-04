package legacy

import (
	"bytes"
	"encoding/binary"
	"time"
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type nativeStatsField struct {
	name   [4]byte
	kind   uint16
	length uint16
	data   unsafe.Pointer
	next   *nativeStatsField
}

func statsFieldData(kind, length uint16, data unsafe.Pointer) []byte {
	if kind == 7 {
		length = uint16(alloc.StrLen((*byte)(data)) + 1)
	}
	return unsafe.Slice((*byte)(data), int(length))
}

func statsPrependField(head *nativeStatsField, name string, kind, length uint16, data unsafe.Pointer) *nativeStatsField {
	payload := bytes.Clone(statsFieldData(kind, length, data))
	field := &nativeStatsField{
		kind: kind, length: uint16(len(payload)), data: unsafe.Pointer(unsafe.SliceData(payload)), next: head,
	}
	copy(field.name[:], name)
	return field
}

func statsFieldUint8(head *nativeStatsField, name string, value uint8) *nativeStatsField {
	return statsPrependField(head, name, 2, 1, unsafe.Pointer(&value))
}

func statsFieldUint16(head *nativeStatsField, name string, value uint16) *nativeStatsField {
	return statsPrependField(head, name, 3, 2, unsafe.Pointer(&value))
}

func statsFieldUint32(head *nativeStatsField, name string, value uint32) *nativeStatsField {
	return statsPrependField(head, name, 6, 4, unsafe.Pointer(&value))
}

func statsFieldString(head *nativeStatsField, name, value string) *nativeStatsField {
	chars := append([]byte(value), 0)
	return statsPrependField(head, name, 7, 0, unsafe.Pointer(&chars[0]))
}

func statsSerializeFields(head *nativeStatsField, length *uint32) []byte {
	*length = 4
	for field := head; field != nil; field = field.next {
		*length += uint32(8 + ((int(field.length) + 3) &^ 3))
	}
	out := make([]byte, int(*length))
	binary.BigEndian.PutUint16(out, uint16(*length))
	cursor := out[4:]
	for field := head; field != nil; field = field.next {
		copy(cursor, field.name[:])
		binary.BigEndian.PutUint16(cursor[4:], field.kind)
		binary.BigEndian.PutUint16(cursor[6:], field.length)
		data := unsafe.Slice((*byte)(field.data), int(field.length))
		switch field.kind {
		case 3, 4:
			binary.BigEndian.PutUint16(cursor[8:], binary.NativeEndian.Uint16(data))
		case 5, 6:
			binary.BigEndian.PutUint32(cursor[8:], binary.NativeEndian.Uint32(data))
		default:
			copy(cursor[8:], data)
		}
		cursor = cursor[8+((int(field.length)+3)&^3):]
	}
	return out
}

type nativeStatsColumns struct {
	names        []string
	ips, teams   []uint32
	classes      []uint8
	active       []uint8
	durations    []uint32
	participants []uint8
	pairs        []byte
}

var statsBulkColumns nativeStatsColumns

func (c *nativeStatsColumns) buildPlayers(header, records []byte, count int) {
	c.names = make([]string, count)
	c.ips = make([]uint32, count)
	c.teams = make([]uint32, count)
	c.classes = make([]uint8, count)
	c.active = make([]uint8, count)
	c.durations = make([]uint32, count)
	c.participants = make([]uint8, count)
	for i := range count {
		field := records[32*i : 32*(i+1)]
		c.names[i] = alloc.GoStringS(field)
		c.ips[i] = binary.NativeEndian.Uint32(field[12:])
		c.teams[i] = binary.NativeEndian.Uint32(field[16:])
		c.classes[i], c.active[i], c.participants[i] = field[20], field[21], field[28]
		elapsed := uint32(time.Now().Unix()) - binary.NativeEndian.Uint32(field[24:])
		binary.NativeEndian.PutUint32(field[24:], elapsed)
		c.durations[i] = elapsed
	}
	binary.NativeEndian.PutUint16(header[6:], uint16(count))
	statsReportedPlayerCount = uint32(count)
}

func (c *nativeStatsColumns) buildPairs(records []byte, count uint32) {
	c.pairs = append([]byte(nil), records[:2*count]...)
	*memmap.PtrUint32(0x5D4594, 741308) = count
}

func statsFieldTag(offset uintptr) string {
	return alloc.GoStringS(memmap.PtrT[[4]byte](0x587000, offset)[:])
}

func statsPlayerTag(offset uintptr, index uint32) string {
	*memmap.PtrUint8(0x587000, offset+3) = byte(index + '0')
	return statsFieldTag(offset)
}

func statsBuildPacket(columns *nativeStatsColumns, header []byte, mode int, pairs int16, length *uint32) []byte {
	var head *nativeStatsField
	fields := [...]struct {
		name   string
		kind   uint16
		offset int
	}{
		{"MXPL", 6, 8}, {"IDNO", 6, 12}, {"GSKU", 6, 16}, {"GSTY", 6, 20}, {"CLGM", 2, 24},
		{"LIMT", 6, 32}, {"TLMT", 6, 36}, {"RSTC", 2, 40}, {"MINE", 6, 44}, {"MAXE", 6, 48},
		{"MINP", 6, 52}, {"MAXP", 6, 56}, {"VIDM", 2, 60}, {"SVRS", 2, 61}, {"NTMS", 2, 25},
		{"SCEN", 7, 96}, {"GNAM", 7, 352}, {"SPL1", 6, 64}, {"SPL2", 6, 68}, {"SPL3", 6, 72},
		{"ARMR", 6, 88}, {"WPN1", 2, 84}, {"WPN2", 2, 85}, {"WPN3", 2, 86}, {"STAF", 6, 92},
		{"DURA", 6, 28},
	}
	for _, field := range fields {
		data := header[field.offset:]
		switch field.kind {
		case 6:
			head = statsFieldUint32(head, field.name, binary.NativeEndian.Uint32(data))
		case 2:
			head = statsFieldUint8(head, field.name, data[0])
		case 7:
			head = statsPrependField(head, field.name, 7, 0, unsafe.Pointer(&data[0]))
		}
	}
	head = statsFieldUint8(head, "FINI", 1)
	head = statsFieldUint8(head, "TRNY", header[26])
	sequence := memmap.PtrUint32(0x5D4594, 741668)
	switch mode {
	case 0:
		*sequence = 0
		head = statsFieldUint32(head, "SEQU", 0)
		head = statsFieldUint8(head, "ENDF", 0)
		head = statsFieldUint16(head, statsFieldTag(71872), 0xffff)
	case 1, 2:
		*sequence++
		head = statsFieldUint32(head, "SEQU", *sequence)
		head = statsFieldUint8(head, "ENDF", uint8(bool2int(mode == 2)))
		playerTag, pairTag := uintptr(71928), uintptr(71936)
		if mode == 2 {
			playerTag, pairTag = 71896, 71904
		}
		count := binary.NativeEndian.Uint16(header[6:])
		head = statsFieldUint16(head, statsFieldTag(playerTag), count)
		current := memmap.PtrUint32(0x5D4594, 741660)
		*current = 0
		for int32(*current) < int32(int16(count)) {
			i := *current
			head = statsFieldString(head, statsPlayerTag(71488, i), columns.names[i])
			head = statsFieldUint32(head, statsPlayerTag(71496, i), columns.ips[i])
			head = statsFieldUint32(head, statsPlayerTag(71512, i), columns.teams[i])
			head = statsFieldUint8(head, statsPlayerTag(71504, i), columns.classes[i])
			head = statsFieldUint8(head, statsPlayerTag(71520, i), columns.active[i])
			head = statsFieldUint32(head, statsPlayerTag(71528, i), columns.durations[i])
			head = statsFieldUint8(head, statsPlayerTag(71536, i), columns.participants[i])
			*current++
		}
		pairLength := uint16(2 * int(pairs))
		data := columns.pairs[:int(pairLength)]
		head = statsPrependField(head, statsFieldTag(pairTag), 20, pairLength, unsafe.Pointer(unsafe.SliceData(data)))
	}
	return statsSerializeFields(head, length)
}

func statsReport(columns *nativeStatsColumns, header []byte, mode int) int32 {
	length := memmap.PtrUint32(0x5D4594, 741312)
	packet := statsBuildPacket(columns, header, mode, memmap.Int16(0x5D4594, 741308), length)
	return encodeStatsReportNative(packet, length, uint16(mode))
}

func encodeStatsReportNative(packet []byte, length *uint32, port uint16) int32 {
	if encoded := statsPacketEnvelope(packet); encoded != nil {
		*length = uint32(len(encoded))
	} else {
		*length = ^uint32(1)
	}
	var address [128]byte
	if wolGameresEndpoint(&address[0], &port) != 0 {
		abortWOLStatsReport()
	}
	return 1
}

func flushStatsReport4263C0() int32 {
	if !noxflags.HasGame(noxflags.GameOnline) {
		return 0
	}
	if noxflags.HasGame(noxflags.GameModeQuest) {
		return 1
	}
	header := memmap.Slice(0x5D4594, 599476)
	players := memmap.Slice(0x5D4594, 600124)[:0x2000]
	pairs := memmap.Slice(0x5D4594, 608320)[:0x20000]
	statsBulkColumns.buildPlayers(header, players, int(statsPlayerCount))
	statsBulkColumns.buildPairs(pairs, statsKillPairCount)
	binary.NativeEndian.PutUint32(header[28:], uint32(time.Now().Unix())-statsStartStamp)
	statsReport(&statsBulkColumns, header, 1)

	clear(players)
	clear(pairs)
	statsPlayerCount, statsKillPairCount = 0, 0
	playersByIndex := &GetServer().S().Players
	for pl := playersByIndex.First(); pl != nil; pl = playersByIndex.Next(pl) {
		pl.StatsRecordIndex = -1
	}
	if host := playersByIndex.ByInd(31); host != nil {
		statsTrackPlayer425F10(host)
	}
	for pl := playersByIndex.First(); pl != nil; pl = playersByIndex.Next(pl) {
		if pl.PlayerInd != 31 {
			statsTrackPlayer425F10(pl)
		}
	}
	return 0
}

var statsPlayerCount, statsKillPairCount, statsStartStamp, statsReportedPlayerCount uint32

func Get_dword_5d4594_608316() uint32 { return statsPlayerCount }

func Set_dword_5d4594_608316(value uint32) { statsPlayerCount = value }

func Nox_xxx_net_4263C0() { flushStatsReport4263C0() }
