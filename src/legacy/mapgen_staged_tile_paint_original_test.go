package legacy

import (
	"encoding/binary"
	"encoding/json"
	"math"
	"os"
	"reflect"
	"slices"
	"testing"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func TestMapgenStagedTilePaintAgainstGameEXE(t *testing.T) {
	// GAME.EXE 00504150 ran its lookup, list traversal, x87 arithmetic,
	// and 72-byte state copy with paint services observed in place.
	type call struct {
		Call   string
		Values []int64
	}
	var cases []struct {
		Name               string
		Delta              [2]int32
		Points             [][2]uint32
		Definitions        []string
		DefinitionCount    int32
		Cached, FinalCache int32
		Edges              bool
		Mutations          uint32
		Result, PointSlots int32
		Calls              []call
	}
	data, err := os.ReadFile("testdata/mapgen_staged_tile_paint_original.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 32 {
		t.Fatalf("original capture has %d tile cases, want 32", len(cases))
	}
	const (
		setHeadAfterSnapshot uint32 = 1 << iota
		replaceLayerAfterImage
		setCacheAfterMode
		movePointAfterBase
		changeLinksAfterSubtile
	)
	calls := 0
	for _, test := range cases {
		calls += len(test.Calls)
		t.Run(test.Name, func(t *testing.T) {
			transparent := memmap.PtrInt32(0x587000, 229704)
			oldCache, oldCount := *transparent, floorTileStorage.Count
			oldHead, oldFactory := mapStaging.tileHead, game4TilesServiceFactory
			definitions := floorTileStorage.Definitions[:len(test.Definitions)]
			oldDefinitions := slices.Clone(definitions)
			t.Cleanup(func() {
				copy(definitions, oldDefinitions)
				*transparent, floorTileStorage.Count = oldCache, oldCount
				mapStaging.tileHead, game4TilesServiceFactory = oldHead, oldFactory
			})
			*transparent, floorTileStorage.Count = test.Cached, uint32(test.DefinitionCount)
			for i, name := range test.Definitions {
				clear(definitions[i].NameBuf[:])
				copy(definitions[i].NameBuf[:], name)
			}

			var edges [3]tileListNativeNode411350
			for i := range edges {
				edges[i] = tileListNativeNode411350{
					FloorTileFields: floorTileFields{
						TileIndex: math.MinInt32 + int32(i), TileVariant: -200 - int32(i),
						EdgeIndex: 70 + int32(i), EdgeVariant: 300 + int32(i),
					},
				}
				if i+1 < len(edges) {
					edges[i].Next = &edges[i+1]
				}
			}
			layers := make([]mapStagedFloorLayer, len(test.Points))
			tiles := make([]mapStagedFloorTile, len(test.Points))
			for i, pair := range test.Points {
				layers[i].Fields = floorTileFields{TileIndex: int32(i + 1), TileVariant: int32(100 + i)}
				if test.Edges && i != 1 {
					layers[i].Subtiles = &edges[0]
				}
				tiles[i] = mapStagedFloorTile{Layer: &layers[i],
					X: math.Float32frombits(pair[0]), Y: math.Float32frombits(pair[1])}
			}
			mapStaging.tileHead = nil
			if len(tiles) != 0 {
				mapStaging.tileHead = &tiles[0]
			}
			if len(tiles) > 1 {
				tiles[0].Previous = &tiles[1]
			}
			if test.Mutations&setHeadAfterSnapshot != 0 {
				mapStaging.tileHead = &tiles[1]
			}

			var state [72]byte
			for i := range state {
				state[i] = byte(17 + 3*i)
			}
			originalState := state
			var events []call
			slots := make(map[*mapgenWaypointPoint]struct{})
			seen := make(map[string]bool)
			add := func(kind string, values ...int64) {
				if values == nil {
					values = []int64{}
				}
				events = append(events, call{kind, values})
			}
			configure := func(kind string, offset int, value int32) {
				add(kind, int64(value))
				binary.LittleEndian.PutUint32(state[offset:], uint32(value))
				if kind == "image" && !seen[kind] && test.Mutations&replaceLayerAfterImage != 0 {
					tiles[0].Layer = &layers[2]
					tiles[0].X, tiles[0].Y = 999.25, -999.25
				}
				if kind == "mode" && !seen[kind] && test.Mutations&setCacheAfterMode != 0 {
					*transparent = 3
				}
				seen[kind] = true
			}
			paint := func(kind string, at *mapgenWaypointPoint) {
				slots[at] = struct{}{}
				add(kind, int64(math.Float32bits(float32(at.x))), int64(math.Float32bits(float32(at.y))))
				if kind == "base" && !seen[kind] && test.Mutations&movePointAfterBase != 0 {
					at.x, at.y = 101.75, -63.125
				}
				if kind == "subtile" && !seen[kind] && test.Mutations&changeLinksAfterSubtile != 0 {
					edges[0].Next = &edges[2]
					tiles[0].Previous = &tiles[2]
				}
				seen[kind] = true
			}
			game4TilesServiceFactory = func(*server.Server) game4TilesServices {
				return game4TilesServices{
					snapshot: func() [72]byte {
						add("snapshot")
						if test.Mutations&setHeadAfterSnapshot != 0 {
							mapStaging.tileHead = &tiles[0]
						}
						return state
					},
					restore: func(saved *[72]byte) {
						add("restore")
						state = *saved
					},
					image:     func(value int32) { configure("image", 0, value) },
					variation: func(value int32) { configure("variation", 4, value) },
					mode:      func(value int32) { configure("mode", 12, value) },
					base:      func(at *mapgenWaypointPoint) { paint("base", at) },
					byte3:     func(value int32) { configure("edge", 16, value) },
					byte4:     func(value int32) { configure("edge-variation", 20, value) },
					subtile:   func(at *mapgenWaypointPoint) { paint("subtile", at) },
				}
			}
			result := placeMapgenStagedTiles(test.Delta[0], test.Delta[1], nil)
			if result != test.Result || *transparent != test.FinalCache || int32(len(slots)) != test.PointSlots ||
				state != originalState || !reflect.DeepEqual(events, test.Calls) {
				t.Errorf("tile placement got result %d, cache %d, points %d, restored %t, events %v; want %d, %d, %d, true, %v",
					result, *transparent, len(slots), state == originalState, events, test.Result, test.FinalCache, test.PointSlots, test.Calls)
			}
		})
	}
	if calls != 422 {
		t.Fatalf("original capture has %d calls, want 422", calls)
	}
}
