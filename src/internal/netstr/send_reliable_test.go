package netstr

import (
	"errors"
	"testing"
	"time"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/stretchr/testify/require"
)

func TestEmptyBatchPreservesMapAnnouncementSequence555130(t *testing.T) {
	// GAME.EXE 00552B67 drops a header-only datagram without advancing
	// the expected sequence. Leave that number for the next MSG_USE_MAP.
	f := newProcessStatsFixtureR294(t)
	f.listener.addr = f.peerAddr
	f.listener.reliable.seq = 0xff
	for i, empty := range [][]byte{nil, {}} {
		want := byte(0xff + i)
		seq, err := f.listener.SendReliable(empty)
		require.Error(t, err)
		require.Equal(t, -2, seq)
		require.Len(t, f.pc.writes, i)
		require.Equal(t, i, f.listener.ReliableInQueue())
		require.Equal(t, want, f.listener.reliable.seq)

		var announcement [41]byte
		announcement[0] = byte(netmsg.MSG_USE_MAP)
		copy(announcement[1:], "War01A.map")
		seq, err = f.listener.SendReliable(announcement[:])
		require.NoError(t, err)
		require.Equal(t, int(want), seq)
		require.Equal(t, i+1, f.listener.ReliableInQueue(netmsg.MSG_USE_MAP))
		f.checkDatagram(t, i, f.peerAddr, append([]byte{0x80, want}, announcement[:]...))
	}
}

func TestReliableSweepUsesWholeMilliseconds(t *testing.T) {
	t.Run("sweep starts after the 1000 millisecond tick", func(t *testing.T) {
		f := newProcessStatsFixtureR294(t)
		f.listener.addr = f.peerAddr
		_, err := f.listener.SendReliable([]byte{byte(netmsg.MSG_KEEP_ALIVE)})
		require.NoError(t, err)
		f.checkDatagram(t, 0, f.peerAddr, []byte{0x80, 0, byte(netmsg.MSG_KEEP_ALIVE)})

		f.now = 1001*time.Millisecond + 100*time.Microsecond
		f.g.MaybeSendReliable()
		f.now = 2001*time.Millisecond + 900*time.Microsecond
		f.g.MaybeSendReliable()
		require.Len(t, f.pc.writes, 1)

		f.now = 2002 * time.Millisecond
		f.g.MaybeSendReliable()
		require.Len(t, f.pc.writes, 2)
		f.checkDatagram(t, 1, f.peerAddr, []byte{0x80, 0, byte(netmsg.MSG_KEEP_ALIVE)})
	})
	t.Run("a queued packet is due at the deadline millisecond", func(t *testing.T) {
		f := newProcessStatsFixtureR294(t)
		f.listener.addr = f.peerAddr
		f.now = 1999*time.Millisecond + 900*time.Microsecond
		f.g.MaybeSendReliable()
		_, err := f.listener.SendReliable([]byte{byte(netmsg.MSG_KEEP_ALIVE)})
		require.NoError(t, err)
		f.checkDatagram(t, 0, f.peerAddr, []byte{0x80, 0, byte(netmsg.MSG_KEEP_ALIVE)})

		f.now = 3999 * time.Millisecond
		f.g.MaybeSendReliable()
		require.Len(t, f.pc.writes, 2)
		f.checkDatagram(t, 1, f.peerAddr, []byte{0x80, 0, byte(netmsg.MSG_KEEP_ALIVE)})
	})
}

func TestReliableSendFailureKeepsRemainingPacketsReady(t *testing.T) {
	var sent []byte
	sender := reliableSender{write: func(packet []byte) (int, error) {
		seq := packet[1]
		sent = append(sent, seq)
		if seq == 1 {
			return 0, errors.New("temporary write failure")
		}
		return len(packet), nil
	}}
	for range 3 {
		sender.add(1, []byte{byte(netmsg.MSG_KEEP_ALIVE)})
	}
	now := 2 * time.Second
	sender.scheduleAndResend(now)
	require.Equal(t, []byte{2, 1}, sent)

	sender.sendPackets_5552D0(now, nil)
	require.Equal(t, []byte{2, 1, 0}, sent)
	sender.scheduleAndResend(now + reliableRetry - time.Millisecond)
	require.Equal(t, []byte{2, 1, 0}, sent)
}

func TestReliableCumulativeAckAtSequenceWrap(t *testing.T) {
	for _, tc := range []struct {
		name string
		ack  byte
		want []byte
	}{
		{"before wrap", 0xfe, []byte{3, 2, 1, 0, 0xff, 0xfe}},
		{"after wrap", 2, []byte{3, 2}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var (
				now  time.Duration
				sent []byte
			)
			sender := reliableSender{write: func(packet []byte) (int, error) {
				sent = append(sent, packet[1])
				return len(packet), nil
			}}
			sender.seq = 0xfc
			for i := 0; i < 8; i++ {
				sequence := sender.add(1, []byte{0})
				sender.sendPackets_5552D0(now, &sequence)
			}
			sent = nil
			sender.SetCurrent(tc.ack)
			require.Equal(t, len(tc.want), sender.InQueue())
			sender.sendPackets_5552D0(now, nil)
			require.Equal(t, []byte{tc.ack}, sent)

			sent = nil
			now += reliableRetry
			sender.scheduleAndResend(now)
			require.Equal(t, tc.want, sent)
		})
	}
}

func TestReliableCumulativeAckComparisonBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name string
		ack  byte
		want []byte
	}{
		{"0x1f uses signed order", 0x1f, []byte{0x21, 0x20, 0x1f}},
		{"0x20 uses unsigned order", 0x20, []byte{0xff, 0xe1, 0xe0, 0xdf, 0x80, 0x21, 0x20}},
		{"0xe0 uses unsigned order", 0xe0, []byte{0xff, 0xe1, 0xe0}},
		{"0xe1 uses signed order", 0xe1, []byte{0xff, 0xe1, 0x21, 0x20, 0x1f, 0x1e, 0}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var sender reliableSender
			for _, seq := range []byte{0, 0x1e, 0x1f, 0x20, 0x21, 0x80, 0xdf, 0xe0, 0xe1, 0xff} {
				sender.seq = seq
				sender.add(1, []byte{0})
			}
			sender.SetCurrent(tc.ack)

			var queued []byte
			for item := sender.queue; item != nil; item = item.next {
				queued = append(queued, item.seq)
			}
			require.Equal(t, tc.want, queued)
		})
	}
}
