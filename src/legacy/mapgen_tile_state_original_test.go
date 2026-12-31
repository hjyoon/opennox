package legacy

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"os"
	"testing"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

type mapgenTileStateOriginalFixture struct {
	Staged []struct {
		Name    string
		Entries []struct {
			Tile, Variation uint32
			Edge            *[4]int32
		}
		Transparent                  int32
		Before, BeforeRestore, After [18]uint32
		BeforeActive, AfterActive    uint32
		Result                       int32
	}
	Direct []struct {
		Name                   string
		Before, After          [18]uint32
		SourceOffset           int
		External               bool
		LowerGuard, UpperGuard uint32
	}
}

func readMapgenTileStateOriginalFixture(t *testing.T) mapgenTileStateOriginalFixture {
	t.Helper()
	data, err := os.ReadFile("testdata/mapgen_tile_state_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture mapgenTileStateOriginalFixture
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture.Staged) != 5 || len(fixture.Direct) != 6 {
		t.Fatalf("original capture has %d staged and %d direct cases, want 5 and 6", len(fixture.Staged), len(fixture.Direct))
	}
	return fixture
}

func encodeMapgenTileWordsForTest(words [18]uint32) (image [72]byte) {
	for i, value := range words {
		binary.LittleEndian.PutUint32(image[4*i:], value)
	}
	return image
}

func setMapgenTileWordsForTest(words [18]uint32) {
	*mapgenTileInitState() = encodeMapgenTileWordsForTest(words)
}

func liveMapgenTileWordsForTest() (words [18]uint32) {
	raw := mapgenTileInitState()
	for i := range words {
		words[i] = binary.LittleEndian.Uint32(raw[4*i:])
	}
	return words
}

func TestMapgenTileRestoreAgainstGameEXE(t *testing.T) {
	checkMapgenTileRestoreAgainstGameEXE(t, restoreMapgenTileState_4D3C50, mapgenTileInitState)
}

func checkMapgenTileRestoreAgainstGameEXE(t *testing.T, restore func(*[72]byte), snapshot func() *[72]byte) {
	t.Helper()
	// 004D3C50 stores all 18 words in ascending address order.
	fixture := readMapgenTileStateOriginalFixture(t)
	preserveMapgenWorkspaceSettings(t)
	raw := memmap.Slice(mapgenTileStateBase, mapgenSelectedTileOffset_97CB60-4)[:80]
	old := bytes.Clone(raw)
	t.Cleanup(func() { copy(raw, old) })
	for _, sample := range fixture.Direct {
		t.Run(sample.Name, func(t *testing.T) {
			setMapgenTileWordsForTest(sample.Before)
			binary.LittleEndian.PutUint32(raw[:4], sample.LowerGuard)
			binary.LittleEndian.PutUint32(raw[76:], sample.UpperGuard)
			floorEditorState.edgeSelectionActive_8341F0 = 2
			source := (*[72]byte)(raw[4+sample.SourceOffset:])
			if sample.External {
				image := encodeMapgenTileWordsForTest(sample.After)
				source = &image
			}
			restore(source)
			if got := liveMapgenTileWordsForTest(); got != sample.After {
				t.Errorf("live restored words = %x, want %x", got, sample.After)
			}
			packed := snapshot()
			if want := encodeMapgenTileWordsForTest(sample.After); packed != mapgenTileInitState() || *packed != want {
				t.Errorf("snapshot address or bytes differ: got %x, want %x", packed, want)
			}
			if lower, upper := binary.LittleEndian.Uint32(raw[:4]), binary.LittleEndian.Uint32(raw[76:]); lower != sample.LowerGuard || upper != sample.UpperGuard {
				t.Errorf("adjacent words = %08x/%08x, want %08x/%08x", lower, upper, sample.LowerGuard, sample.UpperGuard)
			}
			if got := floorEditorState.edgeSelectionActive_8341F0; got != 2 {
				t.Errorf("edge selection active after direct restore = %d, want 2", got)
			}
		})
	}
}

