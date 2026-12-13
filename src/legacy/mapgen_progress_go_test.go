package legacy

import (
	"strings"
	"testing"
)

func TestMapgenProgressGoCallbackOrder(t *testing.T) {
	current, previous, sequence := uint32(0), uint32(5000), uint32(0xFFFF)
	var events []string
	mapgenUpdateProgress(0x9D, &current, &previous, mapgenProgressServices{
		ticks: func() uint64 {
			events = append(events, "ticks")
			return 300
		},
		poll: func() int32 {
			events = append(events, "poll")
			if current != 300 || previous != 0 {
				t.Fatalf("progress timing during input poll = %d/%d", current, previous)
			}
			current, previous = 400, 40
			return 0
		},
		threshold: func() int32 {
			events = append(events, "threshold")
			return 250
		},
		sequence: func() *uint32 {
			events = append(events, "sequence")
			return &sequence
		},
		display: func(packet [3]byte) {
			events = append(events, "display")
			if packet != [3]byte{0x9D, 0xFF, 0xFF} || previous != 40 || sequence != 0x10000 {
				t.Fatalf("progress state during display = %x, last %d, sequence %#x", packet, previous, sequence)
			}
			current, previous, sequence = 777, 888, 0xABCDEF12
		},
	})
	if strings.Join(events, ",") != "ticks,poll,threshold,sequence,display" || current != 777 || previous != 777 || sequence != 0xABCDEF12 {
		t.Fatalf("progress state after display = %v, timing %d/%d, sequence %#x", events, current, previous, sequence)
	}
}
