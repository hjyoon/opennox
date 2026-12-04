package legacy

import (
	"encoding/binary"
	"time"
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func Sub_426060() {
	Set_dword_5d4594_608316(0)
	statsStartStamp = uint32(time.Now().Unix())
	srv := GetServer().S()
	port := int32(int16(srv.ServerPort()))
	setStatsDestination(alloc.InternCString(srv.GetOwnIP()), port)
	if noxflags.HasGame(noxflags.GameModeQuest) {
		settings := (*[44]byte)(serverSettingsAddress_416640())
		game := (*[54]byte)(cliGamedataNative416590(0))
		header := questStatsHeader()
		binary.NativeEndian.PutUint16(header, uint16(CountRoundParticipants_40A770()))
		binary.NativeEndian.PutUint32(header[4:], binary.NativeEndian.Uint32(settings[40:]))
		binary.NativeEndian.PutUint32(header[8:], memmap.Uint32(0x587000, 60072))
		header[16] = byte(bool2int(game[53]&0xc0 != 0))
		binary.NativeEndian.PutUint32(header[12:], 5)
		statsCopyStringField(header[280:296], game[9:24])
		statsCopyStringField(header[24:33], game[:8])
		clearQuestStatsColumns()
		return
	}
	if !noxflags.HasGame(noxflags.GameOnline) {
		return
	}
	for player := srv.Players.First(); player != nil; player = srv.Players.Next(player) {
		player.StatsRecordIndex = -1
	}
	if host := srv.Players.ByInd(31); host != nil {
		statsTrackPlayer425F10(host)
	}
	for player := srv.Players.First(); player != nil; player = srv.Players.Next(player) {
		if player.PlayerInd != 31 {
			statsTrackPlayer425F10(player)
		}
	}
	fillSessionStatsHeader()
	sendSessionStatsReport(0)
	*memmap.PtrUint16(0x5D4594, 599482) = 0
}

func fillSessionStatsHeader() {
	if !noxflags.HasGame(noxflags.GameOnline) || noxflags.HasGame(noxflags.GameModeQuest) {
		return
	}
	settings := (*[109]byte)(serverSettingsAddress_416640())
	data := (*[124]byte)(cliGamedataNative416590(0))
	*memmap.PtrUint16(0x5D4594, 599482) = uint16(settings[103])
	*memmap.PtrUint32(0x5D4594, 599484) = uint32(settings[104])
	*memmap.PtrUint32(0x5D4594, 599488) = binary.LittleEndian.Uint32(settings[40:])
	*memmap.PtrUint32(0x5D4594, 599492) = memmap.Uint32(0x587000, 60072)
	*memmap.PtrUint8(0x5D4594, 599502) = byte(bool2int(data[53]&0xc0 != 0))
	mode := binary.LittleEndian.Uint16(data[52:])
	for report, flag := range [...]uint16{0x100, 0x20, 0x40, 0x10, 0x400} {
		if mode&flag != 0 {
			// GSTY is a DWORD at byte offset 20 of the packed report header.
			*memmap.PtrUint32(0x5D4594, 599496) = uint32(report)
			break
		}
	}
	*memmap.PtrUint8(0x5D4594, 599500) = byte(bool2int(data[53]&0x40 == 0))
	*memmap.PtrUint32(0x5D4594, 599508) = uint32(binary.LittleEndian.Uint16(data[54:]))
	*memmap.PtrUint32(0x5D4594, 599512) = uint32(data[56])
	*memmap.PtrUint8(0x5D4594, 599516) = settings[100]
	*memmap.PtrUint32(0x5D4594, 599520) = uint32(settings[101] & 0xf)
	*memmap.PtrUint32(0x5D4594, 599524) = uint32(settings[101] >> 4)
	*memmap.PtrUint32(0x5D4594, 599528) = uint32(binary.LittleEndian.Uint16(settings[105:]))
	*memmap.PtrUint32(0x5D4594, 599532) = uint32(binary.LittleEndian.Uint16(settings[107:]))
	*memmap.PtrUint8(0x5D4594, 599536) = settings[102]
	*memmap.PtrUint8(0x5D4594, 599537) = settings[100] & 0x30
	*memmap.PtrUint8(0x5D4594, 599501) = byte(RegisteredTeamCount_417DE0())
	destination := memmap.PtrT[[16]byte](0x5D4594, 599828)
	clear(destination[:])
	copy(destination[:15], data[9:9+alloc.StrLenS(data[9:24])])
	copy(memmap.PtrT[[100]byte](0x5D4594, 599540)[:], data[24:])
	*memmap.PtrUint32(0x5D4594, 599564) = binary.LittleEndian.Uint32(data[48:])
	*memmap.PtrUint32(0x5D4594, 599560) = binary.LittleEndian.Uint32(data[44:])
	name := memmap.PtrT[[9]byte](0x5D4594, 599572)
	clear(name[:])
	copy(name[:8], data[:alloc.StrLenS(data[:8])])
	for _, address := range [...]uintptr{600112, 600084, 600088, 600092, 600096} {
		*memmap.PtrUint32(0x5D4594, address) = 0
	}
}

func Sub_4264D0() { finishSessionStats() }

func finishSessionStats() int32 {
	if noxflags.HasGame(noxflags.GameModeQuest) {
		*memmap.PtrUint32(0x5D4594, 739416) = uint32(time.Now().Unix()) - statsStartStamp
		return finishQuestStatsReport()
	}
	if noxflags.HasGame(noxflags.GameOnline) {
		srv := GetServer().S()
		for player := srv.Players.First(); player != nil; player = srv.Players.Next(player) {
			updateStatsPlayerByte(player, 1, statsDisconnectReasonOffset_666DE5)
		}
		*memmap.PtrUint32(0x5D4594, 599504) = uint32(time.Now().Unix()) - statsStartStamp
	}
	return sendSessionStatsReport(2)
}

func setStatsDestination(address *byte, port int32) *byte {
	dst := memmap.PtrT[[16]byte](0x5D4594, 741316)
	src := unsafe.Slice(address, len(dst))
	n := alloc.StrLenS(src)
	copy(dst[:], src[:n])
	clear(dst[n:])
	*memmap.PtrUint32(0x5D4594, 741304) = uint32(port)
	return &dst[0]
}

func sendSessionStatsReport(mode int32) int32 {
	if mode == 0 {
		statsBulkColumns.names, statsBulkColumns.ips, statsBulkColumns.teams = nil, nil, nil
		statsBulkColumns.classes, statsBulkColumns.pairs = nil, nil
	}
	return statsReport(&statsBulkColumns, memmap.Slice(0x5D4594, 599476), int(mode))
}
