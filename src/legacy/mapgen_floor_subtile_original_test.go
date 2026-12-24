package legacy

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestMapgenFloorSubtilesAgainstGameEXE(t *testing.T) {
	// GAME.EXE ran 00543C50, 00543E60 and 00543EB0 against synthetic lists and
	// edge sizes. The original merge table was loaded and the harness recorded
	// calls at the allocator, release, merge and Logic RNG boundaries.
	data, err := os.ReadFile("testdata/floor_subtile_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var original struct {
		List []struct {
			Name                                     string
			Base, Tile, Variation, Edge, Mask, Merge int32
			Result                                   int32
			Initial                                  [][4]int32
			Sizes, Random                            [][3]int32
			After, Allocated                         [][5]int32
			Released                                 []int32
			MergeCalls                               [][2]int32
		}
		Variants []struct {
			Shape            [3]int32
			Selector, Result int32
			Random           [][3]int32
		}
	}
	if err := json.Unmarshal(data, &original); err != nil {
		t.Fatal(err)
	}
	if len(original.List) != 22 || len(original.Variants) != 72 {
		t.Fatalf("original list/variant cases = %d/%d, want 22/72", len(original.List), len(original.Variants))
	}
	stock, err := os.ReadFile("../common/memmap/nox/blobdata/blob_587000.dat")
	if err != nil {
		t.Fatal(err)
	}
	const tableSize = 4 * mapgenFloorEdgeSelectorCount * mapgenFloorEdgeSelectorCount
	table := memmap.Slice(0x587000, mapgenFloorEdgeMergeOffset_5CC070)[:tableSize]
	previousTable := slices.Clone(table)
	t.Cleanup(func() { copy(table, previousTable) })
	copy(table, stock[mapgenFloorEdgeMergeOffset_5CC070:][:tableSize])

	for _, sample := range original.List {
		t.Run(sample.Name, func(t *testing.T) {
			for _, shape := range sample.Sizes {
				setOriginalFloorSubtileShape(t, shape)
			}
			// Each edit can append at most one node. Seed the actual pool with
			// that node so both allocation and the release order are observable.
			nodes, free := alloc.Make([]tileListNativeNode411350(nil), len(sample.Initial)+1)
			t.Cleanup(free)
			identities := make(map[*tileListNativeNode411350]int32, len(nodes))
			for i := range nodes {
				identities[&nodes[i]] = int32(i + 1)
			}
			var head *tileListNativeNode411350
			link := &head
			for i, fields := range sample.Initial {
				node := &nodes[i]
				node.TileIndex, node.TileVariant, node.EdgeIndex, node.EdgeVariant = fields[0], fields[1], fields[2], fields[3]
				*link, link = node, &node.Next
			}
			spare := &nodes[len(nodes)-1]
			const unusedTile = -1
			spare.TileIndex = unusedTile
			previousPool := floorEditorState.freeSubtiles_663EC8.Head
			t.Cleanup(func() { floorEditorState.freeSubtiles_663EC8.Head = previousPool })
			floorEditorState.freeSubtiles_663EC8.Head = spare

			draw := originalFloorSubtileRandom(t, sample.Random)
			resolve := func(edgeIndex, selector int32) int32 {
				return resolveMapgenFloorEdgeVariant(edgeIndex, selector, draw, nil)
			}
			var merges [][2]int32
			merge := func(node *tileListNativeNode411350, selector int32) bool {
				merges = append(merges, [2]int32{identities[node], selector})
				return mergeMapgenFloorSubtileEdge(node, selector, resolve, nil)
			}
			paint := mapgenFloorSubtilePaint{tileIndex: sample.Tile, tileVariant: sample.Variation, edgeIndex: sample.Edge, edgeVariant: sample.Mask}
			if result := editMapgenFloorSubtiles(sample.Base, &head, paint, sample.Merge != 0, resolve, merge, nil); result != sample.Result {
				t.Errorf("result = %d, want %d", result, sample.Result)
			}
			if !slices.Equal(merges, sample.MergeCalls) {
				t.Errorf("merge calls = %v, want %v", merges, sample.MergeCalls)
			}
			fields := func(node *tileListNativeNode411350) [5]int32 {
				return [5]int32{identities[node], node.TileIndex, node.TileVariant, node.EdgeIndex, node.EdgeVariant}
			}
			var after [][5]int32
			for node := head; node != nil; node = node.Next {
				if len(after) == len(nodes) || identities[node] == 0 {
					t.Fatal("unexpected node in the painted list")
				}
				after = append(after, fields(node))
			}
			if !slices.Equal(after, sample.After) {
				t.Errorf("painted list = %v, want %v", after, sample.After)
			}
			var allocated [][5]int32
			if spare.TileIndex != unusedTile {
				allocated = append(allocated, fields(spare))
			}
			if !slices.Equal(allocated, sample.Allocated) {
				t.Errorf("allocated = %v, want %v", allocated, sample.Allocated)
			}
			var pool []int32
			for node := floorEditorState.freeSubtiles_663EC8.Head; node != nil; node = node.Next {
				if len(pool) == len(nodes) || identities[node] == 0 {
					t.Fatal("unexpected node in the recycled list")
				}
				pool = append(pool, identities[node])
			}
			wantPool := slices.Clone(sample.Released)
			slices.Reverse(wantPool) // Releases prepend to the pool.
			if len(sample.Allocated) == 0 {
				wantPool = append(wantPool, identities[spare])
			}
			if !slices.Equal(pool, wantPool) {
				t.Errorf("recycled list = %v, want %v", pool, wantPool)
			}
		})
	}
	for i, sample := range original.Variants {
		t.Run(fmt.Sprintf("edge-variant-%02d", i), func(t *testing.T) {
			setOriginalFloorSubtileShape(t, sample.Shape)
			result := resolveMapgenFloorEdgeVariant(sample.Shape[0], sample.Selector, originalFloorSubtileRandom(t, sample.Random), nil)
			if result != sample.Result {
				t.Errorf("variant for shape %v and selector %d = %d, want %d", sample.Shape, sample.Selector, result, sample.Result)
			}
		})
	}
}

func setOriginalFloorSubtileShape(t *testing.T, shape [3]int32) {
	t.Helper()
	definition := floorEdgeDefinitionAt_8623E0(uint32(shape[0]))
	x, y := definition.VariantExtentX, definition.VariantExtentY
	t.Cleanup(func() { definition.VariantExtentX, definition.VariantExtentY = x, y })
	definition.VariantExtentX, definition.VariantExtentY = byte(shape[1]), byte(shape[2])
}

func originalFloorSubtileRandom(t *testing.T, draws [][3]int32) func(minimum, maximum int32) int32 {
	t.Helper()
	cursor := 0
	t.Cleanup(func() {
		if cursor != len(draws) {
			t.Errorf("RNG draws = %d, want %d", cursor, len(draws))
		}
	})
	return func(minimum, maximum int32) int32 {
		if cursor == len(draws) {
			t.Fatalf("unexpected RNG draw [%d,%d]", minimum, maximum)
		}
		want := draws[cursor]
		cursor++
		if minimum != want[0] || maximum != want[1] {
			t.Errorf("RNG draw %d bounds = [%d,%d], want [%d,%d]", cursor, minimum, maximum, want[0], want[1])
		}
		return want[2]
	}
}
