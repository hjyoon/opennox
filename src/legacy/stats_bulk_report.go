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

const (
	gameStatsReportInitial = 0
	gameStatsReportInterim = 1
	gameStatsReportFinal   = 2

	gameStatsHeaderOffset_666B48     = 0x666B48 - 0x5D4594
	gameStatsPairCountOffset_689550  = 0x689550 - 0x5D4594
	gameStatsPacketSizeOffset_689554 = 0x689554 - 0x5D4594
	statsFieldTagBase_587000         = 0x587000
)

// Offsets into the packed report header at PE32 00666B48.
const (
	gameStatsPlayerCountFieldOffset   = 0x06  // Cleared after the initial report at 0042612E.
	gameStatsMaxPlayersFieldOffset    = 0x08  // MXPL.
	gameStatsWOLGameIDFieldOffset     = 0x0C  // IDNO.
	gameStatsProductSKUFieldOffset    = 0x10  // GSKU.
	gameStatsGameTypeFieldOffset      = 0x14  // GSTY.
	gameStatsClanGameFieldOffset      = 0x18  // CLGM.
	gameStatsTeamCountFieldOffset     = 0x19  // NTMS.
	gameStatsTournamentFieldOffset    = 0x1A  // TRNY.
	gameStatsDurationFieldOffset      = 0x1C  // DURA.
	gameStatsScoreLimitFieldOffset    = 0x20  // LIMT.
	gameStatsTimeLimitFieldOffset     = 0x24  // TLMT.
	gameStatsAccessFlagsFieldOffset   = 0x28  // RSTC.
	gameStatsMinExperienceFieldOffset = 0x2C  // MINE.
	gameStatsMaxExperienceFieldOffset = 0x30  // MAXE.
	gameStatsMinPingFieldOffset       = 0x34  // MINP.
	gameStatsMaxPingFieldOffset       = 0x38  // MAXP.
	gameStatsVideoModeFieldOffset     = 0x3C  // VIDM.
	gameStatsVisibilityFieldOffset    = 0x3D  // SVRS.
	gameStatsRuleCopyFieldOffset      = 0x40  // First spell mask word, SPL1.
	gameStatsSecondSpellMaskOffset    = 0x44  // SPL2.
	gameStatsThirdSpellMaskOffset     = 0x48  // SPL3.
	gameStatsWeaponMaskFieldOffset    = 0x54  // WPN1, WPN2 and WPN3 use the first three bytes.
	gameStatsArmorMaskFieldOffset     = 0x58  // ARMR.
	gameStatsSTAFFieldOffset          = 0x5C  // STAF.
	gameStatsScenarioFieldOffset      = 0x60  // SCEN.
	gameStatsGameNameFieldOffset      = 0x160 // GNAM.
	gameStatsResetWordsFieldOffset    = 0x260 // Four DWORDs cleared at 004262FB–0042630F.
	gameStatsResetTailFieldOffset     = 0x27C // DWORD cleared at 004262F5.
	gameStatsHeaderSizePE32           = 0x280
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

func statsFieldFromHeader(head *nativeStatsField, name string, kind uint16, data []byte) *nativeStatsField {
	switch kind {
	case 2:
		return statsFieldUint8(head, name, data[0])
	case 3:
		return statsFieldUint16(head, name, binary.NativeEndian.Uint16(data))
	case 6:
		return statsFieldUint32(head, name, binary.NativeEndian.Uint32(data))
	case 7:
		return statsPrependField(head, name, 7, 0, unsafe.Pointer(&data[0]))
	}
	return head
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
		record := records[statsPlayerRecordSize*i : statsPlayerRecordSize*(i+1)]
		c.names[i] = alloc.GoStringS(record)
		c.ips[i] = binary.NativeEndian.Uint32(record[statsPlayerIPFieldOffset:])
		c.teams[i] = binary.NativeEndian.Uint32(record[statsPlayerTeamFieldOffset:])
		c.classes[i] = record[statsPlayerClassFieldOffset]
		c.active[i] = record[statsPlayerDisconnectReasonFieldOffset]
		c.participants[i] = record[statsPlayerParticipationFieldOffset]
		elapsed := uint32(time.Now().Unix()) - binary.NativeEndian.Uint32(record[statsPlayerTimeFieldOffset:])
		binary.NativeEndian.PutUint32(record[statsPlayerTimeFieldOffset:], elapsed)
		c.durations[i] = elapsed
	}
	binary.NativeEndian.PutUint16(header[gameStatsPlayerCountFieldOffset:], uint16(count))
	statsReportedPlayerCount = uint32(count)
}

func (c *nativeStatsColumns) buildPairs(records []byte, count uint32) {
	c.pairs = append([]byte(nil), records[:2*count]...)
	*memmap.PtrUint32(0x5D4594, gameStatsPairCountOffset_689550) = count
}

func statsFieldTag(offset uintptr) string {
	return alloc.GoStringS(memmap.PtrT[[4]byte](statsFieldTagBase_587000, offset)[:])
}

func statsPlayerTag(offset uintptr, index uint32) string {
	*memmap.PtrUint8(statsFieldTagBase_587000, offset+3) = byte(index + '0')
	return statsFieldTag(offset)
}

