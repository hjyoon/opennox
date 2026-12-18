package legacy

import (
	"encoding/binary"
	"math/bits"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type questStatsPlayer struct {
	login string
	ip    uint32
	class uint8
	stats [8]uint32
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
	resetNativeQuestStatsColumns()
}

func statsCopyStringField(dst, src []byte) {
	n := copy(dst, src[:alloc.StrLenS(src)])
	clear(dst[n:])
}

func questStatsPlayerCount(header []byte) int {
	return int(int16(binary.NativeEndian.Uint16(header[questStatsPlayerCountFieldOffset:])))
}

func buildQuestStatsPlayers(header []byte) []questStatsPlayer {
	binary.NativeEndian.PutUint16(header[questStatsPlayerCountFieldOffset:], uint16(CountQuestPlayers_4E3CE0()))
	count := questStatsPlayerCount(header)
	var players []questStatsPlayer
	if count > 0 {
		resetNativeQuestStatsColumns()
		players = make([]questStatsPlayer, count)
		index := 0
		srv := GetServer().S()
		for player := srv.Players.First(); player != nil; player = srv.Players.Next(player) {
			if player.QuestParticipation == 0 {
				continue
			}
			row := &players[index]
			row.login = player.WOLLoginName()
			row.ip = bits.ReverseBytes32(connectionIPWord554200(uint32(player.PlayerInd) + 1))
			row.class = uint8(player.PlayerClass())
			stats := player.QuestStatsReportColumns()
			copy(row.stats[:], stats[:])
			row.stats[7] = srv.QuestPlayerScore4D6540(ntype.PlayerInd(player.PlayerInd), questStatsExponent4D66E0())
			index++
		}
		storeNativeQuestStatsColumns(players)
	}
	statsReportedPlayerCount = uint32(count)
	return players
}

func buildQuestStatsPacket(players []questStatsPlayer, header []byte, length *uint32) []byte {
	var fields statsFields
	headerFields := [...]struct {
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
	for _, field := range headerFields {
		fields.addHeader(statsFieldTag(field.tag), field.kind, header[field.offset:])
	}
	sequence := memmap.PtrUint32(0x5D4594, questStatsSequenceOffset_6896BC)
	fields.addUint32(statsFieldTag(questStatsSequenceTag_598948), *sequence)
	current := memmap.PtrUint32(0x5D4594, questStatsPlayerIndexOffset_6896B4)
	*current = 0
	for count := questStatsPlayerCount(header); int(*current) < count; *current++ {
		index := *current
		player := &players[index]
		fields.addString(statsPlayerTag(questStatsPlayerNameTag_598778, index), player.login)
		fields.addUint32(statsPlayerTag(questStatsPlayerIPTag_598780, index), player.ip)
		fields.addUint8(statsPlayerTag(questStatsPlayerClassTag_598788, index), player.class)
		for i, score := range player.stats {
			tag := statsPlayerTag(questStatsFirstScoreTag_598790+8*uintptr(i), index)
			fields.addUint32(tag, score)
		}
	}
	packet := fields.packet(length)
	*sequence++
	return packet
}

func finishQuestStatsReport() int32 {
	header := questStatsHeader()
	players := buildQuestStatsPlayers(header)
	length := memmap.PtrUint32(0x5D4594, questStatsPacketSizeOffset_689548)
	packet := buildQuestStatsPacket(players, header, length)
	return encodeStatsReportNative(packet, length, 0)
}
