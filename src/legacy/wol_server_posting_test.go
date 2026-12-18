package legacy

import (
	"bytes"
	"encoding/binary"
	"testing"

	"github.com/opennox/opennox/v1/server"
)

func TestCopyWOLPublishedMapRulesPreservesHeaderAndLastByte(t *testing.T) {
	// GAME.EXE 004166BD and 0043AAC5 start at +0x6F and copy 58 bytes.
	const rulesOffset, publishedSize = 0x6F, 169
	var buffer [publishedSize + 2]byte
	for i := range buffer {
		buffer[i] = byte(i*13 + 8)
	}
	want := buffer
	var wire [58]byte
	for i := range wire {
		wire[i] = byte(i*31 + 4)
	}
	var settings server.GameSettingsRecord
	if n, err := binary.Decode(wire[:], binary.LittleEndian, &settings); err != nil || n != len(wire) {
		t.Fatalf("decoding the settings fixture consumed %d bytes: %v", n, err)
	}
	copy(want[1+rulesOffset:1+publishedSize], wire[:])

	rules := copyWOLPublishedMapRules(buffer[1:1+publishedSize], &settings)
	if !bytes.Equal(rules, wire[:]) || buffer != want {
		t.Fatal("publishing the rules changed the header, last rule byte or adjacent data")
	}
}
