package legacy

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"testing"

	"github.com/opennox/opennox/v1/server"
)

func TestSavedMapOriginAcrossByteGrid51DEA0(t *testing.T) {
	// GAME.EXE 0051DEA0, X and Y at wall +5/+6. Hash the two resulting
	// DWORDs at 00833968 in input order, including unchanged negative minima.
	const want = "ab1788145e335c1ea1b373984d29fb99d1b71b0c6181c663f58a24f9cf17d137"
	h := sha256.New()
	for _, initial := range []uint32{0, 1, 127, 128, 254, 255, 256, 0x7fffffff, 0x80000000, 0xffffffff} {
		for x := range 256 {
			origin := mapWallGridOriginPE32{Column: initial, Row: initial}
			wall := server.Wall{GridX: byte(x), GridY: byte(255 - x)}
			includeWallInSavedMapOrigin_51DEA0(&wall, &origin)
			var buf [8]byte
			binary.LittleEndian.PutUint32(buf[:], origin.Column)
			binary.LittleEndian.PutUint32(buf[4:], origin.Row)
			h.Write(buf[:])
		}
	}
	if got := fmt.Sprintf("%x", h.Sum(nil)); got != want {
		t.Fatalf("saved wall origins = %s, want GAME.EXE %s", got, want)
	}
}

func TestMapCountWalls51DEA0(t *testing.T) {
	// GAME.EXE 0051DEA0 reads unsigned wall coordinates and signed minima.
	for _, tc := range []struct {
		name        string
		before      [2]uint32
		coordinates [2]byte
		after       [2]uint32
	}{
		{"first", [2]uint32{256, 256}, [2]byte{91, 37}, [2]uint32{91, 37}},
		{"row_only", [2]uint32{91, 37}, [2]byte{120, 12}, [2]uint32{91, 12}},
		{"column_only", [2]uint32{91, 12}, [2]byte{80, 20}, [2]uint32{80, 12}},
		{"equal", [2]uint32{80, 12}, [2]byte{80, 12}, [2]uint32{80, 12}},
		{"higher", [2]uint32{80, 12}, [2]byte{100, 50}, [2]uint32{80, 12}},
		{"zero_edges", [2]uint32{1, 255}, [2]byte{0, 0}, [2]uint32{0, 0}},
		{"byte_limits", [2]uint32{256, 256}, [2]byte{255, 255}, [2]uint32{255, 255}},
		{"minimum_edges", [2]uint32{0, 0}, [2]byte{255, 255}, [2]uint32{0, 0}},
		{"dword_high", [2]uint32{0x7fffffff, 0x80000000}, [2]byte{128, 129}, [2]uint32{128, 0x80000000}},
		{"dword_max", [2]uint32{0xffffffff, 0xffffffff}, [2]byte{17, 255}, [2]uint32{0xffffffff, 0xffffffff}},
		{"column_equal", [2]uint32{128, 130}, [2]byte{128, 129}, [2]uint32{128, 129}},
		{"row_equal", [2]uint32{130, 128}, [2]byte{129, 128}, [2]uint32{129, 128}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			minimum := mapWallGridOriginPE32{Column: tc.before[0], Row: tc.before[1]}
			includeWallInSavedMapOrigin_51DEA0(&server.Wall{GridX: tc.coordinates[0], GridY: tc.coordinates[1]}, &minimum)
			if got := [2]uint32{minimum.Column, minimum.Row}; got != tc.after {
				t.Fatalf("minimum = %v, want %v", got, tc.after)
			}
		})
	}
}
