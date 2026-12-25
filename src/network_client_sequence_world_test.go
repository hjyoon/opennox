package opennox

import (
	"testing"

	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/internal/netstr"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestLocalClientSequenceDispatchOwnsItsPackets(t *testing.T) {
	newClient := func() *Client {
		list := netlist.New()
		list.Init()
		t.Cleanup(list.Free)
		world := &server.Server{NetList: list, NetStr: new(netstr.Streams)}
		return &Client{Client: &client.Client{Server: world}, srv: &Server{Server: world}}
	}
	active, other := newClient(), newClient()
	previousClient, previousServer, previousDecoder := noxClient, noxServer, legacy.ReceiveClientDatagram_48EA70
	previousConnection := legacy.ClientConnectionWord_43C700()
	noxClient, noxServer = active, active.srv
	legacy.ReceiveClientDatagram_48EA70 = active.receiveClientDatagram_48EA70
	legacy.SetClientConnectionWord_43C720(1)
	other.setClientConnected_43C720(true)
	t.Cleanup(func() {
		legacy.SetClientConnectionWord_43C720(previousConnection)
		noxClient, noxServer, legacy.ReceiveClientDatagram_48EA70 = previousClient, previousServer, previousDecoder
	})

	receive := func(c *Client, sequence byte) {
		t.Helper()
		envelope := []byte{byte(netmsg.MSG_SEQ_IMPORTANT), sequence, 0, 1, byte(netmsg.MSG_SERVER_CLOSE_ACK)}
		if got := c.receiveClientDatagram_48EA70(server.HostPlayerIndex, envelope); got != 1 {
			t.Fatalf("sequence %d receipt = %d", sequence, got)
		}
	}
	receive(active, 0)
	receive(other, 1)
	receive(other, 0)

	const batchesPerLocalHostReceive = 2
	receivedBodies := func(c *Client) int {
		t.Helper()
		before := int(c.guiFPS.receivedPacketsSinceDraw_6DE85A)
		if got := c.receiveLocalHostPackets_494E90(); got != 1 {
			t.Fatalf("local host receive = %d, want 1", got)
		}
		return int(c.guiFPS.receivedPacketsSinceDraw_6DE85A) - before - batchesPerLocalHostReceive
	}
	before := active.guiFPS.receivedPacketsSinceDraw_6DE85A
	if got := receivedBodies(other); got != 2 || active.guiFPS.receivedPacketsSinceDraw_6DE85A != before {
		t.Fatalf("other client delivered %d bodies and active client received %d, want 2 and 0", got,
			active.guiFPS.receivedPacketsSinceDraw_6DE85A-before)
	}
	if got := receivedBodies(active); got != 1 {
		t.Fatalf("active client delivered %d bodies, want its own one body", got)
	}

	envelope := []byte{byte(netmsg.MSG_SEQ_IMPORTANT), 1, 0, 1, byte(netmsg.MSG_SERVER_CLOSE_ACK)}
	if used := legacy.QueueClientSequencePacket_48D5A0(envelope, true); used != len(envelope) {
		t.Fatalf("legacy receiver consumed %d bytes, want %d", used, len(envelope))
	}
	receive(other, 2)
	other.receivedSequences.Reset_48D740()
	receive(other, 0)
	if got := receivedBodies(other); got != 1 {
		t.Fatalf("new session delivered %d bodies, want its new sequence zero only", got)
	}
	if got := receivedBodies(active); got != 1 {
		t.Fatalf("active client delivered %d bodies after another client reset, want its pending packet", got)
	}

	active.setClientConnected_43C720(false)
	receive(other, 1)
	if got := receivedBodies(other); got != 1 {
		t.Fatalf("connected client delivered %d bodies after the active client disconnected, want 1", got)
	}
}
