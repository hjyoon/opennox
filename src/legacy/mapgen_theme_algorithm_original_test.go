package legacy

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
)

func TestMapgenThemeAlgorithmAgainstGameEXE(t *testing.T) {
	// GAME.EXE 0051EBB0 consumed controlled tokens through 0051E540.
	// The default words come from 0051E260 before the theme file opens.
	raw, err := os.ReadFile("testdata/mapgen_theme_algorithm_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var reference struct {
		Defaults [19]uint32
		Cases    []struct {
			Name   string
			Tokens []string
			Reads  int
			Result int32
			Words  [22]uint32
		}
	}
	if err := json.Unmarshal(raw, &reference); err != nil {
		t.Fatal(err)
	}
	if len(reference.Cases) != 11 {
		t.Fatalf("original algorithm cases = %d, want 11", len(reference.Cases))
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

	t.Run("defaults", func(t *testing.T) {
		t.Chdir(t.TempDir())
		*line = 23
		var record [mapgenThemeWordCount + 2]legacyInt32
		for index := range record {
			record[index] = -1
		}
		name := []byte("missing-algorithm-test-theme\x00")
		t.Cleanup(func() { forgetMapgenPointer(unsafe.Pointer(&record[1])) })
		before := time.Now().Unix()
		if got := mapgenReadTheme((*mapgenThemeRecord)(unsafe.Pointer(&record[1])), &name[0]); got != 0 {
			t.Fatalf("missing theme returned %d, want 0", got)
		}
		after := time.Now().Unix()
		if got := uint32(record[20]); got < uint32(before) || got > uint32(after) {
			t.Errorf("default seed = %d, want time between %d and %d", got, before, after)
		}
		want := [mapgenThemeWordCount]uint32{19: uint32(record[20])}
		copy(want[:], reference.Defaults[:])
		for i, word := range want {
			if actual := uint32(record[i+1]); actual != word {
				t.Errorf("default word at +0x%02x = %08x, want %08x", 4*i, actual, word)
			}
		}
		if record[0] != -1 || record[len(record)-1] != -1 || *line != 0 {
			t.Errorf("theme initialization changed a boundary word or failed to reset the line number")
		}
	})

	for _, sample := range reference.Cases {
		t.Run(sample.Name, func(t *testing.T) {
			file := openMapgenThemeTestTokens(t, sample.Tokens)
			var words [22]uint32
			for i := range words {
				words[i] = 0x92000000 + uint32(i)
			}
			*line = 0
			theme := (*mapgenThemeAlgorithm)(unsafe.Pointer(&words[0]))
			if got := mapgenReadAlgorithm(theme, file); got != sample.Result {
				t.Errorf("algorithm returned %d, want %d", got, sample.Result)
			}
			if got, want := *line, uint32(min(sample.Reads, len(sample.Tokens))); got != want {
				t.Errorf("consumed %d token lines, want %d", got, want)
			}
			for i, want := range sample.Words {
				if got := words[i]; got != want {
					t.Errorf("algorithm word at +0x%02x = %08x, want %08x", 4*i, got, want)
				}
			}
		})
	}
}

func openMapgenThemeTestTokens(t *testing.T, tokens []string) unsafe.Pointer {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.thm")
	if err := os.WriteFile(path, []byte(strings.Join(tokens, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	file := binfileOpen408CC0(path, 0)
	if file == nil {
		t.Fatal("failed to open theme test data")
	}
	t.Cleanup(func() { closeNativeFileHandle(file) })
	return file
}
