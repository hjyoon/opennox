package legacy

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/opennox/libs/common"
	"github.com/opennox/libs/datapath"
	crypt "github.com/opennox/noxcrypt"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/cryptfile"
)

func TestCountCampaignSaveFilesWithGaps4DC550(t *testing.T) {
	setSaveScanDataRoot(t)
	for _, step := range []struct {
		name string
		want int
	}{
		{"SAVE0007", 1}, {"SAVE0013", 2}, {"AUTOSAVE", 3}, {"SAVE0001", 4},
		{"SAVE0000", 4}, {"SAVE0014", 4},
	} {
		dir := datapath.Save(step.name)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, common.PlayerFile), nil, 0o600); err != nil {
			t.Fatal(err)
		}
		if got := CountCampaignSaveFiles_4DC550(); got != step.want {
			t.Errorf("after adding %s: got %d saves, want %d", step.name, got, step.want)
		}
	}
}

func TestCountCampaignSaveFilesIgnoresBlockedSlotPaths4DC550(t *testing.T) {
	for _, slot := range []string{common.SaveAuto, "SAVE0001", "SAVE0013"} {
		t.Run(slot, func(t *testing.T) {
			setSaveScanDataRoot(t)
			if err := os.Mkdir(datapath.Save(), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(datapath.Save(), slot), nil, 0o600); err != nil {
				t.Fatal(err)
			}
			if got := CountCampaignSaveFiles_4DC550(); got != 0 {
				t.Fatalf("count with %s blocked by a file = %d, want 0", slot, got)
			}
		})
	}
}

func TestSavedCharacterPathsRetainsMixedCaseSaves(t *testing.T) {
	setSaveScanDataRoot(t)
	initCharacterSaveScanHeaders(t)
	dir := datapath.Save()
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "folder.PLR"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, flags := range map[string]uint32{
		".both.PLR": 6, "online.PLr": 2, "quest.plr": 4, "ignore.plr.bak": 6,
	} {
		writePlayerScanHeader(t, filepath.Join(dir, name), flags)
	}
	paths := SavedCharacterPaths()
	for i, path := range paths {
		paths[i] = filepath.Base(path)
	}
	slices.Sort(paths)
	if want := []string{".both.PLR", "online.PLr", "quest.plr"}; !slices.Equal(paths, want) {
		t.Fatalf("picker paths = %q, want %q", paths, want)
	}
	if got := CountMultiplayerCharacterFiles_4DC630(); got != 2 {
		t.Fatalf("multiplayer count = %d, want 2", got)
	}
	if got := CountQuestCharacterFiles_4DC7D0(); got != 2 {
		t.Fatalf("Quest count = %d, want 2", got)
	}
}

func TestCharacterSaveCountSkipsFailedPreview(t *testing.T) {
	setSaveScanDataRoot(t)
	initCharacterSaveScanHeaders(t)
	dir := datapath.Save()
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	writePlayerScanHeader(t, filepath.Join(dir, "a.plr"), 6)
	if err := os.WriteFile(filepath.Join(dir, "z.plr"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if got := CountMultiplayerCharacterFiles_4DC630(); got != 1 {
		t.Fatalf("multiplayer count = %d, want 1", got)
	}
	if got := CountQuestCharacterFiles_4DC7D0(); got != 1 {
		t.Fatalf("Quest count = %d, want 1", got)
	}
}

func TestQuestSaveSearchReturnsToDataRoot(t *testing.T) {
	root := setSaveScanDataRoot(t)
	t.Chdir(t.TempDir())
	if got := CountQuestCharacterFiles_4DC7D0(); got != 0 {
		t.Fatalf("empty Quest count = %d", got)
	}
	if info, err := os.Stat(datapath.Save()); err != nil || !info.IsDir() {
		t.Fatalf("expected a save directory: %v, %v", info, err)
	}
	actual, err := os.Stat(".")
	if err != nil {
		t.Fatal(err)
	}
	expected, err := os.Stat(root)
	if err != nil || !os.SameFile(actual, expected) {
		t.Fatalf("expected the search to return to %s, got %v", root, err)
	}
}

func setSaveScanDataRoot(t *testing.T) string {
	t.Helper()
	old := datapath.Data()
	root := t.TempDir()
	t.Chdir(root)
	datapath.SetData(root)
	t.Cleanup(func() { datapath.SetData(old) })
	return root
}

func initCharacterSaveScanHeaders(t *testing.T) {
	t.Helper()
	// Initialize the two table-presence words checked by the header reader.
	first := memmap.PtrUint32(0x587000, 55936)
	next := memmap.PtrUint32(0x587000, 55948)
	oldFirst, oldNext := *first, *next
	*first, *next = 1, 1
	t.Cleanup(func() { *first, *next = oldFirst, oldNext })
	oldFlags := noxflags.GetGame()
	noxflags.ResetGame()
	t.Cleanup(func() {
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
	})
}

func writePlayerScanHeader(t *testing.T, path string, flags uint32) {
	t.Helper()
	f, err := cryptfile.OpenFile(path, cryptfile.WriteOnly, crypt.SaveKey)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := f.WriteU32(1); err != nil {
		t.Fatal(err)
	}
	f.SectionStart()
	var header [49]byte
	binary.LittleEndian.PutUint16(header[:2], 10)
	binary.LittleEndian.PutUint32(header[2:6], flags)
	if _, err := f.Write(header[:]); err != nil {
		t.Fatal(err)
	}
	f.SectionEnd()
	if err := f.WriteU32(0); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}
