package legacy

import (
	"encoding/binary"
	"encoding/json"
	"os"
	"testing"

	"github.com/opennox/opennox/v1/common/memmap"
)

func TestMapgenFloorSelectionAgainstGameEXE(t *testing.T) {
	// The fixture runs the original floor and edge selectors with a PE32
	// table, original C-locale comparisons, and the same starting state.
	data, err := os.ReadFile("testdata/floor_selection_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name, Entry   string
		Input         json.RawMessage
		NoneExtent    [2]byte
		Count         int32
		Before, After [6]int32
		Result, Fault *int32
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 155 {
		t.Fatalf("original floor selectors cases = %d, want 155", len(cases))
	}
	selected := memmap.PtrUint32(mapgenTileStateBase, mapgenSelectedTileOffset_97CB60)
	mode := memmap.PtrUint32(mapgenTileStateBase, mapgenVariantModeOffset_97CB64)
	variant := memmap.PtrUint32(mapgenTileStateBase, 0x97CB68-mapgenTileStateBase)
	edgeCount := thingEdgeCountCell411850()
	noneExtent := memmap.Slice(0x85B3FC, mapgenNoneTileExtentOffset_866ED8)[:2]
	getSelection := func() [6]int32 {
		return [6]int32{
			int32(*selected), int32(*mode), int32(*variant),
			int32(floorEditorState.edgeSelectionActive_8341F0), int32(mapgenTileState_97CB60().edgeTile), int32(mapgenTileState_97CB60().edgeVariation),
		}
	}
	setSelection := func(state [6]int32) {
		*selected, *mode = uint32(state[0]), uint32(state[1])
		*variant = uint32(state[2])
		floorEditorState.edgeSelectionActive_8341F0 = uint32(state[3])
		mapgenTileState_97CB60().edgeTile, mapgenTileState_97CB60().edgeVariation = uint32(state[4]), uint32(state[5])
	}
	previousDefinitions, previousCount, previousSelection := floorTileStorage.Definitions, *edgeCount, getSelection()
	previousNoneExtent := [2]byte(noneExtent)
	t.Cleanup(func() {
		floorTileStorage.Definitions, *edgeCount = previousDefinitions, previousCount
		setSelection(previousSelection)
		copy(noneExtent, previousNoneExtent[:])
	})
	clear(floorTileStorage.Definitions[:])
	for _, entry := range []struct {
		index         int
		name          string
		width, height byte
	}{
		{0, "Basalt", 3, 4}, {1, "Sand", 2, 3}, {7, "basALT", 5, 6}, {9, "NONE", 1, 1},
		{11, "Gr\xc9y", 1, 2}, {175, "BASALT", 1, 1},
	} {
		definition := &floorTileStorage.Definitions[entry.index]
		copy(definition.NameBuf[:], entry.name)
		definition.VariantColumns, definition.VariantRows = entry.width, entry.height
	}
	for index, entry := range []struct {
		name         string
		variantCount uint16
	}{{"First", 0}, {"Bend", 1}, {"Bend", 3}, {"Line", 300}, {"NONE", 5}, {"Gr\xc9y", 8}} {
		definition := floorEdgeDefinitionAt_8623E0(uint32(index))
		previous := *definition
		t.Cleanup(func() { *definition = previous })
		clear(definition.Name[:])
		copy(definition.Name[:], entry.name)
		binary.LittleEndian.PutUint16(definition.VariantCount[:], entry.variantCount)
	}
	for _, sample := range cases {
		t.Run(sample.Name, func(t *testing.T) {
			setSelection(sample.Before)
			*edgeCount = uint32(sample.Count)
			copy(noneExtent, sample.NoneExtent[:])
			result, panicked := runOriginalFloorSelector(t, sample.Entry, sample.Input)
			want := sample.After
			if sample.Fault != nil {
				if sample.Entry == "tile-name" {
					// OpenNox rejects a null tile name and clears the selection.
					want[0] = 0
					if panicked || result != 0 || getSelection() != want {
						t.Fatalf("null tile name returned %d, panicked=%t, state=%v, want failure and %v", result, panicked, getSelection(), want)
					}
					return
				}
				if !panicked || getSelection() != want {
					t.Fatalf("original call faulted after setting %v, got state=%v and panicked=%t", want, getSelection(), panicked)
				}
				return
			}
			if panicked || result != *sample.Result || getSelection() != want {
				t.Errorf("return/state = %d/%v, panicked=%t, want %d/%v", result, getSelection(), panicked, *sample.Result, want)
			}
		})
	}
}

func runOriginalFloorSelector(t *testing.T, entry string, input json.RawMessage) (result int32, panicked bool) {
	t.Helper()
	defer func() { panicked = recover() != nil }()
	switch entry {
	case "tile-name", "edge-name", "find-edge":
		var raw []byte
		if err := json.Unmarshal(input, &raw); err != nil {
			t.Fatal(err)
		}
		var name *byte
		if raw != nil {
			raw = append(raw, 0)
			name = &raw[0]
		}
		switch entry {
		case "tile-name":
			return selectMapgenTileByName_51D4D0(name), false
		case "edge-name":
			return selectMapgenFloorEdgeByName_544020(name, nil), false
		default:
			return findMapgenFloorEdge_543FB0(name, nil), false
		}
	}
	var number int32
	if err := json.Unmarshal(input, &number); err != nil {
		t.Fatal(err)
	}
	switch entry {
	case "tile-number":
		return selectMapgenTile_51D540(number), false
	case "tile-mode":
		return setMapgenVariantMode_51D5C0(number), false
	case "tile-variant":
		return selectMapgenTileVariant_51D570(number), false
	case "edge-number":
		return selectMapgenFloorEdge_544070(number, nil), false
	case "edge-variant":
		return selectMapgenFloorEdgeVariant_5440A0(number, nil), false
	default:
		t.Fatalf("unknown floor selector %q", entry)
		return 0, false
	}
}
