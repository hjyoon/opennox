package legacy

import (
	"bytes"
	"encoding/binary"
	"iter"
	"net"
	"slices"
	"strconv"
	"strings"
	"time"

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

type statsField struct {
	name [4]byte
	kind uint16
	data []byte
}

type statsFields []statsField

func (fields *statsFields) add(name string, kind uint16, data []byte) {
	length := uint16(len(data))
	field := statsField{kind: kind, data: bytes.Clone(data[:length])}
	copy(field.name[:], name)
	*fields = append(*fields, field)
}

func (fields *statsFields) addUint8(name string, value uint8) {
	fields.add(name, 2, []byte{value})
}

func (fields *statsFields) addUint16(name string, value uint16) {
	var data [2]byte
	binary.NativeEndian.PutUint16(data[:], value)
	fields.add(name, 3, data[:])
}

func (fields *statsFields) addUint32(name string, value uint32) {
	var data [4]byte
	binary.NativeEndian.PutUint32(data[:], value)
	fields.add(name, 6, data[:])
}

func (fields *statsFields) addString(name, value string) {
	value, _, _ = strings.Cut(value, "\x00")
	fields.add(name, 7, append([]byte(value), 0))
}

func (fields *statsFields) addHeader(name string, kind uint16, data []byte) {
	switch kind {
	case 2:
		fields.add(name, kind, data[:1])
	case 3:
		fields.add(name, kind, data[:2])
	case 6:
		fields.add(name, kind, data[:4])
	case 7:
		fields.addString(name, alloc.GoStringS(data))
	}
}

func (fields statsFields) packet(length *uint32) []byte {
	// GAME.EXE prepends each field, so the newest field appears first.
	return statsSerializeFields(slices.Backward(fields), length)
}

// statsSerializeFields measures and writes fields in the order of the supplied
// slice traversal, as GAME.EXE 0042C480 does with its linked list.
func statsSerializeFields(fields iter.Seq2[int, statsField], length *uint32) []byte {
	*length = 4
	for _, field := range fields {
		*length += uint32(8 + ((len(field.data) + 3) &^ 3))
	}
	out := make([]byte, int(*length))
	binary.BigEndian.PutUint16(out, uint16(*length))
	cursor := out[4:]
	for _, field := range fields {
		copy(cursor, field.name[:])
		binary.BigEndian.PutUint16(cursor[4:], field.kind)
		data := field.data
		binary.BigEndian.PutUint16(cursor[6:], uint16(len(data)))
		switch field.kind {
		case 3, 4:
			binary.BigEndian.PutUint16(cursor[8:], binary.NativeEndian.Uint16(data))
		case 5, 6:
			binary.BigEndian.PutUint32(cursor[8:], binary.NativeEndian.Uint32(data))
		default:
			copy(cursor[8:], data)
		}
		cursor = cursor[8+((len(data)+3)&^3):]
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

// The original releases +0x260..+0x26c and +0x27c only. The three
// intervening columns still belong to the report.
func (c *nativeStatsColumns) releaseLegacyGameStatsReportColumns_428910() {
	c.names, c.ips, c.teams = nil, nil, nil
	c.classes, c.pairs = nil, nil
}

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
	var reportFields statsFields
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
		reportFields.addHeader(field.name, field.kind, header[field.offset:])
	}
	reportFields.addUint8("FINI", 1)
	reportFields.addUint8("TRNY", header[gameStatsTournamentFieldOffset])
	sequence := memmap.PtrUint32(0x5D4594, 741668)
	switch mode {
	case gameStatsReportInitial:
		*sequence = 0
		reportFields.addUint32("SEQU", 0)
		reportFields.addUint8("ENDF", 0)
		reportFields.addUint16(statsFieldTag(71872), 0xffff)
	case gameStatsReportInterim, gameStatsReportFinal:
		*sequence++
		reportFields.addUint32("SEQU", *sequence)
		reportFields.addUint8("ENDF", uint8(bool2int(mode == gameStatsReportFinal)))
		playerTag, pairTag := uintptr(71928), uintptr(71936)
		if mode == gameStatsReportFinal {
			playerTag, pairTag = 71896, 71904
		}
		count := binary.NativeEndian.Uint16(header[gameStatsPlayerCountFieldOffset:])
		reportFields.addUint16(statsFieldTag(playerTag), count)
		current := memmap.PtrUint32(0x5D4594, 741660)
		*current = 0
		for int32(*current) < int32(int16(count)) {
			i := *current
			reportFields.addString(statsPlayerTag(71488, i), columns.names[i])
			reportFields.addUint32(statsPlayerTag(71496, i), columns.ips[i])
			reportFields.addUint32(statsPlayerTag(71512, i), columns.teams[i])
			reportFields.addUint8(statsPlayerTag(71504, i), columns.classes[i])
			reportFields.addUint8(statsPlayerTag(71520, i), columns.active[i])
			reportFields.addUint32(statsPlayerTag(71528, i), columns.durations[i])
			reportFields.addUint8(statsPlayerTag(71536, i), columns.participants[i])
			*current++
		}
		pairLength := uint16(2 * int(pairs))
		data := columns.pairs[:int(pairLength)]
		reportFields.add(statsFieldTag(pairTag), 20, data)
	}
	return reportFields.packet(length)
}

func statsReport(columns *nativeStatsColumns, header []byte, mode int) int32 {
	length := memmap.PtrUint32(0x5D4594, gameStatsPacketSizeOffset_689554)
	packet := statsBuildPacket(columns, header, mode, memmap.Int16(0x5D4594, gameStatsPairCountOffset_689550), length)
	return encodeStatsReportNative(packet, length)
}

func encodeStatsReportNative(packet []byte, length *uint32) int32 {
	encoded := buildWestwoodStatsEnvelope_42A8B0(packet)
	if encoded != nil {
		*length = uint32(len(encoded))
	} else {
		*length = ^uint32(1)
	}
	var address [128]byte
	var port uint16
	var endpoint string
	if wolGameresEndpoint_420360(&address[0], &port) != 0 {
		endpoint = net.JoinHostPort(alloc.GoStringS(address[:]), strconv.Itoa(int(port)))
	} else {
		endpoint, _ = westwoodGameresService()
	}
	if endpoint == "" {
		return 1
	}
	return int32(bool2int(startWOLGameresUpload_40DEA0(endpoint, encoded)))
}

func flushStatsReport4263C0() int32 {
	if !noxflags.HasGame(noxflags.GameOnline) {
		return 0
	}
	if noxflags.HasGame(noxflags.GameModeQuest) {
		return 1
	}
	header := memmap.Slice(0x5D4594, gameStatsHeaderOffset_666B48)
	players := memmap.Slice(0x5D4594, statsPlayerRecordsOffset_666DD0)[:statsPlayerRecordsSize]
	pairs := memmap.Slice(0x5D4594, statsKillPairRecordsOffset_668DD4)[:0x20000]
	statsBulkColumns.buildPlayers(header, players, int(statsPlayerCount_668DD0))
	statsBulkColumns.buildPairs(pairs, statsKillPairCount_688DD4)
	binary.NativeEndian.PutUint32(header[gameStatsDurationFieldOffset:], uint32(time.Now().Unix())-statsStartedUnix_666DC8)
	statsReport(&statsBulkColumns, header, gameStatsReportInterim)

	clear(players)
	clear(pairs)
	statsPlayerCount_668DD0, statsKillPairCount_688DD4 = 0, 0
	rebuildSessionStatsPlayers_4260B8(GetServer().S())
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
