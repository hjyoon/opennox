package opennox

import (
	"testing"

	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/server"
)

func TestServerUpdateIntervalFollowsTheReceivingClient(t *testing.T) {
	newReceiver := func() *Client {
		world := &Server{Server: new(server.Server)}
		world.SetFrame(100)
		return &Client{
			Client: &client.Client{}, srv: world, lastAppliedServerTimestamp_6F9834: 100,
			connectionWord_69B828: 1, serverUpdateInterval_59D6E4: defaultReceivedServerFrameInterval_59D6E4,
		}
	}
	first, second := newReceiver(), newReceiver()
	var timestamps clientDatagramTimestamps48EA70
	for i, c := range []*Client{first, second} {
		data := []byte{byte(netmsg.MSG_RATE_CHANGE), uint8(2 + 2*i)}
		if got := c.decodeClientPacket_48EA70(0, netmsg.MSG_RATE_CHANGE, data, &timestamps); got != len(data) {
			t.Fatalf("consumed %d rate bytes, want %d", got, len(data))
		}
	}

	simulated := []byte{byte(netmsg.MSG_SIMULATED_TIMESTAMP), 0, 0, 0, 0}
	timestamps = clientDatagramTimestamps48EA70{lastShortFrame: 102, hasShortFrame: true}
	for _, c := range []*Client{first, second} {
		if got := c.decodeClientPacket_48EA70(0, netmsg.MSG_SIMULATED_TIMESTAMP, simulated, &timestamps); got != len(simulated) {
			t.Fatalf("consumed %d simulated timestamp bytes, want %d", got, len(simulated))
		}
	}
	if first.srv.Frame() != 100 || second.srv.Frame() != 102 {
		t.Fatalf("two clients applied frames %d and %d, want 100 and 102 with intervals 2 and 4",
			first.srv.Frame(), second.srv.Frame())
	}

	zero := []byte{byte(netmsg.MSG_RATE_CHANGE), 0}
	if got := second.decodeClientPacket_48EA70(0, netmsg.MSG_RATE_CHANGE, zero, &timestamps); got != len(zero) {
		t.Fatalf("zero interval consumed %d bytes, want %d", got, len(zero))
	}
	if first.receivedServerUpdateInterval_43C790() != 2 || second.receivedServerUpdateInterval_43C790() != 0 {
		t.Fatal("a connected client's zero interval changed another client's interval")
	}
	second.setClientConnected_43C720(false)
	if got := second.decodeClientPacket_48EA70(0, netmsg.MSG_RATE_CHANGE, []byte{byte(netmsg.MSG_RATE_CHANGE), 3}, &timestamps); got != len(zero) {
		t.Fatalf("disconnected client consumed %d bytes, want %d", got, len(zero))
	}
	if second.receivedServerUpdateInterval_43C790() != 0 {
		t.Fatal("a disconnected client applied a new interval")
	}
}
