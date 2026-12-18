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

const (
	statsPlayerRecordsOffset_666DD0   = 0x666DD0 - 0x5D4594
	statsPlayerRecordsSize            = 0x668DD0 - 0x666DD0
	statsKillPairRecordsOffset_668DD4 = 0x668DD4 - 0x5D4594

	statsPlayerRecordSize                  = 0x20 // PE32 stride at 00425F05.
	statsPlayerIPFieldOffset               = 0x0C // Stored at 00425E2F.
	statsPlayerTeamFieldOffset             = 0x10 // Stored at 00425E40.
	statsPlayerClassFieldOffset            = 0x14 // Stored at 00425E4C.
	statsPlayerDisconnectReasonFieldOffset = 0x15 // Stored at 00425EC8.
	statsPlayerTimeFieldOffset             = 0x18 // The join timestamp is replaced with elapsed time during reporting.
	statsPlayerParticipationFieldOffset    = 0x1C // Stored at 00425F08.
	statsDisconnectReasonOffset_666DE5     = statsPlayerRecordsOffset_666DD0 + statsPlayerDisconnectReasonFieldOffset
	statsParticipationOffset_666DEC        = statsPlayerRecordsOffset_666DD0 + statsPlayerParticipationFieldOffset
)

func RecordPlayerStatsParticipation_425ED0(player *server.Player, participation int8) {
	updateStatsPlayerByte(player, byte(participation), statsParticipationOffset_666DEC)
}

// The kill-pair cursor preserves the relocated scalar that owns the pair index.
func playerKillStatsPairCount425CA0() uint32 {
	return statsKillPairCount_688DD4
}

func playerKillStatsSetPairCount425CA0(value uint32) {
	statsKillPairCount_688DD4 = value
}

func copyStatsPlayerName(index uint32, player *server.Player) {
	name := &player.WOLLoginNameBuf[0]
	destination := (*byte)(memmap.PtrOff(0x5D4594, uintptr(uint32(statsPlayerRecordsOffset_666DD0)+index*statsPlayerRecordSize)))
	// Like the original strcpy, copy through the terminator without
	// clearing the remaining record bytes or imposing a new name cap.
	alloc.StrCopyP(unsafe.Slice(destination, alloc.StrLen(name)+1), name)
}

func playerKillStatsRuntime425CA0() server.PlayerKillStatsRuntime425CA0 {
	return server.PlayerKillStatsRuntime425CA0{
		GameFlag: func(flag uint32) bool {
			return noxflags.HasGame(noxflags.GameFlag(flag))
		},
		PlayerCount: TrackedStatsPlayerCount_668DD0,
		SetCount:    SetTrackedStatsPlayerCount_668DD0,
		CopyName:    copyStatsPlayerName,
		ConnectionIP: func(connection int) uint32 {
			return connectionIPWord554200(uint32(connection))
		},
		StoreIP: func(index, value uint32) {
			*memmap.PtrUint32(0x5D4594, uintptr(statsPlayerRecordsOffset_666DD0+statsPlayerIPFieldOffset+index*statsPlayerRecordSize)) = value
		},
		StoreTeam: func(index, value uint32) {
			*memmap.PtrUint32(0x5D4594, uintptr(statsPlayerRecordsOffset_666DD0+statsPlayerTeamFieldOffset+index*statsPlayerRecordSize)) = value
		},
		StoreClass: func(index uint32, value byte) {
			*memmap.PtrUint8(0x5D4594, uintptr(statsPlayerRecordsOffset_666DD0+statsPlayerClassFieldOffset+index*statsPlayerRecordSize)) = value
		},
		PairCount: playerKillStatsPairCount425CA0,
		StorePair: func(index uint32, first, second byte) {
			*memmap.PtrUint8(0x5D4594, uintptr(statsKillPairRecordsOffset_668DD4+index*2)) = first
			*memmap.PtrUint8(0x5D4594, uintptr(statsKillPairRecordsOffset_668DD4+index*2+1)) = second
		},
		SetPairCount: playerKillStatsSetPairCount425CA0,
		Flush:        FlushGameStatsReport_4263C0,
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
	relative := statsPlayerRecordSize * index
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
	index := TrackedStatsPlayerCount_668DD0()
	SetTrackedStatsPlayerCount_668DD0(index + 1)
	copyStatsPlayerName(index, player)
	base := statsPlayerRecordsOffset_666DD0 + uintptr(statsPlayerRecordSize*index)
	connection := int32(player.PlayerInd) + 1
	if player.PlayerInd == 31 {
		connection = 0
	}
	*memmap.PtrUint32(0x5D4594, base+statsPlayerIPFieldOffset) = bits.ReverseBytes32(connectionIPWord554200(uint32(connection)))
	dedicatedHost := player.PlayerInd == 31 && noxflags.HasEngine(noxflags.EngineNoRendering)
	observer := player.StatusFlags&1 != 0 && player.StatusFlags&0x20 == 0
	*memmap.PtrUint8(0x5D4594, base+statsPlayerParticipationFieldOffset) = byte(bool2int(!dedicatedHost && !observer))
	*memmap.PtrUint32(0x5D4594, base+statsPlayerTeamFieldOffset) = player.PrivateTeamID
	*memmap.PtrUint8(0x5D4594, base+statsPlayerClassFieldOffset) = byte(player.Info().PlayerClass())
	*memmap.PtrUint32(0x5D4594, base+statsPlayerTimeFieldOffset) = uint32(time.Now().Unix())
	*memmap.PtrUint8(0x5D4594, base+statsPlayerDisconnectReasonFieldOffset) = 1
	player.StatsRecordIndex = int32(index)
}

// TrackJoiningPlayerStats_4DD84A applies the Westwood game and chat checks
// made after the player announcement at GAME.EXE 004DD84A.
func TrackJoiningPlayerStats_4DD84A(player *server.Player) {
	if ConnectionMode_43AF70() != 1 || noxflags.HasGame(noxflags.GameModeChat) {
		return
	}
	// A kill report can still register both players before flushing the table.
	const lateJoinRecordLimit = statsPlayerRecordsSize/statsPlayerRecordSize - 2
	if TrackedStatsPlayerCount_668DD0() >= lateJoinRecordLimit {
		return
	}
	statsTrackPlayer425F10(player)
}
