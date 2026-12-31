package netstr

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"testing"

	"github.com/opennox/libs/prand"
)

func TestPacketDropThreshold552020(t *testing.T) {
	// game_exe_packet_drop.py records the returned length for one full
	// cosmetic random table at each threshold, first as client then host.
	g := NewStreams(nil)
	g.Xor = false
	var dst bytes.Buffer
	packet := udpDatagram{data: []byte{1, 2, 3, 4, 5, 6, 7}}
	var results []byte
	for _, host := range []bool{false, true} {
		g.IsHost = func() bool { return host }
		for _, threshold := range []int{-1, 0, 1, 2, 50, 99, 100} {
			rng := prand.New(0)
			g.PacketDropRand = rng.Int
			g.PacketDrop = threshold
			for i := range 4096 {
				dst.Reset()
				n := g.decodeDatagram(&dst, packet)
				expected := (i + 1) % 4096
				if host {
					expected = 0
				}
				if rng.Index() != expected || dst.Len() != n || n != 0 && !bytes.Equal(dst.Bytes(), packet.data) {
					t.Fatalf("host=%t threshold=%d packet=%d index=%d want=%d, length=%d stored=%d", host, threshold, i, rng.Index(), expected, n, dst.Len())
				}
				results = append(results, byte(n))
			}
		}
	}
	if got := fmt.Sprintf("%x", sha256.Sum256(results)); got != "1f6fee96bb8891a5e190dfcca82759ea3927f47d58aba3a6339742f998cab481" {
		t.Fatalf("packet decisions differ from GAME.EXE: %s", got)
	}
}
