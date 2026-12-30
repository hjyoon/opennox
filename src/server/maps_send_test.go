package server

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/opennox/libs/console"
	netmapsend "github.com/opennox/libs/noxnet/mapsend"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/platform"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy/cnxz"
)

type mapAbortObserver func()

func (observe mapAbortObserver) Print(console.Color, string)          { observe() }
func (observe mapAbortObserver) Printf(console.Color, string, ...any) { observe() }

func TestMapSendAbortDeactivatesBeforeNotification5198B0(t *testing.T) {
	world := New(nil, nil, strman.New())
	t.Cleanup(world.Close)
	sender := &world.MapSend
	sender.compressedMap_81B834 = []byte{1, 2, 3}
	slots := []ntype.PlayerInd{0, 30}
	for _, slot := range slots {
		sender.StartSendShared(slot)
		sender.playerTransfers_81B260[slot].nextBlock = 7
	}
	notified := 0
	world.Printer = mapAbortObserver(func() {
		if notified >= len(slots) {
			t.Fatal("unexpected map abort notification")
		}
		slot := slots[notified]
		transfer := &sender.playerTransfers_81B260[slot]
		notified++
		if transfer.active || transfer.nextBlock != 7 || sender.Active() != len(slots)-notified {
			t.Fatalf("slot %d at notification: active=%t, next block=%d, transfers=%d",
				slot, transfer.active, transfer.nextBlock, sender.Active())
		}
	})
	sender.AbortAll(1)
	if notified != len(slots) {
		t.Fatalf("notified %d slots, want %d", notified, len(slots))
	}
	for _, slot := range slots {
		transfer := &sender.playerTransfers_81B260[slot]
		if transfer.active || transfer.nextBlock != 1 || transfer.compressedMap != nil {
			t.Fatalf("slot %d was not reset: %+v", slot, transfer)
		}
	}
}

func TestMapSendStartFailurePreservesOtherTransferCount519D20(t *testing.T) {
	world := New(nil, mapAbortObserver(func() {}), strman.New())
	t.Cleanup(world.Close)
	world.CurrentMapFilename_409B30 = func() string { return "missing.map" }
	sender := &world.MapSend
	sender.compressedMap_81B834 = []byte{1}
	sender.StartSendShared(0)
	sender.SetMapFile(filepath.Join(t.TempDir(), "missing.map"))
	sender.StartSendShared(30)
	if !sender.playerTransfers_81B260[0].active || sender.playerTransfers_81B260[30].active || sender.Active() != 1 {
		t.Fatalf("failed start changed a live transfer: active count %d", sender.Active())
	}
}

func TestMapSendDataMatchesLoadedMap(t *testing.T) {
	mapData := []byte("the current map")
	matching, err := cnxz.Encode(mapData)
	if err != nil {
		t.Fatal(err)
	}
	stale, err := cnxz.Encode([]byte("an old map file"))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		nxz  []byte
	}{
		{name: "matching archive", nxz: matching},
		{name: "stale archive with the same decoded size", nxz: stale},
		{name: "truncated archive", nxz: matching[:4]},
		{name: "missing archive"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			mapPath := filepath.Join(dir, "arena.map")
			nxzPath := filepath.Join(dir, "arena.nxz")
			if err := os.WriteFile(mapPath, mapData, 0o600); err != nil {
				t.Fatal(err)
			}
			if tc.nxz != nil {
				if err := os.WriteFile(nxzPath, tc.nxz, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			data, err := mapSendData(mapPath)
			if err != nil {
				t.Fatal(err)
			}
			decoded, err := cnxz.Decode(data)
			if err != nil || !bytes.Equal(decoded, mapData) {
				t.Fatalf("served map = %q, want %q, error = %v", decoded, mapData, err)
			}
			if tc.nxz != nil {
				cached, err := os.ReadFile(nxzPath)
				if err != nil || !bytes.Equal(cached, tc.nxz) {
					t.Fatalf("source archive changed, error = %v", err)
				}
			}
		})
	}
}

func TestMapSendKeepsActiveTransferWhenMapChanges(t *testing.T) {
	s := &serverMapSend{currentMapFilename_81B210: "previous.map", compressedMap_81B834: []byte("previous map data")}
	s.StartSendShared(0)
	s.SetMapFile("current.map")
	s.currentMapFilename_81B210, s.compressedMap_81B834 = "current.map", []byte("current map data")
	s.StartSendShared(1)
	first, second := s.playerTransfers_81B260[0], s.playerTransfers_81B260[1]
	if !first.active || first.mapFilename != "previous.map" || string(first.compressedMap) != "previous map data" {
		t.Fatalf("active transfer changed: %+v", first)
	}
	if !second.active || second.mapFilename != "current.map" || string(second.compressedMap) != "current map data" {
		t.Fatalf("new transfer has wrong map: %+v", second)
	}
}

