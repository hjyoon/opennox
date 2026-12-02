package nxz

import (
	"bytes"
	"fmt"
	"io"
	"testing"
)

func TestReaderCopiesOverlappingAndWrappedMatches(t *testing.T) {
	const length = 521
	for _, distance := range []int{0, 1, 3, 20, 256, 521, windowSize - 1} {
		t.Run(fmt.Sprint(distance), func(t *testing.T) {
			r := &Reader{wpos: windowSize - 3, buf: []byte{0xaa}}
			for i := range r.win {
				r.win[i] = byte(i*17 + i/251)
			}
			wantWindow := r.win
			want := []byte{0xaa}
			pos := r.wpos
			for range length {
				b := wantWindow[(pos-uint(distance))%windowSize]
				want = append(want, b)
				wantWindow[pos%windowSize] = b
				pos++
			}
			r.copyMatch(length, distance)
			if !bytes.Equal(r.buf, want) || r.win != wantWindow || r.wpos != pos {
				t.Fatal("bulk match changed decoded bytes or history")
			}
		})
	}
}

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

func TestReaderResetClearsBufferedOutputAndHistory(t *testing.T) {
	r := NewReader(bytes.NewReader([]byte{0x6e, 0x6f, 0x00, 0x00, 0x80}))
	var first [1]byte
	if _, err := io.ReadFull(r, first[:]); err != nil || first[0] != 'A' {
		t.Fatalf("first stream yielded %q with error %v", first, err)
	}
	// A match at the start of the next stream reads from the end of the
	// ring. Simulate those positions being written by the previous stream.
	r.win[windowSize-2], r.win[windowSize-1] = 'B', 'C'
	r.Reset(bytes.NewReader([]byte{0x00, 0x00, 0x80}))
	var got [4]byte
	if _, err := io.ReadFull(r, got[:]); err != nil || got != [4]byte{} {
		t.Fatalf("reset stream yielded %x with error %v, want four zero bytes", got, err)
	}
}
