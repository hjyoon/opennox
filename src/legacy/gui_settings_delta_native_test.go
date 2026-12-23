package legacy

import (
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
	"github.com/opennox/opennox/v1/server"
)

func TestGUISettingsDeltaNative4DF020(t *testing.T) {
	var fixture struct {
		Executable string `json:"game_exe_sha256"`
		Words      []struct{ Before, Written, Returned, After uint32 }
		Reports    []struct {
			Name                    string
			LoadedStatus            int32 `json:"loaded_status"`
			Slots                   []uint8
			QueueFull               bool `json:"queue_full"`
			Before, Settings, After string
			Returned                int32
			Packets                 []struct {
				Slot, Mode int
				Bytes      string
				Accepted   bool
			}
		}
	}
	data, err := os.ReadFile("testdata/server_gui_publication_original.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.Executable != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" ||
		len(fixture.Words) != 6 || len(fixture.Reports) != 11 {
		t.Fatal("unexpected GAME.EXE server options publication reference")
	}
	oldDirty, oldSnapshot := ServerOptionsDirty_459D60(), lastPublishedServerGUISettings_751FE2
	t.Cleanup(func() {
		SetServerOptionsDirty_459D50(oldDirty)
		lastPublishedServerGUISettings_751FE2 = oldSnapshot
	})
	for _, tc := range fixture.Words {
		t.Run(fmt.Sprintf("dirty word/%#x", tc.Written), func(t *testing.T) {
			SetServerOptionsDirty_459D50(int(int32(tc.Before)))
			if got := ServerOptionsDirty_459D60(); got != int(int32(tc.Before)) {
				t.Fatalf("initial dirty word %#x, original %#x", uint32(got), tc.Before)
			}
			SetServerOptionsDirty_459D50(int(int32(tc.Written)))
			if got := ServerOptionsDirty_459D60(); uint32(got) != tc.After || got != int(int32(tc.Returned)) {
				t.Fatalf("dirty word %d (%#x), original %d (%#x)", got, uint32(got), int32(tc.Returned), tc.After)
			}
		})
	}
	for _, tc := range fixture.Reports {
		t.Run(tc.Name, func(t *testing.T) {
			world := useServerGUISettingsTestQueue(t)
			var mask uint32
			for _, index := range tc.Slots {
				player := world.Players.ByIndRaw(ntype.PlayerInd(index))
				player.Active, player.PlayerInd = 1, index
				mask |= 1 << index
			}
			setImportantRecipientMaskC(mask)
			if tc.QueueFull {
				pool := alloc.AsClassT[importantPacket](importantAllocClassC())
				for range importantCapacityC() {
					if pool.NewObject() == nil {
						t.Fatal("failed to fill the packet pool")
					}
				}
			}
			before, err := hex.DecodeString(tc.Before)
			if err != nil || len(before) != server.SettingsRecordSizePE32 {
				t.Fatalf("invalid original snapshot: %s (%v)", tc.Before, err)
			}
			copy(lastPublishedServerGUISettings_751FE2[:], before)
			wire, err := hex.DecodeString(tc.Settings)
			if err != nil || len(wire) != server.SettingsRecordSizePE32 {
				t.Fatalf("invalid original settings: %s (%v)", tc.Settings, err)
			}
			var settings server.GameSettingsRecord
			if n, err := binary.Decode(wire, binary.LittleEndian, &settings); err != nil || n != len(wire) {
				t.Fatalf("settings decoder consumed %d bytes: %v", n, err)
			}
			if got := publishServerGUISettingsDelta_4DF020(&settings, tc.LoadedStatus); got != tc.Returned {
				t.Fatalf("publish result %d, original %d", got, tc.Returned)
			}
			// The queue inserts at its head, so read the oldest packet first.
			packet := importantQueue.last
			for _, want := range tc.Packets {
				if !want.Accepted {
					continue
				}
				if packet == nil {
					t.Fatalf("no settings packet for original recipient %d", want.Slot)
				}
				if payload := hex.EncodeToString(packet.payload[:packet.payloadSize]); payload != want.Bytes ||
					int(packet.recipient) != want.Slot || int(packet.sequenceMode) != want.Mode ||
					packet.removeIfDisconnected != 0 || packet.relatedObject != nil {
					t.Fatalf("recipient %d sent %s in mode %d, original %d sent %s in mode %d",
						packet.recipient, payload, packet.sequenceMode, want.Slot, want.Bytes, want.Mode)
				}
				packet = packet.prev
			}
			if got := hex.EncodeToString(lastPublishedServerGUISettings_751FE2[:]); packet != nil || got != tc.After {
				t.Fatalf("unexpected extra packet or snapshot %s, original snapshot %s", got, tc.After)
			}
			head := importantQueue.first
			if got := publishServerGUISettingsDelta_4DF020(&settings, tc.LoadedStatus); got != tc.LoadedStatus || importantQueue.first != head {
				t.Fatalf("unchanged repeat returned %d (want %d) or queued another packet", got, tc.LoadedStatus)
			}
		})
	}
}

func useServerGUISettingsTestQueue(t *testing.T) *server.Server {
	t.Helper()
	handles.InitHigh()
	t.Cleanup(handles.Release)
	world := server.NewHigh(nil, nil, strman.New())
	t.Cleanup(world.Close)
	pool := alloc.NewClassT("gui-settings-test", importantPacket{}, 32)
	t.Cleanup(pool.Free)

	oldQueue, oldMask, oldFrameHook := importantQueue, importantRecipientMaskC(), gameFrameHook
	counters := &importantQueue.sendCounters
	oldCounters := *counters
	oldServer := GetServer
	t.Cleanup(func() {
		setImportantAllocClassC(oldQueue.pool)
		setImportantFirst(oldQueue.first)
		setImportantLast(oldQueue.last)
		setImportantCapacityC(oldQueue.capacity)
		setImportantRecipientMaskC(oldMask)
		*counters, gameFrameHook, GetServer = oldCounters, oldFrameHook, oldServer
	})
	setImportantAllocClassC(pool.UPtr())
	setImportantFirst(nil)
	setImportantLast(nil)
	setImportantCapacityC(32)
	clear(counters[:])
	setImportantRecipientMaskC(0)
	gameFrameHook = func() uint32 { return 19 }
	GetServer = func() Server { return &netClientSendTestServer{srv: world} }
	return world
}
