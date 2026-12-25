package legacy

import (
	"encoding/json"
	"os"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

func TestMapWallOriginAgainstGameEXE(t *testing.T) {
	runMapWallOriginOriginalCases(t, func(source *mapWallGridOriginPE32) *mapWallGridOriginPE32 {
		setMapWallOrigin_426A80(source)
		return mapWallGridOrigin_426A70()
	})
}

func runMapWallOriginOriginalCases(t *testing.T, set func(*mapWallGridOriginPE32) *mapWallGridOriginPE32) {
	t.Helper()
	data, err := os.ReadFile("testdata/map_wall_origin_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name          string
		SourceIndex   *int
		Before, After [4]uint32
		Input         [2]uint32
		Getter        uint32
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 4 {
		t.Fatalf("wall origin capture has %d cases, want 4", len(cases))
	}
	storage := memmap.PtrT[[4]uint32](0x5D4594, mapWallOriginXOffset_689020-4)
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			prior := *storage
			t.Cleanup(func() { *storage = prior })
			*storage = tc.Before
			source := &mapWallGridOriginPE32{Column: tc.Input[0], Row: tc.Input[1]}
			if tc.SourceIndex != nil {
				source = (*mapWallGridOriginPE32)(unsafe.Pointer(&storage[*tc.SourceIndex]))
			}
			address := set(source)
			if tc.Getter != 0x689020 || unsafe.Pointer(address) != unsafe.Pointer(&storage[1]) {
				t.Errorf("wall origin getter = %p, want mapped address %p", address, &storage[1])
			}
			if *storage != tc.After {
				t.Errorf("wall origin and adjacent words = %#08x, want %#08x", *storage, tc.After)
			}
		})
	}
}
