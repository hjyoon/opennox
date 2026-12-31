package opennox

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/opennox/libs/common"
	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/ifs"

	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestCoopSaveDirectories4DB1D0(t *testing.T) {
	previousData := datapath.Data()
	t.Cleanup(func() { datapath.SetData(previousData) })
	s := &Server{Server: new(server.Server)}
	legacy.SelectMapFilenameInWorld_409D70(s.Server, "War01A.map")
	if got := s.getServerMap(); got != "War01A" {
		t.Fatalf("selected map = %q, want War01A", got)
	}
	t.Run("new and existing directories", func(t *testing.T) {
		datapath.SetData(t.TempDir())
		for range 2 {
			if !s.prepareCoopSaveDirectories_4DB1D0() {
				t.Fatal("directory setup failed")
			}
			if info, err := ifs.Stat(datapath.Save(common.SaveTmp, "War01A")); err != nil || !info.IsDir() {
				t.Fatalf("missing map directory: %v", err)
			}
		}
	})
	t.Run("missing data root", func(t *testing.T) {
		datapath.SetData(filepath.Join(t.TempDir(), "absent"))
		if s.prepareCoopSaveDirectories_4DB1D0() {
			t.Fatal("missing root accepted")
		}
	})
	for _, name := range []string{"save root", "temporary slot"} {
		t.Run("file blocks "+name, func(t *testing.T) {
			datapath.SetData(t.TempDir())
			blocker := datapath.Save()
			if name == "temporary slot" {
				if err := ifs.Mkdir(blocker); err != nil {
					t.Fatal(err)
				}
				blocker = datapath.Save(common.SaveTmp)
			}
			if err := os.WriteFile(blocker, []byte("keep"), 0600); err != nil {
				t.Fatal(err)
			}
			if s.prepareCoopSaveDirectories_4DB1D0() {
				t.Fatal("accepted a non-directory parent")
			}
			if data, err := os.ReadFile(blocker); err != nil || string(data) != "keep" {
				t.Fatalf("blocking file changed: %q, %v", data, err)
			}
		})
	}
}

func TestCopySaveSlot4DC100(t *testing.T) {
	previousData := datapath.Data()
	datapath.SetData(t.TempDir())
	t.Cleanup(func() { datapath.SetData(previousData) })
	saveRoot := datapath.Data("Save")
	if err := os.Mkdir(saveRoot, 0755); err != nil {
		t.Fatal(err)
	}

	write := func(t *testing.T, path, content string) {
		t.Helper()
		path = ifs.Normalize(path)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	requireContents := func(t *testing.T, path, want string) {
		t.Helper()
		got, err := os.ReadFile(ifs.Normalize(path))
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != want {
			t.Errorf("%s = %q, want %q", path, got, want)
		}
	}
	requireCleanStaging := func(t *testing.T) {
		t.Helper()
		entries, err := os.ReadDir(saveRoot)
		if err != nil {
			t.Fatal(err)
		}
		for _, entry := range entries {
			if strings.HasPrefix(entry.Name(), ".opennox-save-") {
				t.Errorf("save staging directory remains: %s", entry.Name())
			}
		}
	}

	player := datapath.Save("campaign", common.PlayerFile)
	mapFile := datapath.Save("campaign", "war01a", "war01a.map")
	write(t, player, "initial player")
	write(t, mapFile, "initial map")

	t.Run("missing source preserves slot", func(t *testing.T) {
		err := copySaveSlot_4DC100("missing", "campaign")
		if !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("copy from missing slot = %v", err)
		}
		requireContents(t, player, "initial player")
		requireContents(t, mapFile, "initial map")
		requireCleanStaging(t)
	})
	t.Run("failed child copy preserves slot", func(t *testing.T) {
		broken := datapath.Save("broken", "z.map")
		write(t, datapath.Save("broken", common.PlayerFile), "partial copy")
		if err := os.Symlink("missing.map", ifs.Normalize(broken)); err != nil {
			t.Skipf("cannot create dangling symlink: %v", err)
		}
		err := copySaveSlot_4DC100("broken", "campaign")
		if !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("copy with missing file = %v", err)
		}
		requireContents(t, player, "initial player")
		requireContents(t, mapFile, "initial map")
		requireCleanStaging(t)
	})
	t.Run("complete copy replaces slot", func(t *testing.T) {
		sourcePlayer := datapath.Save("working", common.PlayerFile)
		sourceMap := datapath.Save("working", "war02a", "war02a.map")
		write(t, sourcePlayer, "new player\x00\xff")
		write(t, sourceMap, "new map\x00\xff")
		if err := copySaveSlot_4DC100("working", "campaign"); err != nil {
			t.Fatal(err)
		}
		requireContents(t, player, "new player\x00\xff")
		requireContents(t, datapath.Save("campaign", "war02a", "war02a.map"), "new map\x00\xff")
		requireContents(t, sourcePlayer, "new player\x00\xff")
		if _, err := ifs.Stat(mapFile); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("stale map stat = %v", err)
		}
		requireCleanStaging(t)
	})
	t.Run("creates a new slot", func(t *testing.T) {
		if err := copySaveSlot_4DC100("working", "new-slot"); err != nil {
			t.Fatal(err)
		}
		requireContents(t, datapath.Save("new-slot", common.PlayerFile), "new player\x00\xff")
		requireCleanStaging(t)
	})
}

