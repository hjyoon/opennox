package legacy

import (
	"encoding/binary"
	"encoding/json"
	"os"
	"testing"

	"github.com/opennox/opennox/v1/common/memmap"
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
	legacyWords.mapgenSelectedVariant_97CB68 = legacyUint32(words[2])
	floorEditorState.brushMode = words[3]
	floorEditorState.edgeTile, floorEditorState.edgeVariation = words[4], words[5]
	legacyWords.mapgenWallRebuildMode_97CB78 = legacyUint32(words[6])
	mapArchive.mergeWalls, mapArchive.repeatWalls = words[7], words[8]
	legacyAddressableWords.mapgenSelectedObjectTypeIndex_97CB90 = words[12]
	legacyAddressableWords.mapgenNextObjectExtent_97CB94 = words[13]
	mapArchive.selectedArchiveIndex = words[14]
}

func liveMapgenTileWordsForTest() (words [18]uint32) {
	raw := mapgenTileInitState()
	for i := range words {
		words[i] = binary.LittleEndian.Uint32(raw[4*i:])
	}
	// Read the live owners directly to check them independently of the snapshot.
	words[2] = uint32(legacyWords.mapgenSelectedVariant_97CB68)
	words[3] = floorEditorState.brushMode
	words[4], words[5] = floorEditorState.edgeTile, floorEditorState.edgeVariation
	words[6] = uint32(legacyWords.mapgenWallRebuildMode_97CB78)
	words[7], words[8] = mapArchive.mergeWalls, mapArchive.repeatWalls
	words[12] = legacyAddressableWords.mapgenSelectedObjectTypeIndex_97CB90
	words[13] = legacyAddressableWords.mapgenNextObjectExtent_97CB94
	words[14] = mapArchive.selectedArchiveIndex
	return words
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
		tile := &floorTileStorage.definitions[i]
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
				layer := &mapStagedFloorLayer{fields: floorTileFields{TileIndex: int32(entry.Tile), TileVariant: int32(entry.Variation)}}
				if edge := entry.Edge; edge != nil {
					layer.subtiles = &tileListNativeNode411350{
						floorTileFields: floorTileFields{TileIndex: edge[0], TileVariant: edge[1], EdgeIndex: edge[2], EdgeVariant: edge[3]},
					}
				}
				node := &mapStagedFloorTile{layer: layer, x: -1200, y: -1600}
				*link, link = node, &node.prev
			}
			var beforeRestore [18]uint32
			game4TilesServiceFactory = func() game4TilesServices {
				services := game4TilesDefaultServices()
				restore := services.restore
				services.restore = func(state *[72]byte) {
					beforeRestore = liveMapgenTileWordsForTest()
					restore(state)
				}
				return services
			}
			if got := placeMapgenStagedTiles(0, 0); got != sample.Result {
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
