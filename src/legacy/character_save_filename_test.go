package legacy

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"unicode/utf16"
)

func TestCharacterSaveFilenameSlots4A7971(t *testing.T) {
	dir := t.TempDir()
	var name [25]uint16
	copy(name[:], utf16.Encode([]rune("Alice")))
	for slot := range 100 {
		if slot < 3 || slot == 99 {
			want := fmt.Sprintf("A%02d.plr", slot)
			if got := findAvailableCharacterSaveSlot_4A7971(dir, name); got != want {
				t.Fatalf("slot %d = %q, want %q", slot, got, want)
			}
		}
		if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("a%02d.PLR", slot)), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if got := findAvailableCharacterSaveSlot_4A7971(dir, name); got != "" {
		t.Fatalf("full filename series returned %q", got)
	}
}

func TestCharacterSaveFilenameMatchesOlderGoSpelling(t *testing.T) {
	dir := t.TempDir()
	// The original narrow field starts with C3 A9, which an older Go build used as UTF-8.
	name := [25]uint16{0xA9C3}
	oldPath := filepath.Join(dir, "é00.plr")
	if err := os.WriteFile(oldPath, []byte("older character"), 0o600); err != nil {
		t.Fatal(err)
	}
	prefix, err := decodeCharacterSavePrefix(characterSaveRawPrefix(name), name[:3])
	if err != nil {
		t.Fatal(err)
	}
	if got, want := findAvailableCharacterSaveSlot_4A7971(dir, name), prefix+"01.plr"; got != want {
		t.Fatalf("next filename = %q, want %q", got, want)
	}
}

func TestCharacterSaveFilenameDecodesKoreanAndKeepsItInSaveDirectory(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(t.TempDir())
	for _, tc := range []struct {
		name, want string
	}{
		{name: "용사님", want: "㈕Ю万00.plr"},
		{name: "한글", want: "~5cd500.plr"},
	} {
		var name [25]uint16
		copy(name[:], utf16.Encode([]rune(tc.name)))
		filename := findAvailableCharacterSaveSlot_4A7971(dir, name)
		if tc.name == "한글" || runtime.GOOS != "windows" {
			if filename != tc.want {
				t.Fatalf("filename for %q = %q, want %q", tc.name, filename, tc.want)
			}
		}
		path := filepath.Join(dir, filename)
		if err := os.WriteFile(path, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		if !slices.Contains(savedCharacterPaths(dir), path) {
			t.Fatalf("filename %q missing from the character picker", filename)
		}
	}
}

func TestSavedCharacterPathsKeepsUnicodeAndSkipsDirectories(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(t.TempDir())
	path := filepath.Join(dir, "용사🍃.PLR")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "directory.plr"), 0o700); err != nil {
		t.Fatal(err)
	}
	if got := savedCharacterPaths(dir); !slices.Equal(got, []string{path}) {
		t.Fatalf("saved characters = %q, want %q", got, path)
	}
}
