package legacy

import (
	"encoding/json"
	"os"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
)

func TestMapgenThemeAmbientAgainstGameEXE(t *testing.T) {
	// GAME.EXE 0051E349 read the sections with controlled token values.
	raw, err := os.ReadFile("testdata/mapgen_theme_ambient_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var samples []struct {
		Name     string
		Tokens   []string
		Accepted bool
		Color    [3]uint32
		Reads    int
	}
	if err := json.Unmarshal(raw, &samples); err != nil {
		t.Fatal(err)
	}
	if len(samples) != 6 {
		t.Fatalf("original ambient cases = %d, want 6", len(samples))
	}

	InitBlobData()
	handles.Init()
	t.Cleanup(handles.Release)
	line := memmap.PtrUint32(0x5D4594, 0x833A74-0x5D4594)
	savedLine := *line
	scratch := unsafe.Slice(mapgenTokenScratch(), 256)
	savedScratch := append([]byte(nil), scratch...)
	t.Cleanup(func() {
		*line = savedLine
		copy(scratch, savedScratch)
	})

	for _, sample := range samples {
		t.Run(sample.Name, func(t *testing.T) {
			file := openMapgenThemeTestTokens(t, sample.Tokens)
			var words [mapgenThemeWordCount]legacyInt32
			for i := range words {
				words[i] = legacyInt32(0x91000000 + uint32(i))
			}
			expected := words
			for i, value := range sample.Color {
				expected[0x218/4+i] = legacyInt32(value)
			}
			*line = 0
			if got := mapgenReadThemeSections((*mapgenThemeRecord)(unsafe.Pointer(&words[0])), file); got != sample.Accepted {
				t.Errorf("accepted input = %t, want %t", got, sample.Accepted)
			}
			if got, want := *line, uint32(min(sample.Reads, len(sample.Tokens))); got != want {
				t.Errorf("consumed %d token lines, want %d", got, want)
			}
			for i, want := range expected {
				if got := words[i]; got != want {
					t.Errorf("theme word at +0x%02x = %08x, want %08x", 4*i, uint32(got), uint32(want))
				}
			}
		})
	}
}
