package legacy

import (
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"github.com/opennox/libs/strman"

	noxflags "github.com/opennox/opennox/v1/common/flags"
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
	oldDirty := ServerOptionsDirty_459D60()
	t.Cleanup(func() { SetServerOptionsDirty_459D50(oldDirty) })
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
			copy(world.OptionsPublication.Previous_751FE2[:], before)
			wire, err := hex.DecodeString(tc.Settings)
			if err != nil || len(wire) != server.SettingsRecordSizePE32 {
				t.Fatalf("invalid original settings: %s (%v)", tc.Settings, err)
			}
			var settings server.GameSettingsRecord
			if n, err := binary.Decode(wire, binary.LittleEndian, &settings); err != nil || n != len(wire) {
				t.Fatalf("settings decoder consumed %d bytes: %v", n, err)
			}
			if got := importantQueue.publishServerGUISettingsDelta_4DF020(world, &settings, tc.LoadedStatus); got != tc.Returned {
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
			if got := hex.EncodeToString(world.OptionsPublication.Previous_751FE2[:]); packet != nil || got != tc.After {
				t.Fatalf("unexpected extra packet or snapshot %s, original snapshot %s", got, tc.After)
			}
			head := importantQueue.first
			if got := importantQueue.publishServerGUISettingsDelta_4DF020(world, &settings, tc.LoadedStatus); got != tc.LoadedStatus || importantQueue.first != head {
				t.Fatalf("unchanged repeat returned %d (want %d) or queued another packet", got, tc.LoadedStatus)
			}
		})
	}
}

func TestServerGUIOptionsPublicationRetainsItsWorld(t *testing.T) {
	first := useServerGUISettingsTestQueue(t)
	second := server.New(nil, nil, nil)
	t.Cleanup(second.Close)
	active := first
	GetServer = func() Server { return &netClientSendTestServer{srv: active} }
	other := &ImportantPacketQueue{world: second}
	t.Cleanup(other.ReleaseOwned)

	firstPlayer := first.Players.ResetInd(1)
	secondPlayer := second.Players.ResetInd(2)
	firstPlayer.Active, secondPlayer.Active = 1, 1
	importantQueue.SetRecipientMask_85B404(1 << 1)
	other.SetRecipientMask_85B404(1 << 2)
	rules := &server.GameSettingsRecord{ScoreLimit: 27}

	SetServerOptionsDirty_459D50(-1)
	if got := importantQueue.publishServerGUISettingsDelta_4DF020(first, rules, -1); got != 0 {
		t.Fatalf("first world's initial settings result = %d, want 0", got)
	}
	active = second
	if got := ServerOptionsDirty_459D60(); got != 0 {
		t.Errorf("second world's initial pending word = %d, want 0", got)
	}
	SetServerOptionsDirty_459D50(1)
	active = first
	// Processing a different world must leave the pending screen edits alone.
	oldFlags := noxflags.GetGame()
	noxflags.SetGame(noxflags.GameOnline)
	t.Cleanup(func() {
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
	})
	PublishPendingServerSettings_43E3B5(second, false)
	if ServerOptionsDirty_459D60() != -1 || second.OptionsPublication.Pending_6D3DA4 != 1 {
		t.Errorf("first and second pending words = %d and %d, want -1 and 1", ServerOptionsDirty_459D60(), second.OptionsPublication.Pending_6D3DA4)
	}
	if got := other.publishServerGUISettingsDelta_4DF020(second, rules, -1); got != 0 {
		t.Errorf("second world's initial settings result = %d, want 0", got)
	}
	if got := importantQueue.publishServerGUISettingsDelta_4DF020(first, rules, -1); got != -1 {
		t.Errorf("unchanged first-world settings result = %d, want -1", got)
	}
	checkPacket := func(packet *importantPacket, recipient int, score uint16) {
		t.Helper()
		if packet == nil {
			t.Fatal("missing GUI settings packet")
		}
		if got := int(packet.recipient); got != recipient {
			t.Errorf("GUI settings went to player %d, want %d", got, recipient)
		}
		offset := server.ServerGUISettingsRecordOffset + server.SettingsScoreLimitOffset
		if got := binary.LittleEndian.Uint16(packet.payload[offset:]); got != score {
			t.Errorf("published score limit = %d, want %d", got, score)
		}
	}
	checkPacket(importantQueue.first, firstPlayer.Index(), 27)
	checkPacket(other.first, secondPlayer.Index(), 27)
	GameSettingsRecordInWorld_416590(first, server.GameSettingsOptionsRecordIndex).ScoreLimit = 55
	GameSettingsRecordInWorld_416590(second, server.GameSettingsOptionsRecordIndex).ScoreLimit = 99
	firstPacket := importantQueue.first
	other.SendJoiningPlayerGUISettings_4DD8D2(second, secondPlayer)
	checkPacket(other.first, secondPlayer.Index(), 99)
	if importantQueue.first != firstPacket || second.OptionsPublication.Previous_751FE2 != rules.PE32Bytes() {
		t.Error("sending a new player's options changed the active queue or the last published record")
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
