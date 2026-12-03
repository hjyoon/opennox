package opennox

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConfigGameDataPath(t *testing.T) {
	root := t.TempDir()
	configDir := filepath.Join(root, "settings")
	configFile := filepath.Join(configDir, "opennox.yml")
	cwd := filepath.Join(root, "launch")
	configData := filepath.Join(configDir, "Nox")
	legacyData := filepath.Join(cwd, "Nox")
	siblingData := filepath.Join(root, "settings-backup")
	for _, dir := range []string{configData, legacyData, siblingData} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{"gamedata.bin", "modifier.bin", "monster.bin", "thing.bin"} {
			if err := os.WriteFile(filepath.Join(dir, name), nil, 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
	t.Chdir(cwd)
	if got := resolveGameDataPath(configFile, "Nox"); got != configData {
		t.Fatalf("config-relative game.data resolved to %q, want %q", got, configData)
	}
	if got := resolveGameDataPath(configFile, legacyData); got != legacyData {
		t.Fatalf("absolute game.data resolved to %q, want %q", got, legacyData)
	}
	if got := gameDataPathForConfig(configFile, siblingData); got != siblingData {
		t.Fatalf("directory outside the config directory was shortened to %q", got)
	}
	saved := gameDataPathForConfig(configFile, configData)
	if saved != "Nox" || resolveGameDataPath(configFile, saved) != configData {
		t.Fatalf("config-relative game.data did not round-trip: %q", saved)
	}
	if err := os.Rename(configData, filepath.Join(configDir, "Renamed")); err != nil {
		t.Fatal(err)
	}
	// The old working-directory layout remains usable when only it has the data.
	got, err := filepath.EvalSymlinks(resolveGameDataPath(configFile, "Nox"))
	if err != nil {
		t.Fatal(err)
	}
	want, err := filepath.EvalSymlinks(legacyData)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("legacy working-directory game.data resolved to %q, want %q", got, want)
	}
}
