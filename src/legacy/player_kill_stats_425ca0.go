package legacy

import (
	"math/bits"
	"net/netip"
	"time"
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

// The kill-pair cursor preserves the relocated scalar that owns the pair index.
func playerKillStatsPairCount425CA0() uint32 {
	return statsKillPairCount
}

func playerKillStatsSetPairCount425CA0(value uint32) {
	statsKillPairCount = value
}

func copyStatsPlayerName(index uint32, player *server.Player) {
	name := &player.WOLLoginNameBuf[0]
	destination := (*byte)(memmap.PtrOff(0x5D4594, uintptr(uint32(600124)+index*32)))
	// Like the original strcpy, copy through the terminator without
	// clearing the remaining record bytes or imposing a new name cap.
	alloc.StrCopyP(unsafe.Slice(destination, alloc.StrLen(name)+1), name)
}

func playerKillStatsRuntime425CA0() server.PlayerKillStatsRuntime425CA0 {
	return server.PlayerKillStatsRuntime425CA0{
		GameFlag: func(flag uint32) bool {
			return noxflags.HasGame(noxflags.GameFlag(flag))
		},
		PlayerCount: Get_dword_5d4594_608316,
		SetCount:    Set_dword_5d4594_608316,
		CopyName:    copyStatsPlayerName,
		ConnectionIP: func(connection int) uint32 {
			return connectionIPWord554200(uint32(connection))
		},
		StoreIP: func(index, value uint32) {
			*memmap.PtrUint32(0x5D4594, uintptr(uint32(600136)+index*32)) = value
		},
		StoreTeam: func(index, value uint32) {
			*memmap.PtrUint32(0x5D4594, uintptr(uint32(600140)+index*32)) = value
		},
		StoreClass: func(index uint32, value byte) {
			*memmap.PtrUint8(0x5D4594, uintptr(uint32(600144)+index*32)) = value
		},
		PairCount: playerKillStatsPairCount425CA0,
		StorePair: func(index uint32, first, second byte) {
			*memmap.PtrUint8(0x5D4594, uintptr(uint32(608320)+index*2)) = first
			*memmap.PtrUint8(0x5D4594, uintptr(uint32(608321)+index*2)) = second
		},
		SetPairCount: playerKillStatsSetPairCount425CA0,
		// This is the original external bulk-report service boundary, not
		// a claim that its remaining ABI32 internals have been ported.
		Flush: Nox_xxx_net_4263C0,
	}
}

func flagPickupObserverUpdate425CA0(first, second *server.Player) {
	server.PlayerKillStats425CA0(first, second, playerKillStatsRuntime425CA0())
}

func ip2int(ip netip.Addr) uint32 {
	if !ip.IsValid() {
		return 0
	}
	b := ip.As4()
	v := *(*uint32)(unsafe.Pointer(&b[0]))
	return v
}

func connectionIPWord554200(index uint32) uint32 {
	// The original uses an unsigned connection-table index, not a player
	// limit. Its extra slot 128 cannot be allocated by native Streams.
	if index >= 128 {
		return 0
	}
	srv := GetServer().S()
	if index == 0 {
		return ip2int(srv.OwnIP)
	}
	// ConnByPlayerInd adds one internally. Connection 1 is player 0.
	conn := srv.NetStr.ConnByPlayerInd(ntype.PlayerInd(index - 1))
	return ip2int(conn.IP())
}

func updateStatsPlayerByte(player *server.Player, value byte, base uintptr) int32 {
	if !noxflags.HasGame(noxflags.GameOnline) {
		return 0
	}
	if noxflags.HasGame(noxflags.GameModeQuest) {
		return 1
	}
	if player == nil {
		return 0
	}
	index := player.StatsRecordIndex
	if index == -1 {
		return -1
	}
	relative := 32 * index
	*memmap.PtrUint8(0x5D4594, base+uintptr(relative)) = value
	return relative
}

func statsTrackPlayer425F10(player *server.Player) {
	if !noxflags.HasGame(noxflags.GameOnline) || noxflags.HasGame(noxflags.GameModeQuest) || player == nil {
		return
	}
	if player.StatsRecordIndex != -1 {
		return
	}
	index := Get_dword_5d4594_608316()
	Set_dword_5d4594_608316(index + 1)
	copyStatsPlayerName(index, player)
	base := 600124 + uintptr(32*index)
	connection := int32(player.PlayerInd) + 1
	if player.PlayerInd == 31 {
		connection = 0
	}
	*memmap.PtrUint32(0x5D4594, base+12) = bits.ReverseBytes32(connectionIPWord554200(uint32(connection)))
	dedicatedHost := player.PlayerInd == 31 && noxflags.HasEngine(noxflags.EngineNoRendering)
	observer := player.StatusFlags&1 != 0 && player.StatusFlags&0x20 == 0
	*memmap.PtrUint8(0x5D4594, base+28) = byte(bool2int(!dedicatedHost && !observer))
	*memmap.PtrUint32(0x5D4594, base+16) = player.PrivateTeamID
	*memmap.PtrUint8(0x5D4594, base+20) = byte(player.Info().PlayerClass())
	*memmap.PtrUint32(0x5D4594, base+24) = uint32(time.Now().Unix())
	*memmap.PtrUint8(0x5D4594, base+21) = 1
	player.StatsRecordIndex = int32(index)
}
