package legacy

import (
	"bytes"
	"encoding/binary"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

func TestCopyWOLPublishedMapRulesPreservesHeaderAndLastByte(t *testing.T) {
	// GAME.EXE 004166BD and 0043AAC5 start at +0x6F and copy 58 bytes.
	const rulesOffset, publishedSize = 0x6F, 169
	if got := unsafe.Sizeof(server.Settings{}); got < publishedSize {
		t.Fatalf("host settings hold %d bytes, published record needs %d", got, publishedSize)
	}
	var published server.Settings
	buffer := (*[unsafe.Sizeof(published)]byte)(unsafe.Pointer(&published))
	for i := range buffer {
		buffer[i] = byte(i*13 + 8)
	}
	want := *buffer
	var wire [58]byte
	for i := range wire {
		wire[i] = byte(i*31 + 4)
	}
	var settings server.GameSettingsRecord
	if n, err := binary.Decode(wire[:], binary.LittleEndian, &settings); err != nil || n != len(wire) {
		t.Fatalf("decoding the settings fixture consumed %d bytes: %v", n, err)
	}
	copy(want[rulesOffset:publishedSize], wire[:])

	rules := copyWOLPublishedMapRules(&published, &settings)
	if !bytes.Equal(rules[:], wire[:]) || *buffer != want {
		t.Fatal("publishing the rules changed the header, last rule byte or adjacent data")
	}
}

func TestResetPublishedServerSettingsPreservesPE32Boundary416519(t *testing.T) {
	var published server.Settings
	buffer := (*[unsafe.Sizeof(published)]byte)(unsafe.Pointer(&published))
	for i := range buffer {
		buffer[i] = byte(i*29 + 17)
	}
	want := *buffer
	clear(want[:169])
	// Values written after GAME.EXE clears the 169-byte record.
	want[0x34], want[0x35] = 32, 32
	want[0x3e], want[0x4a], want[0x65] = 1, 20, 0xff
	binary.LittleEndian.PutUint32(want[0x69:], 0xffffffff)
	published.ResetPublishedDefaults_416519()
	if *buffer != want {
		t.Fatalf("reset bytes %x, want %x", *buffer, want)
	}
}
