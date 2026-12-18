package legacy

import (
	"bytes"
	"encoding/binary"
	"testing"

	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
	"github.com/opennox/opennox/v1/server"
)

func TestGUISettingsDeltaNative4DF020(t *testing.T) {
	world := useServerGUISettingsTestQueue(t)
	for _, index := range []uint8{1, 11, server.HostPlayerIndex} {
		player := world.Players.ByIndRaw(ntype.PlayerInd(index))
		player.Active, player.PlayerInd = 1, index
	}
	setImportantRecipientMaskC(1<<1 | 1<<11 | 1<<server.HostPlayerIndex)
	last := memmap.PtrT[[server.SettingsRecordSizePE32]byte](0x5D4594, lastPublishedServerGUISettingsOffset_751FE2)
	oldSnapshot := *last
	t.Cleanup(func() { *last = oldSnapshot })
	clear(last[:])

	// Give every byte a distinctive value, including the original high bits.
	var wire [server.SettingsRecordSizePE32]byte
	for i := range wire {
		wire[i] = byte(17*i + 5)
	}
	var settings server.GameSettingsRecord
	if n, err := binary.Decode(wire[:], binary.LittleEndian, &settings); err != nil || n != len(wire) {
		t.Fatalf("decoding the settings fixture consumed %d bytes: %v", n, err)
	}
	if got := publishServerGUISettingsDelta_4DF020(&settings, -1); got != 0 {
		t.Fatalf("changed settings returned %d", got)
	}
	want := append([]byte{0xb1, 1}, wire[:]...)
	// The queue inserts at its head. Follow the links from the oldest packet.
	packet := importantQueue.last
	for _, index := range []int8{1, 11} {
		if packet == nil {
			t.Fatalf("missing server settings packet for recipient %d", index)
		}
		if !bytes.Equal(packet.payload[:packet.payloadSize], want) || packet.recipient != index ||
			packet.sequenceMode != server.ImportantPacketSequenced ||
			packet.removeIfDisconnected != 0 || packet.relatedObject != nil {
			t.Fatalf("unexpected destination or payload for recipient %d: %d, %x", index, packet.recipient, packet.payload[:packet.payloadSize])
		}
		packet = packet.prev
	}
	if packet != nil || *last != wire {
		t.Fatal("settings report included the host or failed to update its snapshot")
	}
	head := importantQueue.first
	if got := publishServerGUISettingsDelta_4DF020(&settings, -1); got != -1 {
		t.Fatalf("same settings returned %d", got)
	}
	if importantQueue.first != head {
		t.Fatal("same settings enqueued a second report")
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
	counters := importantSendCounters_7528E8()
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