func statsBuildPacket(columns *nativeStatsColumns, header []byte, mode int, pairs int16, length *uint32) []byte {
	var head *nativeStatsField
	fields := [...]struct {
		name   string
		kind   uint16
		offset int
	}{
		{"MXPL", 6, gameStatsMaxPlayersFieldOffset}, {"IDNO", 6, gameStatsWOLGameIDFieldOffset},
		{"GSKU", 6, gameStatsProductSKUFieldOffset}, {"GSTY", 6, gameStatsGameTypeFieldOffset}, {"CLGM", 2, gameStatsClanGameFieldOffset},
		{"LIMT", 6, gameStatsScoreLimitFieldOffset}, {"TLMT", 6, gameStatsTimeLimitFieldOffset}, {"RSTC", 2, gameStatsAccessFlagsFieldOffset},
		{"MINE", 6, gameStatsMinExperienceFieldOffset}, {"MAXE", 6, gameStatsMaxExperienceFieldOffset},
		{"MINP", 6, gameStatsMinPingFieldOffset}, {"MAXP", 6, gameStatsMaxPingFieldOffset},
		{"VIDM", 2, gameStatsVideoModeFieldOffset}, {"SVRS", 2, gameStatsVisibilityFieldOffset}, {"NTMS", 2, gameStatsTeamCountFieldOffset},
		{"SCEN", 7, gameStatsScenarioFieldOffset}, {"GNAM", 7, gameStatsGameNameFieldOffset},
		{"SPL1", 6, gameStatsRuleCopyFieldOffset}, {"SPL2", 6, gameStatsSecondSpellMaskOffset}, {"SPL3", 6, gameStatsThirdSpellMaskOffset},
		{"ARMR", 6, gameStatsArmorMaskFieldOffset}, {"WPN1", 2, gameStatsWeaponMaskFieldOffset},
		{"WPN2", 2, gameStatsWeaponMaskFieldOffset + 1}, {"WPN3", 2, gameStatsWeaponMaskFieldOffset + 2}, {"STAF", 6, gameStatsSTAFFieldOffset},
		{"DURA", 6, gameStatsDurationFieldOffset},
	}
	for _, field := range fields {
		head = statsFieldFromHeader(head, field.name, field.kind, header[field.offset:])
	}
	head = statsFieldUint8(head, "FINI", 1)
	head = statsFieldUint8(head, "TRNY", header[gameStatsTournamentFieldOffset])
	sequence := memmap.PtrUint32(0x5D4594, 741668)
	switch mode {
	case gameStatsReportInitial:
		*sequence = 0
		head = statsFieldUint32(head, "SEQU", 0)
		head = statsFieldUint8(head, "ENDF", 0)
		head = statsFieldUint16(head, statsFieldTag(71872), 0xffff)
	case gameStatsReportInterim, gameStatsReportFinal:
		*sequence++
		head = statsFieldUint32(head, "SEQU", *sequence)
		head = statsFieldUint8(head, "ENDF", uint8(bool2int(mode == gameStatsReportFinal)))
		playerTag, pairTag := uintptr(71928), uintptr(71936)
		if mode == gameStatsReportFinal {
			playerTag, pairTag = 71896, 71904
		}
		count := binary.NativeEndian.Uint16(header[gameStatsPlayerCountFieldOffset:])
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
	length := memmap.PtrUint32(0x5D4594, gameStatsPacketSizeOffset_689554)
	packet := statsBuildPacket(columns, header, mode, memmap.Int16(0x5D4594, gameStatsPairCountOffset_689550), length)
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
	header := memmap.Slice(0x5D4594, gameStatsHeaderOffset_666B48)
	players := memmap.Slice(0x5D4594, statsPlayerRecordsOffset_666DD0)[:0x2000]
	pairs := memmap.Slice(0x5D4594, statsKillPairRecordsOffset_668DD4)[:0x20000]
	statsBulkColumns.buildPlayers(header, players, int(statsPlayerCount_668DD0))
	statsBulkColumns.buildPairs(pairs, statsKillPairCount_688DD4)
	binary.NativeEndian.PutUint32(header[gameStatsDurationFieldOffset:], uint32(time.Now().Unix())-statsStartedUnix_666DC8)
	statsReport(&statsBulkColumns, header, gameStatsReportInterim)

	clear(players)
	clear(pairs)
	statsPlayerCount_668DD0, statsKillPairCount_688DD4 = 0, 0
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

var (
	statsPlayerCount_668DD0   uint32 // 00425F63 increments the tracked record count.
	statsKillPairCount_688DD4 uint32 // 00425E76 advances the kill pair count.
	statsStartedUnix_666DC8   uint32 // 00426074 stores the session start timestamp.
	statsReportedPlayerCount  uint32
)

func TrackedStatsPlayerCount_668DD0() uint32 { return statsPlayerCount_668DD0 }

func SetTrackedStatsPlayerCount_668DD0(value uint32) { statsPlayerCount_668DD0 = value }

func FlushGameStatsReport_4263C0() { flushStatsReport4263C0() }
