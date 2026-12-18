package netstr

import (
	"bytes"
	"net"
	"testing"
	"time"

	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/server/netlib"
)

func TestWaitServerResponse_5525B0(t *testing.T) {
	for _, tc := range []struct {
		name       string
		last       int8
		sequence   int
		tries      int
		ackAt      int
		wantCode   int
		wantSleeps int
	}{
		{name: "already acknowledged", last: 19, sequence: 19, tries: 1},
		{name: "second poll", last: 18, sequence: 19, tries: 1, ackAt: 2, wantSleeps: 2},
		{name: "last poll", last: 18, sequence: 19, tries: 1, ackAt: 20, wantSleeps: 20},
		{name: "expired", last: 18, sequence: 19, tries: 1, wantCode: -23, wantSleeps: 21},
		{name: "connection timeout", last: -1, sequence: 0, tries: 60, wantCode: -23, wantSleeps: 1201},
		{name: "zero tries", last: 18, sequence: 19, wantCode: -23, wantSleeps: 1},
		{name: "signed low byte", last: -127, sequence: 0x180, tries: 1},
		{name: "next signed acknowledgment", last: -128, sequence: 129, tries: 1, ackAt: 1, wantSleeps: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := NewStreams(nil)
			client, err := g.NewClient(&Options{})
			if err != nil {
				t.Fatal(err)
			}
			client.seqRecv = tc.last
			var now time.Duration
			g.Now = func() time.Duration { return now }
			sleeps := 0
			g.Sleep = func(dt time.Duration) {
				if dt != 50*time.Millisecond {
					t.Fatalf("poll sleep = %v, want 50ms", dt)
				}
				now += dt
				sleeps++
				if sleeps == tc.ackAt {
					client.seqRecv = int8(tc.sequence)
				}
			}
			code := client.WaitServerResponse(tc.sequence, tc.tries, RecvNoHooks|RecvJustOne)
			if code != tc.wantCode || sleeps != tc.wantSleeps {
				t.Fatalf("response = %d after %d sleeps, want %d after %d", code, sleeps, tc.wantCode, tc.wantSleeps)
			}
		})
	}
}

func TestWaitServerResponseReceivesMapCancelAcknowledgment(t *testing.T) {
	local, remote := connectedPingSocket(t), connectedPingSocket(t)
	client := &Client{connectedPingClient(local, remote, new([]uint32))}
	t.Cleanup(func() { _ = client.Close() })
	client.onReceive = func(_ netlib.StreamID, data []byte) int {
		if !bytes.Equal(data, []byte{byte(code38), 20}) {
			t.Errorf("unexpected application packet dispatched during the wait: %x", data)
		}
		return len(data)
	}
	client.reliable.seq = 19
	sequence, err := client.SendReliable([]byte{byte(netmsg.MSG_CANCEL_MAP)})
	if err != nil {
		t.Fatal(err)
	}

	var request [16]byte
	n, from, err := remote.ReadFromUDPAddrPort(request[:])
	want := []byte{reliableFlag | 1, 19, byte(netmsg.MSG_CANCEL_MAP)}
	if err != nil || !bytes.Equal(request[:n], want) || from != local.LocalAddr().(*net.UDPAddr).AddrPort() {
		t.Fatalf("map cancel request = %x from %v (%v), want %x", request[:n], from, err, want)
	}

	var now time.Duration
	client.g.Now = func() time.Duration { return now }
	client.g.Sleep = func(dt time.Duration) {
		now += dt
		if now == 100*time.Millisecond {
			ack := []byte{0, 20, byte(netmsg.MSG_KEEP_ALIVE)}
			if _, err := remote.WriteToUDPAddrPort(ack, from); err != nil {
				t.Fatal(err)
			}
			client.DeferDatagram(receiveDuringFrameWait(t, client.Conn), true)
		}
	}

	if code := client.WaitServerResponse(sequence, 1, RecvNoHooks|RecvJustOne); code != 0 || now != 100*time.Millisecond || client.seqRecv != 20 {
		t.Fatalf("map cancel response = %d with ack %d after %v, want 0 with ack 20 after 100ms", code, client.seqRecv, now)
	}
	if pending := client.ReliableInQueue(netmsg.MSG_CANCEL_MAP); pending != 0 {
		t.Fatalf("map cancel still in reliable queue after acknowledgment: %d", pending)
	}
}

func TestWaitServerResponseRejectsUnregisteredStream(t *testing.T) {
	g := NewStreams(nil)
	client, err := g.NewClient(&Options{})
	if err != nil {
		t.Fatal(err)
	}
	if err := client.Close(); err != nil {
		t.Fatal(err)
	}
	for _, stream := range []*Client{nil, {}, client} {
		if code := stream.WaitServerResponse(0, 1, 0); code != -3 {
			t.Fatalf("unregistered stream response = %d, want -3", code)
		}
	}
}
