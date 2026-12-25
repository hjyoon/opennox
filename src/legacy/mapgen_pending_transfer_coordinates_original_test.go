package legacy

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

func TestMapgenPendingTransferCoordinatesAgainstGameEXE(t *testing.T) {
	// The original floating-point setup at 0043E2C1 ran before 004D0010.
	data, err := os.ReadFile("testdata/pending_map_transfer_coordinates_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name, Kind                              string
		Control                                 uint16
		Coords, Origin, Wall, After             [2]uint32
		AliasRow, Empty                         bool
		Calls                                   []string
		NextExtent, FinalExtent, OriginalExtent uint32
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	callCount := 0
	for _, tc := range cases {
		callCount += len(tc.Calls)
		t.Run(tc.Name, func(t *testing.T) {
			if tc.Control != 0x0e3f {
				t.Fatalf("original control word = %#x, want game mode", tc.Control)
			}
			obj := &server.Object{Extent: 0xf0010020}
			markers := new(interestingXferTestMarkers4D0010)
			var coords *[2]uint32
			var transfer unsafe.Pointer
			switch tc.Kind {
			case "hole", "unrelated":
				hole := new(server.HoleCollideData)
				obj.CollideData = unsafe.Pointer(hole)
				coords = (*[2]uint32)(unsafe.Pointer(&hole.DestinationX))
				if tc.Kind == "hole" {
					transfer = markers.ptr(3)
				}
			case "exit":
				exit := new(server.ExitCollideData)
				obj.CollideData = unsafe.Pointer(exit)
				coords = (*[2]uint32)(unsafe.Pointer(&exit.DestinationX))
				transfer = markers.ptr(4)
			case "glyph":
				glyph := new(server.GlyphInitData)
				obj.InitData = unsafe.Pointer(glyph)
				coords = (*[2]uint32)(unsafe.Pointer(&glyph.SpellArg.Pos))
				transfer = markers.ptr(6)
			default:
				t.Fatalf("unsupported transfer type %q", tc.Kind)
			}
			wall := &mapWallGridOriginPE32{Column: tc.Wall[0], Row: tc.Wall[1]}
			if tc.AliasRow {
				wall = (*mapWallGridOriginPE32)(unsafe.Add(unsafe.Pointer(coords), -4))
				if got := wall.Column; got != tc.Wall[0] {
					t.Fatalf("aliased wall column = %#x, want %#x", got, tc.Wall[0])
				}
			}
			*coords = tc.Coords
			first := obj
			if tc.Empty {
				first = nil
			}
			ops := interestingXferTestDeps4D0010(first, map[*server.Object]unsafe.Pointer{obj: transfer}, markers)
			var calls []string
			ops.firstPending = func() *server.Object {
				calls = append(calls, "first")
				return first
			}
			ops.nextPending = func(object *server.Object) *server.Object {
				calls = append(calls, "next")
				if object != obj {
					t.Fatal("unexpected object during pending traversal")
				}
				return object.Next()
			}
			ops.typeXfer = func(object *server.Object) unsafe.Pointer {
				calls = append(calls, "type")
				if object != obj {
					t.Fatal("unexpected object during type lookup")
				}
				return transfer
			}
			ops.mapWallOrigin = func() *mapWallGridOriginPE32 {
				calls = append(calls, "wall")
				return wall
			}
			result := interestingXferNative4D0010(&tc.Origin, 0x7ffffffe, ops)
			if uint32(result) != tc.NextExtent || obj.Extent != tc.FinalExtent || uint32(obj.ScriptIDVal) != tc.OriginalExtent {
				t.Errorf("extent state = %#x/%#x/%#x, want %#x/%#x/%#x",
					uint32(result), obj.Extent, uint32(obj.ScriptIDVal), tc.NextExtent, tc.FinalExtent, tc.OriginalExtent)
			}
			if !slices.Equal(calls, tc.Calls) {
				t.Errorf("transfer calls = %v, want %v", calls, tc.Calls)
			}
			if *coords != tc.After {
				t.Errorf("coordinate words = %08x, want %08x", *coords, tc.After)
			}
		})
	}
	if len(cases) != 22 || callCount != 127 {
		t.Fatalf("comparison coverage = %d cases, %d calls", len(cases), callCount)
	}
}
