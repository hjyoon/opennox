package netstr

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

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
			sender := newReliableSender(func(packet []byte) (int, error) {
				sent = append(sent, packet[1])
				return len(packet), nil
			})
			sender.Now = func() time.Duration { return now }
			sender.seq = 0xfc
			for i := 0; i < 8; i++ {
				_, err := sender.Send(1, []byte{0})
				require.NoError(t, err)
			}
			sent = nil
			sender.SetCurrent(tc.ack)
			require.Equal(t, len(tc.want), sender.InQueue())
			sender.Resend()
			require.Equal(t, []byte{tc.ack}, sent)

			sent = nil
			now += reliableRetry
			sender.ScheduleAndResend()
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
			sender := newReliableSender(nil)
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
