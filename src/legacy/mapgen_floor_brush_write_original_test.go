package legacy

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type originalFloorBrushCell struct {
	Header                 uint32
	Upper, Lower           [4]int32
	UpperEdges, LowerEdges [][5]int32
}

func TestMapgenFloorBrushWriteAgainstGameEXE(t *testing.T) {
	// GAME.EXE 0051DA70 used a preloaded tile row and edge pool. Both
	// 00543C50 and 00422200 ran with their original allocation and release code.
	data, err := os.ReadFile("testdata/floor_brush_write_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name                 string
		XY                   [2]int32
		Brush, BrushAfter    *[8]int32
		Dims                 [2]byte
		Layer, Merge, Result int32
		Mode, VariantMode    uint32
		ForcedVariant        int32
		Before, After        originalFloorBrushCell
		Pool                 []int32
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 55 {
		t.Fatalf("original brush cases = %d, want 55", len(cases))
	}
	rows, freeRows := alloc.Make([]unsafe.Pointer(nil), worldTileCapacity)
	t.Cleanup(freeRows)
	row, freeRow := alloc.Make([]worldTileCell411160(nil), worldTileCapacity)
	t.Cleanup(freeRow)
	stock, err := os.ReadFile("../common/memmap/nox/blobdata/blob_587000.dat")
	if err != nil {
		t.Fatal(err)
	}
	const tableSize = 4 * mapgenFloorEdgeSelectorCount * mapgenFloorEdgeSelectorCount
	table := memmap.Slice(0x587000, mapgenFloorEdgeMergeOffset_5CC070)[:tableSize]
	oldTable := slices.Clone(table)
	t.Cleanup(func() { copy(table, oldTable) })
	copy(table, stock[mapgenFloorEdgeMergeOffset_5CC070:][:tableSize])
	mode := memmap.PtrUint32(mapgenTileStateBase, mapgenVariantModeOffset_97CB64)
	oldRows, oldBrushMode := worldOwnerStorage.floorTileRows_85B7C0, mapgenTileState_97CB60().BrushMode
	variant := memmap.PtrUint32(mapgenTileStateBase, 0x97CB68-mapgenTileStateBase)
	oldMode, oldVariant := *mode, *variant
	oldCacheValid, oldPool := floorCache.valid, floorEditorState.freeSubtiles_663EC8.Head
	t.Cleanup(func() {
		worldOwnerStorage.floorTileRows_85B7C0, mapgenTileState_97CB60().BrushMode = oldRows, oldBrushMode
		*mode, *variant = oldMode, oldVariant
		floorCache.valid, floorEditorState.freeSubtiles_663EC8.Head = oldCacheValid, oldPool
	})
	worldOwnerStorage.floorTileRows_85B7C0 = unsafe.Pointer(&rows[0])
	for _, sample := range cases {
		t.Run(sample.Name, func(t *testing.T) {
			for _, edge := range []uint32{9, 10} {
				definition := floorEdgeDefinitionAt_8623E0(edge)
				width, height := definition.VariantExtentX, definition.VariantExtentY
				t.Cleanup(func() { definition.VariantExtentX, definition.VariantExtentY = width, height })
				definition.VariantExtentX, definition.VariantExtentY = 3, 3
			}
			x, y := sample.XY[0], sample.XY[1]
			rows[x] = unsafe.Pointer(&row[0])
			t.Cleanup(func() { rows[x] = nil })
			cell := &row[y]
			before := sample.Before
			*cell = worldTileCell411160{
				LayerFlags: byte(before.Header), Reserved: byte(before.Header >> 8), ReservedWord: uint16(before.Header >> 16),
				Upper: floorTileFields{TileIndex: before.Upper[0], TileVariant: before.Upper[1], EdgeIndex: before.Upper[2], EdgeVariant: before.Upper[3]},
				Lower: floorTileFields{TileIndex: before.Lower[0], TileVariant: before.Lower[1], EdgeIndex: before.Lower[2], EdgeVariant: before.Lower[3]},
			}
			const adjacentMarker = 195
			row[y+1] = worldTileCell411160{LayerFlags: adjacentMarker, Upper: floorTileFields{TileIndex: -251}, Lower: floorTileFields{TileIndex: 73}}
			neighbor := row[y+1]
			nodes, freeNodes := alloc.Make([]tileListNativeNode411350(nil), 6)
			t.Cleanup(freeNodes)
			previousPool := floorEditorState.freeSubtiles_663EC8.Head
			t.Cleanup(func() { floorEditorState.freeSubtiles_663EC8.Head = previousPool })
			identities := make(map[*tileListNativeNode411350]int32, len(nodes))
			for i := range nodes {
				identities[&nodes[i]] = int32(i + 1)
			}
			loadEdges := func(link **tileListNativeNode411350, values [][5]int32) {
				for _, fields := range values {
					node := &nodes[fields[0]-1]
					node.TileIndex, node.TileVariant, node.EdgeIndex, node.EdgeVariant = fields[1], fields[2], fields[3], fields[4]
					*link, link = node, &node.Next
				}
			}
			loadEdges(&cell.UpperEdges, before.UpperEdges)
			loadEdges(&cell.LowerEdges, before.LowerEdges)
			nodes[4].Next = &nodes[5]
			floorEditorState.freeSubtiles_663EC8.Head = &nodes[4]

			var brush *mapgenFloorBrush
			if fields := sample.Brush; fields != nil {
				brush = &mapgenFloorBrush{tileID: uint32(fields[0]), tileVariant: uint32(fields[1]),
					anchorMode: uint32(fields[2]), anchorX: fields[3], anchorY: fields[4], anchorLayer: uint8(fields[5]),
					edgeID: uint32(fields[6]), edgeVariant: uint32(fields[7])}
				tile := &worldTileDefinitions411160()[brush.tileID]
				width, height := tile.VariantColumns, tile.VariantRows
				t.Cleanup(func() { tile.VariantColumns, tile.VariantRows = width, height })
				tile.VariantColumns, tile.VariantRows = sample.Dims[0], sample.Dims[1]
			}
			floorCache.valid = true
			mapgenTileState_97CB60().BrushMode, *mode = sample.Mode, sample.VariantMode
			*variant = uint32(sample.ForcedVariant)
			result := applyMapgenFloorBrush_51DA70(x, y, brush, sample.Layer, sample.Merge)
			if result != sample.Result {
				t.Errorf("result = %d, want %d", result, sample.Result)
			}
			if floorCache.valid != (sample.Result == 0) {
				t.Errorf("Go renderer floor cache valid = %v after result %d", floorCache.valid, result)
			}
			if row[y+1] != neighbor {
				t.Errorf("painting changed the adjacent cell: %+v", row[y+1])
			}
			if brush != nil {
				got := [8]int32{int32(brush.tileID), int32(brush.tileVariant), int32(brush.anchorMode), brush.anchorX, brush.anchorY,
					int32(brush.anchorLayer), int32(brush.edgeID), int32(brush.edgeVariant)}
				if got != *sample.BrushAfter {
					t.Errorf("brush fields = %v, want %v", got, *sample.BrushAfter)
				}
			}

			header := uint32(cell.LayerFlags) | uint32(cell.Reserved)<<8 | uint32(cell.ReservedWord)<<16
			upper := [4]int32{cell.Upper.TileIndex, cell.Upper.TileVariant, cell.Upper.EdgeIndex, cell.Upper.EdgeVariant}
			lower := [4]int32{cell.Lower.TileIndex, cell.Lower.TileVariant, cell.Lower.EdgeIndex, cell.Lower.EdgeVariant}
			want := sample.After
			if header != want.Header || upper != want.Upper || lower != want.Lower {
				t.Errorf("cell values = %08x %v %v, want %08x %v %v", header, upper, lower, want.Header, want.Upper, want.Lower)
			}
			readList := func(head *tileListNativeNode411350) [][5]int32 {
				var list [][5]int32
				for node := head; node != nil; node = node.Next {
					if len(list) == len(nodes) || identities[node] == 0 {
						t.Fatal("unexpected node in a floor tile list")
					}
					list = append(list, [5]int32{identities[node], node.TileIndex, node.TileVariant, node.EdgeIndex, node.EdgeVariant})
				}
				return list
			}
			if got := readList(cell.UpperEdges); !slices.Equal(got, want.UpperEdges) {
				t.Errorf("upper edge list = %v, want %v", got, want.UpperEdges)
			}
			if got := readList(cell.LowerEdges); !slices.Equal(got, want.LowerEdges) {
				t.Errorf("lower edge list = %v, want %v", got, want.LowerEdges)
			}
			var pool []int32
			for _, fields := range readList(floorEditorState.freeSubtiles_663EC8.Head) {
				pool = append(pool, fields[0])
			}
			if !slices.Equal(pool, sample.Pool) {
				t.Errorf("edge pool = %v, want %v", pool, sample.Pool)
			}
		})
	}
}