func TestMapgenTileSnapshotReadsLiveEditorWords(t *testing.T) {
	// The GAME.EXE 004D3C70 pointer returned the same edited word on the
	// next call, without rewriting any of the other 17 DWORDs or its guards.
	preserveMapgenWorkspaceSettings(t)
	var initial [18]uint32
	for i := range initial {
		initial[i] = 0x11001000 + 17*uint32(i)
	}
	for _, sample := range []struct {
		name          string
		index         int
		written, read uint32
	}{
		{"brush mode", 3, 1, 1},
		{"edge tile", 4, 12, 12},
		{"edge variation", 5, 6, 6},
		{"merge walls", 7, 0, 0},
		{"repeat walls", 8, 1, 1},
		{"selected archive index", 14, 19, 19},
		{"editor scratch flag", 17, 1, 1},
	} {
		t.Run(sample.name, func(t *testing.T) {
			setMapgenTileWordsForTest(initial)
			live := mapgenTileInitState()
			binary.LittleEndian.PutUint32(live[sample.index*4:], sample.written)
			expected := initial
			expected[sample.index] = sample.read
			if snapshot := snapshotMapgenTileState_4D3C70(); snapshot != encodeMapgenTileWordsForTest(expected) {
				t.Fatalf("edited word = %08x, want %08x", binary.LittleEndian.Uint32(snapshot[sample.index*4:]), sample.read)
			}
		})
	}
}

func TestMapgenStagedTileRestoreAgainstGameEXE(t *testing.T) {
	// GAME.EXE 00504150 ran the original selectors and paints at off-grid
	// positions. Record the live words at the entry to 004D3C50 and after return.
	fixture := readMapgenTileStateOriginalFixture(t)
	preserveMapgenWorkspaceSettings(t)
	transparent := memmap.PtrInt32(0x587000, 229704)
	edgeCount := thingEdgeCountCell411850()
	oldTransparent, oldCount := *transparent, *edgeCount
	oldHead, oldFactory := mapStaging.tileHead, game4TilesServiceFactory
	t.Cleanup(func() {
		*transparent, *edgeCount = oldTransparent, oldCount
		mapStaging.tileHead, game4TilesServiceFactory = oldHead, oldFactory
	})
	*edgeCount = 8
	for i := uint32(0); i < 8; i++ {
		tile := &floorTileStorage.Definitions[i]
		edge := floorEdgeDefinitionAt_8623E0(i)
		oldTile, oldEdge := *tile, *edge
		t.Cleanup(func() { *tile, *edge = oldTile, oldEdge })
		tile.VariantColumns, tile.VariantRows = 5, 6
		binary.LittleEndian.PutUint16(edge.VariantCount[:], 8)
		edge.VariantExtentX, edge.VariantExtentY = 3, 3
	}
	for _, sample := range fixture.Staged {
		t.Run(sample.Name, func(t *testing.T) {
			setMapgenTileWordsForTest(sample.Before)
			floorEditorState.edgeSelectionActive_8341F0 = sample.BeforeActive
			*transparent = sample.Transparent
			mapStaging.tileHead = nil
			link := &mapStaging.tileHead
			for _, entry := range sample.Entries {
				layer := &mapStagedFloorLayer{Fields: floorTileFields{TileIndex: int32(entry.Tile), TileVariant: int32(entry.Variation)}}
				if edge := entry.Edge; edge != nil {
					layer.Subtiles = &tileListNativeNode411350{
						FloorTileFields: floorTileFields{TileIndex: edge[0], TileVariant: edge[1], EdgeIndex: edge[2], EdgeVariant: edge[3]},
					}
				}
				node := &mapStagedFloorTile{Layer: layer, X: -1200, Y: -1600}
				*link, link = node, &node.Previous
			}
			var beforeRestore [18]uint32
			game4TilesServiceFactory = func(*server.Server) game4TilesServices {
				services := game4TilesDefaultServices(nil)
				save := services.saveBrush
				services.saveBrush = func() func() {
					restore := save()
					return func() {
						beforeRestore = liveMapgenTileWordsForTest()
						restore()
					}
				}
				return services
			}
			if got := placeMapgenStagedTiles(0, 0, nil); got != sample.Result {
				t.Errorf("placement returned %d, want %d", got, sample.Result)
			}
			if beforeRestore != sample.BeforeRestore {
				t.Errorf("words before restore = %x, want %x", beforeRestore, sample.BeforeRestore)
			}
			if got := liveMapgenTileWordsForTest(); got != sample.After {
				t.Errorf("words after restore = %x, want %x", got, sample.After)
			}
			if got := floorEditorState.edgeSelectionActive_8341F0; got != sample.AfterActive {
				t.Errorf("edge selection active after restore = %d, want %d", got, sample.AfterActive)
			}
		})
	}
}