func TestDeleteCoopSaveSlotMatchesOriginalScope4DBE10(t *testing.T) {
	previousData := datapath.Data()
	datapath.SetData(t.TempDir())
	t.Cleanup(func() { datapath.SetData(previousData) })

	t.Run("ordinary campaign slot is removed", func(t *testing.T) {
		slot := datapath.Save("ordinary")
		for _, name := range []string{"Player.plr", "war01a/war01a.map", "war01a/war01a.nxz"} {
			file := filepath.Join(slot, filepath.FromSlash(name))
			if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(file, []byte(name), 0600); err != nil {
				t.Fatal(err)
			}
		}
		if err := deleteCoopSaveSlot_4DBE10("ordinary", true); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(slot); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("ordinary slot remains: %v", err)
		}
	})
	t.Run("top level extras and nested directories survive", func(t *testing.T) {
		slot := datapath.Save("mixed")
		for _, name := range []string{"PLAYER.PLR", "notes.txt", "war02a/old.map", "war02a/nested/copy.map", "war01a/war01a.map"} {
			file := filepath.Join(slot, filepath.FromSlash(name))
			if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(file, []byte(name), 0600); err != nil {
				t.Fatal(err)
			}
		}
		// The root directory stays nonempty, just as with RemoveDirectoryA.
		_ = deleteCoopSaveSlot_4DBE10("mixed", true)
		for _, name := range []string{"PLAYER.PLR", "war02a/old.map", "war01a"} {
			if _, err := os.Stat(filepath.Join(slot, filepath.FromSlash(name))); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("%s was not removed: %v", name, err)
			}
		}
		for _, name := range []string{"notes.txt", "war02a/nested/copy.map"} {
			got, err := os.ReadFile(filepath.Join(slot, filepath.FromSlash(name)))
			if err != nil || string(got) != name {
				t.Errorf("%s = %q, %v", name, got, err)
			}
		}
	})
	t.Run("legacy cleanup can keep the slot directory", func(t *testing.T) {
		slot := datapath.Save("working")
		if err := os.MkdirAll(slot, 0755); err != nil {
			t.Fatal(err)
		}
		playerFile := filepath.Join(slot, common.PlayerFile)
		if err := os.WriteFile(playerFile, []byte("previous player"), 0600); err != nil {
			t.Fatal(err)
		}
		if err := legacy.Nox_savegame_rm("working", false); err != nil {
			t.Fatal(err)
		}
		if dir, err := os.Stat(slot); err != nil || !dir.IsDir() {
			t.Fatalf("slot was removed: %v", err)
		}
		if _, err := os.Stat(playerFile); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("Player.plr was not removed: %v", err)
		}
	})
}
