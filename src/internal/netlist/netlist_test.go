package netlist

import (
	"bytes"
	"testing"

	"github.com/opennox/opennox/v1/common/ntype"
)

func TestCopyPacketsAReusesBackingBuffer(t *testing.T) {
	const ind = ntype.PlayerInd(hostIndex)

	list := New()
	list.Init()
	t.Cleanup(list.Free)

	for i := 0; i < bufSize*2; i++ {
		want := []byte{byte(i), byte(i >> 8)}
		if !list.AddToMsgListCli(ind, Kind1, want) {
			t.Fatalf("iteration %d: failed to queue packet after previous packets were drained", i)
		}
		if got := list.CopyPacketsA(ind, Kind1); !bytes.Equal(got, want) {
			t.Fatalf("iteration %d: CopyPacketsA() = %v, want %v", i, got, want)
		}
	}
}

func TestCopyPacketsAIntoPacksAndClearsTheClientQueue(t *testing.T) {
	const ind = ntype.PlayerInd(hostIndex)
	list := New()
	list.Init()
	t.Cleanup(list.Free)
	var scratch PacketBuffer
	for _, payloads := range [][2][]byte{
		{{1, 2}, {3, 4, 5}},
		{{6}, {7, 8}},
	} {
		for _, payload := range payloads {
			if !list.AddToMsgListCli(ind, Kind0, payload) {
				t.Fatal("could not queue client packet")
			}
		}
		want := append(append([]byte(nil), payloads[0]...), payloads[1]...)
		got := list.CopyPacketsAInto(ind, Kind0, &scratch)
		if !bytes.Equal(got, want) || &got[0] != &scratch[0] {
			t.Fatalf("copied batch = %v, want %v in the supplied storage", got, want)
		}
		if list.ByInd(ind, Kind0).Count() != 0 || list.buffersList[Kind0+1][ind].cur != 0 {
			t.Fatal("client send list or its backing storage retained the batch")
		}
	}
}
