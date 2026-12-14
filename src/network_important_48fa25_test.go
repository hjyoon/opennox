package opennox

import (
	"bytes"
	"testing"

	"github.com/opennox/libs/noxnet/netmsg"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
	"github.com/opennox/opennox/v1/server"
)

func TestServerImportantAcknowledgment_48FA25(t *testing.T) {
	consoleCommandTestFlags(t)
	connected := memmap.PtrUint32(0x5D4594, clientConnectedFlagOffset_69B828)
	previousConnected := *connected
	t.Cleanup(func() { *connected = previousConnected })

	queue := netlist.New()
	queue.Init()
	t.Cleanup(queue.Free)
	c := &Client{srv: &Server{Server: &server.Server{NetList: queue}}}
	packet := []byte{byte(netmsg.MSG_IMPORTANT), 0x78, 0x56, 0x34, 0x12}
	for _, tc := range []struct {
		name, role string
		packet     []byte
		connected  uint32
		wantSize   int
		want       []byte
	}{
		{"remote datagram timestamp", "remote", packet, 1, 1, []byte{0xAB, 0x04, 0x03, 0x02, 0x01}},
		{"host inline timestamp", "host", packet, 1, 5, []byte{0xAB, 0x78, 0x56, 0x34, 0x12}},
		{"short host packet", "host", packet[:1], 1, -1, nil},
		{"disconnected host", "host", packet, 0, 5, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			noxflags.UnsetGame(noxflags.GameHost)
			if tc.role == "host" {
				noxflags.SetGame(noxflags.GameHost)
			}
			*connected = tc.connected
			queue.ResetByInd(server.HostPlayerIndex, netlist.Kind0)
			timestamps := clientDatagramTimestamps48EA70{reconstructedFrame: 0x01020304}
			if size := c.decodeClientPacket_48EA70(server.HostPlayerIndex, netmsg.MSG_IMPORTANT, tc.packet, &timestamps); size != tc.wantSize {
				t.Fatalf("consumed %d bytes, want %d", size, tc.wantSize)
			}
			if got := queue.ByInd(server.HostPlayerIndex, netlist.Kind0).Get(); !bytes.Equal(got, tc.want) {
				t.Errorf("acknowledgment = % x, want % x", got, tc.want)
			}
		})
	}
}

func TestClientImportantAcknowledgmentReloadsPlayer_51BC7C(t *testing.T) {
	consoleCommandTestFlags(t)
	handles.Init()
	t.Cleanup(handles.Release)
	noxflags.SetGame(noxflags.GameHost)
	previousServer := noxServer
	noxServer = &Server{Server: new(server.Server)}
	t.Cleanup(func() { noxServer = previousServer })
	legacy.ResetImportantPacketQueue_4E4DE0()
	t.Cleanup(func() { legacy.ResetImportantPacketQueue_4E4DE0() })

	const oldSlot, newSlot = 1, 2
	datagramPlayer := &server.Player{PlayerInd: oldSlot}
	update := &server.PlayerUpdateData{Player: &server.Player{PlayerInd: newSlot}}
	related := &server.Object{KnownPlayerMask: 1<<oldSlot | 1<<newSlot}
	if legacy.QueueImportantPacket_4E5030(newSlot, []byte{byte(netmsg.MSG_DESTROY_OBJECT)}, related, 0, server.ImportantPacketUnsequenced) != 1 {
		t.Fatal("could not queue important packet")
	}
	packet := []byte{byte(netmsg.MSG_IMPORTANT_ACK), 0, 0, 0, 0}
	if size, ok := acknowledgeClientImportantFrame_51BC7C(packet[:4], datagramPlayer, update); size != 0 || ok {
		t.Fatalf("short packet consumed %d bytes, accepted = %t", size, ok)
	}
	if got := related.KnownPlayerMask; got != 1<<oldSlot|1<<newSlot {
		t.Fatalf("short packet cleared recipient mask bits: %x", got)
	}
	if size, ok := acknowledgeClientImportantFrame_51BC7C(packet, datagramPlayer, update); size != 5 || !ok {
		t.Fatalf("acknowledgment consumed %d bytes, accepted = %t", size, ok)
	}
	if got := related.KnownPlayerMask; got != 1<<oldSlot {
		t.Fatalf("recipient mask = %x, want only the admitted datagram slot", got)
	}
}
