package nxz

import (
	"bytes"
	"io"
	"testing"
)

func TestReaderBackreference(t *testing.T) {
	// Two literals followed by a four-byte match two bytes back.
	packed := []byte{0x6e, 0x6f, 0x00, 0x00, 0x80}
	r := NewReader(bytes.NewReader(packed))
	var got [6]byte
	for start := 0; start < len(got); start += 3 {
		if _, err := io.ReadFull(r, got[start:start+3]); err != nil {
			t.Fatal(err)
		}
	}
	if string(got[:]) != "ABABAB" {
		t.Fatalf("decoded %q, want ABABAB", got)
	}
}
