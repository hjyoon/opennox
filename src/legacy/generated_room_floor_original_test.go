package legacy

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"slices"
	"testing"
	"unsafe"
)

func TestGeneratedRoomFloorAgainstGameEXE(t *testing.T) {
	// GAME.EXE 00524680 ran its inset and nested layer arithmetic under
	// startup control word 0x0e3f. The paint call boundaries supplied output
	// coordinates and dimensions without drawing any tiles.
	data, err := os.ReadFile("testdata/generated_room_floor_original.json")
	if err != nil {
		t.Fatal(err)
	}
	type rectangle struct {
		Position   [2]uint32
		Dimensions [2]int32
	}
	type layer struct {
		rectangle
		Type uint32
	}
	var cases []struct {
		Kind, NearKind, FarKind uint32
		Position                [2]uint32
		Dimensions              [2]int32
		Interior                rectangle
		Fills                   []layer
		FillKinds               []uint32
		Control                 uint16
		Result                  int32
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 152 {
		t.Fatalf("original floor cases = %d, want 152", len(cases))
	}
	var neighbors [2]mapgenRankedRoom
	neighborTokens := [3]uint32{}
	for i := range neighbors {
		neighbor := &neighbors[i]
		neighbor.kind = legacyUint32(i + 1)
		neighborTokens[i+1] = mapgenRankedRoomToken(neighbor)
		t.Cleanup(func() { forgetMapgenPointer(unsafe.Pointer(neighbor)) })
	}
	sides := [6][2]int{{}, {}, {0, 1}, {1, 0}, {2, 3}, {3, 2}}
	for i, sample := range cases {
		name := fmt.Sprintf("%03d-kind%d-neighbors%d%d", i, sample.Kind, sample.NearKind, sample.FarKind)
		t.Run(name, func(t *testing.T) {
			if sample.Control != 0x0e3f {
				t.Fatalf("original x87 control word = %#04x", sample.Control)
			}
			var room mapgenRankedRoom
			room.kind = legacyUint32(sample.Kind)
			for axis, position := range sample.Position {
				room.position[axis] = legacyUint32(position)
				room.cellDimensions[axis] = mapgenDimension(sample.Dimensions[axis])
			}
			if sample.Kind != 1 {
				near, far := sides[sample.Kind][0], sides[sample.Kind][1]
				room.links[near][0] = neighborTokens[sample.NearKind]
				room.links[far][0] = neighborTokens[sample.FarKind]
			}
			origin, dims := mapgenRoomFloorInterior(&room.mapgenRoomGeometry)
			interior := rectangle{Position: mapgenWaypointBits(origin), Dimensions: [2]int32{int32(dims[0]), int32(dims[1])}}
			if interior != sample.Interior {
				t.Errorf("interior = %08x %v, want %08x %v", interior.Position, interior.Dimensions,
					sample.Interior.Position, sample.Interior.Dimensions)
			}
			fills := make([]mapgenDecorFill, len(sample.FillKinds))
			var first legacyUint32
			for j := len(fills) - 1; j >= 0; j-- {
				fill := &fills[j]
				fill._type, fill.next_token = legacyUint32(sample.FillKinds[j]), first
				first = legacyUint32(registerMapgenPointer(unsafe.Pointer(fill)))
				t.Cleanup(func() { forgetMapgenPointer(unsafe.Pointer(fill)) })
			}
			area := mapgenFloorFillArea{
				origin: mapgenWorldPoint{x: float32(origin.x), y: float32(origin.y)},
				width:  int32(dims[0]), height: int32(dims[1]),
			}
			var layers []layer
			result := placeMapgenRoomFloorLayers_52489E(first, area, func(_ *mapgenDecorFill, bounds mapgenFloorFillArea, kind uint32) int32 {
				layers = append(layers, layer{
					Type: kind,
					rectangle: rectangle{
						Position:   [2]uint32{math.Float32bits(bounds.origin.x), math.Float32bits(bounds.origin.y)},
						Dimensions: [2]int32{bounds.width, bounds.height},
					},
				})
				return 1
			})
			if !slices.Equal(layers, sample.Fills) {
				t.Errorf("fill layer calls = %+v, want %+v", layers, sample.Fills)
			}
			if int32(result) != sample.Result {
				t.Errorf("final width = %d, want %d", result, sample.Result)
			}
		})
	}
}
