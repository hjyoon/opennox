package legacy

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

type mapgenInitialPrefabListCall struct {
	Record       int
	PlacedBefore uint32
}

type mapgenInitialPrefabListChange struct {
	Call, Record, Value int
	Field               string
}

type mapgenInitialPrefabListCase struct {
	Name                      string
	Head, FinalHead, FailCall int
	Links, FinalLinks         []int
	Required, FinalRequired   []uint32
	Placed, FinalPlaced       []uint32
	Changes                   []mapgenInitialPrefabListChange
	Calls                     []mapgenInitialPrefabListCall
	Accepted                  bool
}

func TestMapgenInitialPrefabListAgainstGameEXE(t *testing.T) {
	// GAME.EXE 00525D78 and 00525DAF start the required and optional passes
	// from the current theme head. It fetches the next record after placement.
	data, err := os.ReadFile("testdata/mapgen_prefab_initial_list_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []mapgenInitialPrefabListCase
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 11 {
		t.Fatalf("original placement cases=%d, want 11", len(cases))
	}
	InitBlobData()
	cursor := memmap.PtrUint32(0x5D4594, mapgenPrefabStartCursorOffset_833ACC)
	for _, sample := range cases {
		t.Run(sample.Name, func(t *testing.T) {
			oldNorth, oldCursor, oldCount := mapArchive.northPrefab, *cursor, legacyWords.mapgenPrefabStartCount_833AF8
			t.Cleanup(func() {
				mapArchive.northPrefab, *cursor, legacyWords.mapgenPrefabStartCount_833AF8 = oldNorth, oldCursor, oldCount
			})
			mapArchive.northPrefab = 101
			testMapgenInitialPrefabList(t, sample)
		})
	}
}

func testMapgenInitialPrefabList(t *testing.T, sample mapgenInitialPrefabListCase) {
	t.Helper()
	records := make([]mapgenThemePrefabRecord, len(sample.Required)+1)
	tokens := make([]uint32, len(records))
	byPointer := make(map[*mapgenThemePrefabRecord]int, len(records))
	byToken := map[uint32]int{0: 0}
	for i := 1; i < len(records); i++ {
		raw := unsafe.Pointer(&records[i])
		tokens[i] = registerMapgenPointer(raw)
		byPointer[&records[i]] = i
		byToken[tokens[i]] = i
		t.Cleanup(func() { forgetMapgenPointer(raw) })
	}
	resolveID := func(token uint32) int {
		index, found := byToken[token]
		if !found {
			t.Fatalf("unexpected prefab token %#x", token)
		}
		return index
	}
	for i := 1; i < len(records); i++ {
		records[i].required = sample.Required[i-1]
		records[i].placed = sample.Placed[i-1]
		records[i].next = tokens[sample.Links[i-1]]
	}
	theme := mapgenPrefabTheme{prefabHead: tokens[sample.Head]}
	var calls []mapgenInitialPrefabListCall
	accepted := legacyMapgenLayout.initialPrefabs(&theme, nil, func(prefab *mapgenThemePrefabRecord) bool {
		calls = append(calls, mapgenInitialPrefabListCall{Record: byPointer[prefab], PlacedBefore: prefab.placed})
		for _, change := range sample.Changes {
			if change.Call != len(calls) {
				continue
			}
			switch change.Field {
			case "head":
				theme.prefabHead = tokens[change.Value]
			case "next":
				records[change.Record].next = tokens[change.Value]
			case "required":
				records[change.Record].required = uint32(change.Value)
			default:
				t.Fatalf("unknown change field %q", change.Field)
			}
		}
		return len(calls) != sample.FailCall
	})
	if accepted != sample.Accepted || !slices.Equal(calls, sample.Calls) {
		t.Errorf("accepted=%t calls=%v, want %t and %v", accepted, calls, sample.Accepted, sample.Calls)
	}
	if head := resolveID(theme.prefabHead); head != sample.FinalHead {
		t.Errorf("final head=%d, want %d", head, sample.FinalHead)
	}
	for i := 1; i < len(records); i++ {
		record := &records[i]
		next := resolveID(record.next)
		if next != sample.FinalLinks[i-1] || record.required != sample.FinalRequired[i-1] || record.placed != sample.FinalPlaced[i-1] {
			t.Errorf("record %d next=%d required=%d placed=%d, want %d, %d, %d",
				i, next, record.required, record.placed,
				sample.FinalLinks[i-1], sample.FinalRequired[i-1], sample.FinalPlaced[i-1])
		}
	}
}
