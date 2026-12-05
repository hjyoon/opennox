package opennox

import (
	"os"
	"path/filepath"
	"testing"
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/cnxz"
)

func TestServerMapArchivePathForDottedDirectory(t *testing.T) {
	for _, test := range []struct {
		name         string
		withSibling  bool
		wantContents string
	}{
		{name: "original first dot path", wantContents: "legacy archive"},
		{name: "OpenNox sibling archive", withSibling: true, wantContents: "sibling archive"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			if err := os.Mkdir("Episode.v2", 0755); err != nil {
				t.Fatal(err)
			}
			writeArchive := func(archivePath, contents string) {
				t.Helper()
				compressed, err := cnxz.Encode([]byte(contents))
				if err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(archivePath, compressed, 0600); err != nil {
					t.Fatal(err)
				}
			}
			writeArchive("Episode.nxz", "legacy archive")
			if test.withSibling {
				writeArchive(filepath.Join("Episode.v2", "Stage.nxz"), "sibling archive")
			}
			mapPath := serverMapPath_4CF6D4(`Episode.v2\Stage.map`)
			if err := ensureServerMapFile_4CF77C(mapPath); err != nil {
				t.Fatal(err)
			}
			got, err := os.ReadFile(mapPath)
			if err != nil || string(got) != test.wantContents {
				t.Fatalf("extracted contents = %q, %v, want %q", got, err, test.wantContents)
			}
		})
	}
}

func TestMapModeFlagsUsePE32WidthAndFallbackOrder(t *testing.T) {
	const modeField = legacy.MapMetadataModeFlagsFieldOffset_4CFFA4 / 4
	for _, test := range []struct {
		mapModes  uint32
		gameModes noxflags.GameFlag
		preferred noxflags.GameFlag
	}{
		{0x80000020, noxflags.GameModeChat | noxflags.GameModeElimination, noxflags.GameModeElimination},
		{0x00000069, noxflags.GameModeCoopTeam | noxflags.GameModeCTF | noxflags.GameModeFlagBall | noxflags.GameModeElimination, noxflags.GameModeElimination},
		{0x00000007, noxflags.GameModeCoopTeam | noxflags.GameModeQuest | noxflags.GameModeArena, noxflags.GameModeArena},
		{0x00000001, noxflags.GameModeCoopTeam, noxflags.GameModeChat},
	} {
		var metadata [modeField + 1]uint32
		metadata[modeField] = test.mapModes
		if got := mapMetadataGameFlags_4CFFA0(unsafe.Pointer(&metadata[0])); got != test.gameModes {
			t.Errorf("metadata flags %#08x became %#x, want %#x", test.mapModes, got, test.gameModes)
		}
		if got := mapTypeFlagsToGameFlags_4CFF50(int(test.mapModes)); got != test.gameModes {
			t.Errorf("map flags %#08x became %#x, want %#x", test.mapModes, got, test.gameModes)
		}
		if got := preferredMapGameMode_4CFC90(mapModeFlags(test.mapModes)); got != test.preferred {
			t.Errorf("preferred mode for %#08x = %#x, want %#x", test.mapModes, got, test.preferred)
		}
	}
}
