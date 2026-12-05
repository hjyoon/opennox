package opennox

import (
	"errors"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy"
)

func TestMapSection426EA0RootBinding(t *testing.T) {
	if legacy.ReadMapSection_426EA0 == nil {
		t.Fatal("legacy map section callback is not bound")
	}
	if ok, err := legacy.ReadMapSection_426EA0(nil, "__missing_section__"); ok || err != nil {
		t.Fatalf("unknown section = %v, %v; want false, nil", ok, err)
	}
	var context byte = 0x5a
	seen := false
	section := mapSection{Name: "__map_section_426ea0_probe__"}
	section.Transfer = func(_ *cryptfile.CryptFile, region unsafe.Pointer) error {
		seen = true
		if region != unsafe.Pointer(&context) || *(*byte)(region) != 0x5a {
			t.Fatalf("section context = %p; want %p", region, &context)
		}
		return nil
	}
	mapSectionByName[section.Name] = &section
	defer delete(mapSectionByName, section.Name)
	if ok, err := legacy.ReadMapSection_426EA0(unsafe.Pointer(&context), section.Name); !ok || err != nil || !seen {
		t.Fatalf("known section = %v, %v, seen=%v; want true, nil, true", ok, err, seen)
	}
	if ok, err := legacy.ReadMapSection_426EA0(nil, "__MAP_SECTION_426EA0_PROBE__"); ok || err != nil {
		t.Fatalf("case-changed section = %v, %v; want false, nil", ok, err)
	}
}

func TestMapSection426EA0FailureClosesActiveStream(t *testing.T) {
	const sectionName = "SectionWithTransferError"
	transferErr := errors.New("fixture transfer failure")
	mapSectionByName[sectionName] = &mapSection{
		Name: sectionName,
		Transfer: func(*cryptfile.CryptFile, unsafe.Pointer) error {
			return transferErr
		},
	}
	t.Cleanup(func() { delete(mapSectionByName, sectionName) })
	oldFile := cryptfile.Global()
	t.Cleanup(func() { cryptfile.SetGlobal(oldFile) })
	mapFile := openPlainMapTestFile(t, nil)
	cryptfile.SetGlobal(mapFile)

	if handled, err := legacy.ReadMapSection_426EA0(nil, "sectionwithtransfererror"); handled || err != nil {
		t.Fatalf("case-changed lookup returned %v, %v", handled, err)
	}
	if cryptfile.Global() != mapFile || mapFile.File == nil {
		t.Fatal("an unknown section closed the map stream")
	}
	if handled, err := legacy.ReadMapSection_426EA0(nil, sectionName); handled || !errors.Is(err, transferErr) {
		t.Fatalf("failed transfer returned %v, %v", handled, err)
	}
	if cryptfile.Global() != nil || mapFile.File != nil {
		t.Fatal("a failed section transfer left the map stream open")
	}
}

func TestReadMapSectionNameUsesLengthAndCString(t *testing.T) {
	for _, test := range []struct {
		name      string
		encoded   []byte
		wantName  string
		wantEnd   bool
		wantError bool
	}{
		{name: "terminator", encoded: []byte{0}, wantEnd: true},
		{name: "end of file", wantError: true},
		{name: "stored name", encoded: []byte{5, 'A', 0, 'B', 'C', 0}, wantName: "A"},
		{name: "nonzero length and empty name", encoded: []byte{2, 0, 0}},
		{name: "truncated name", encoded: []byte{5, 'A', 0}, wantError: true},
		{name: "missing name after the length", encoded: []byte{1}, wantError: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			mapFile := openPlainMapTestFile(t, test.encoded)
			name, end, err := readMapSectionName_4CFD18(mapFile)
			if name != test.wantName || end != test.wantEnd || (err != nil) != test.wantError {
				t.Errorf("section name = %q, end = %t, error = %v", name, end, err)
			}
		})
	}
}
