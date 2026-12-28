package legacy

import (
	"bytes"
	"testing"
)

func TestStatsPacketKeepsFieldOrderAcrossWrites_42C480(t *testing.T) {
	var fields statsFields
	fields.addUint8("BYTE", 0xa3)
	fields.addUint16("WORD", 0x8831)
	want := []byte{
		0, 28, 0, 0,
		'W', 'O', 'R', 'D', 0, 3, 0, 2, 0x88, 0x31, 0, 0,
		'B', 'Y', 'T', 'E', 0, 2, 0, 1, 0xa3, 0, 0, 0,
	}
	for i := range 2 {
		var n uint32
		got := fields.packet(&n)
		if !bytes.Equal(got, want) || n != uint32(len(want)) {
			t.Fatalf("write %d got packet %x with length %d, want %x", i+1, got, n, want)
		}
	}

	fields.addString("TEXT", "x")
	wantWithText := []byte{
		0, 40, 0, 0,
		'T', 'E', 'X', 'T', 0, 7, 0, 2, 'x', 0, 0, 0,
	}
	wantWithText = append(wantWithText, want[4:]...)
	var n uint32
	if got := fields.packet(&n); !bytes.Equal(got, wantWithText) || n != uint32(len(wantWithText)) {
		t.Fatalf("write after appending got packet %x with length %d, want %x", got, n, wantWithText)
	}
}
