//go:build !windows

package legacy

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
)

func TestCharacterSaveFilenameWindowsCodePageExtensions(t *testing.T) {
	for _, tc := range []struct {
		raw, want string
		korean    bool
	}{
		{raw: "\x81\x8d\x8f\x90\x9d", want: "\u0081\u008d\u008f\u0090\u009d"},
		{raw: "\x80\xc9\xa1\xc9\xfe\xff", want: "\u0080\ue000\ue05d\uf8f7", korean: true},
		{raw: "\xfe\xa1\xfe\xfeA", want: "\ue05e\ue0bbA", korean: true},
	} {
		var name []uint16
		if tc.korean {
			name = []uint16{'한'}
		}
		if got, err := decodeCharacterSavePrefix(tc.raw, name); err != nil || got != tc.want {
			t.Errorf("decode %x = %q, %v, want %q", tc.raw, got, err, tc.want)
		}
	}
}

func TestCharacterSaveFilenameUsesOnlyNameUnitsInThePrefix(t *testing.T) {
	name := [25]uint16{'É', '용', '사'}
	if got := findAvailableCharacterSaveSlot_4A7971(t.TempDir(), name); got != "É00.plr" {
		t.Fatalf("filename = %q, want É00.plr", got)
	}
}

func TestCharacterSaveFilenameKeepsEarlierRawLinuxSave(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Linux accepts the earlier byte sequence as a filename")
	}
	dir := t.TempDir()
	name := [25]uint16{'용', '사', '님'}
	old := filepath.Join(dir, characterSaveRawPrefix(name)+"00.plr")
	if err := os.WriteFile(old, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if got := findAvailableCharacterSaveSlot_4A7971(dir, name); got != "㈕Ю万01.plr" {
		t.Fatalf("next filename = %q, want ㈕Ю万01.plr", got)
	}
	if !slices.Contains(savedCharacterPaths(dir), old) {
		t.Fatal("earlier raw filename is missing from the character picker")
	}
}
