package legacy

import (
	"bytes"
	"testing"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/netstr"
	"github.com/opennox/opennox/v1/server"
)

func TestTrackJoiningPlayerStatsLeavesRoomForKillReports(t *testing.T) {
	oldFlags := noxflags.GetGame()
	oldMode, oldInternet := ConnectionMode_43AF70(), InternetGameFlag_85B7B0()
	oldCount := TrackedStatsPlayerCount_668DD0()
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameOnline | noxflags.GameModeArena)
	SetConnectionMode_43AF50(1)
	t.Cleanup(func() {
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
		SetConnectionMode_43AF50(int(oldMode))
		SetInternetGameFlag_85B7B0(oldInternet)
		SetTrackedStatsPlayerCount_668DD0(oldCount)
	})

	srv := &server.Server{NetStr: netstr.NewStreams(func() uint32 { return 0 })}
	oldGetServer := GetServer
	GetServer = func() Server { return &playerTrackingLegacyServer425F10{srv: srv} }
	t.Cleanup(func() { GetServer = oldGetServer })

	const capacity = statsPlayerRecordsSize / statsPlayerRecordSize
	const lastJoinRecord = capacity - 3
	const tailOffset = statsPlayerRecordsOffset_666DD0 + lastJoinRecord*statsPlayerRecordSize
	tail := memmap.Slice(0x5D4594, tailOffset)[:3*statsPlayerRecordSize]
	oldTail := bytes.Clone(tail)
	t.Cleanup(func() { copy(tail, oldTail) })
	clear(tail)
	SetTrackedStatsPlayerCount_668DD0(lastJoinRecord)

	player := &server.Player{PlayerInd: 3, StatsRecordIndex: -1}
	player.SetWOLLoginName("LateJoin")
	TrackJoiningPlayerStats_4DD84A(player)
	if player.StatsRecordIndex != lastJoinRecord || TrackedStatsPlayerCount_668DD0() != lastJoinRecord+1 {
		t.Fatalf("joining player record = %d, count = %d", player.StatsRecordIndex, TrackedStatsPlayerCount_668DD0())
	}
	if !bytes.Equal(tail[:9], []byte("LateJoin\x00")) || tail[statsPlayerDisconnectReasonFieldOffset] != 1 {
		t.Fatalf("joining player record = %x", tail[:statsPlayerRecordSize])
	}

	next := &server.Player{PlayerInd: 5, StatsRecordIndex: -1}
	next.SetWOLLoginName("Next")
	TrackJoiningPlayerStats_4DD84A(next)
	if next.StatsRecordIndex != -1 || TrackedStatsPlayerCount_668DD0() != lastJoinRecord+1 {
		t.Fatalf("reserved records consumed by another join: index = %d, count = %d", next.StatsRecordIndex, TrackedStatsPlayerCount_668DD0())
	}
	if reserved := tail[statsPlayerRecordSize:]; !bytes.Equal(reserved, make([]byte, len(reserved))) {
		t.Fatalf("records reserved for a kill report were modified: %x", reserved)
	}
}