func TestMapSendBlockAdvancesLivePosition519B4C(t *testing.T) {
	archive := make([]byte, 513)
	archive[512] = 0x4e
	transfer := playerMapSend{compressedMap: archive, queuedBytes: 512, nextBlock: 2}
	transfer.queueMapBlock_519AAF(func(message netmsg.Message) (int, error) {
		block, ok := message.(*netmapsend.MsgMapSendPacket)
		if !ok || block.Block != 2 || !bytes.Equal(block.Data, []byte{0x4e}) {
			t.Fatalf("incorrect final block: %+v", message)
		}
		transfer.queuedBytes = 0
		transfer.nextBlock = 8
		return 1, nil
	})
	if transfer.queuedBytes != 1 || transfer.nextBlock != 9 {
		t.Fatalf("after sending, offset = %d and block number = %d, want 1 and 9", transfer.queuedBytes, transfer.nextBlock)
	}
}

type mapSenderTestClock struct {
	platform.Platform
	read func() time.Duration
}

func (c mapSenderTestClock) Ticks() time.Duration { return c.read() }

func TestMapSendRecordsMillisecondsBeforeRefreshingSlot519DC7(t *testing.T) {
	var world Server
	world.MapSend.init(&world)
	world.Players.list = make([]Player, 8)
	const slot = 7
	player := world.Players.ByIndRaw(slot)
	player.Active = 1
	player.PlayerInd = 29
	previous := platform.Get()
	t.Cleanup(func() { platform.Set(previous) })
	platform.Set(mapSenderTestClock{Platform: previous, read: func() time.Duration {
		if player.Index() != 29 {
			t.Fatalf("player slot at clock read = %d, want 29", player.Index())
		}
		return 800*time.Millisecond + 900*time.Microsecond
	}})
	world.MapSend.compressedMap_81B834 = []byte{1, 2, 3}
	world.MapSend.StartSendShared(slot)
	transfer := &world.MapSend.playerTransfers_81B260[slot]
	if transfer.startedAtMillis != 800 || player.Index() != slot {
		t.Fatalf("started at %d ms with roster slot %d, want 800 ms and slot %d", transfer.startedAtMillis, player.Index(), slot)
	}
}

func TestMapSendStatisticsUseWholeMilliseconds519B83(t *testing.T) {
	const size, start = 32079, 800
	for _, test := range []struct {
		now, seconds, rate uint32
	}{
		{now: 1799, seconds: 0, rate: 32079},
		{now: 1800, seconds: 1, rate: 32079},
		{now: 2800, seconds: 2, rate: 16039},
	} {
		seconds, rate := mapSendStatistics_519B83(size, start, uint64(test.now))
		if seconds != test.seconds || rate != test.rate {
			t.Errorf("now = %d ms: got %d seconds and %d bytes/s, want %d and %d", test.now, seconds, rate, test.seconds, test.rate)
		}
	}
}

func TestResetMapTransferTablePreservesArchiveSelection(t *testing.T) {
	sender := serverMapSend{
		currentMapFilename_81B210: "so_lod.map",
		sourceMapPath:             "maps/so_lod/so_lod.map",
		compressedMap_81B834:      []byte{0x01, 0x02},
	}
	for slot := range sender.playerTransfers_81B260 {
		sender.StartSendShared(ntype.PlayerInd(slot))
	}
	sender.ResetMapTransferTable_519870()
	if sender.activeTransfers_81B83C != 0 || sender.compressedMap_81B834 != nil {
		t.Fatal("the transfer table retained an active archive")
	}
	if sender.currentMapFilename_81B210 != "so_lod.map" || sender.sourceMapPath != "maps/so_lod/so_lod.map" {
		t.Fatal("the transfer reset discarded the archive selection")
	}
	for slot, record := range sender.playerTransfers_81B260 {
		want := playerMapSend{playerIndex: ntype.PlayerInd(slot), nextBlock: 1}
		if !reflect.DeepEqual(record, want) {
			t.Fatalf("slot %d: got %+v, want %+v", slot, record, want)
		}
	}
}

func TestMapReceiptRefreshesPlayerSlotBeforeResync(t *testing.T) {
	var world Server
	world.Players.list = make([]Player, 8)
	world.MapSend.init(&world)
	player := world.Players.ByIndRaw(7)
	player.Active = 1
	player.PlayerInd = 11
	world.MapSend.playerTransfers_81B260[7].playerIndex = 3

	recipient := ntype.PlayerInd(-1)
	world.MapSend.OnEndReceive = func(index ntype.PlayerInd) {
		if slot := player.Index(); slot != 7 {
			t.Fatalf("player slot at resync = %d, want 7", slot)
		}
		recipient = index
	}
	world.MapSend.EndReceive(7)
	if recipient != 3 {
		t.Fatalf("resync recipient = %d, want recorded transfer slot 3", recipient)
	}
}
