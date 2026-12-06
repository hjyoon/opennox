package opennox

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/maps"

	"github.com/opennox/opennox/v1/legacy"
)

func writeCatalogTestMap(t *testing.T, mapName string, info *maps.MapInfo) {
	t.Helper()
	dir := datapath.Maps(mapName)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	file, err := os.Create(filepath.Join(dir, mapName+maps.Ext))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	writer, err := maps.NewWriter(file, maps.Header{})
	if err != nil {
		t.Fatal(err)
	}
	if err := writer.WriteSection(info); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestMapCatalogMatchesOriginalDirectoryRules(t *testing.T) {
	previousPath, previousSolo := datapath.Data(), allowSoloMapsInMultiplayer
	datapath.SetData(t.TempDir())
	t.Cleanup(func() {
		datapath.SetData(previousPath)
		allowSoloMapsInMultiplayer = previousSolo
	})

	info := &maps.MapInfo{Format: 2, Flags: 4, MinPlayers: 2, MaxPlayers: 8}
	for _, name := range []string{"warzone", "WIZARD", "console", "War01A", "wiZ02B", "con03a", "arena007", "9LettersX"} {
		writeCatalogTestMap(t, name, info)
	}
	// The scanner looks up the first eight bytes even if the longer directory
	// has no map of its own.
	if err := os.Mkdir(datapath.Maps("arena007-extra"), 0o700); err != nil {
		t.Fatal(err)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	for _, test := range []struct {
		name string
		solo bool
		want []string
	}{
		{name: "multiplayer", want: []string{"WIZARD", "arena007", "arena007", "console", "warzone"}},
		{name: "campaign override", solo: true, want: []string{"WIZARD", "War01A", "arena007", "arena007", "con03a", "console", "warzone", "wiZ02B"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Cleanup(legacy.FreeMapList_4D0970)
			allowSoloMapsInMultiplayer = test.solo
			if err := scanMapCatalog_4D07F0(log); err != nil {
				t.Fatal(err)
			}
			if got := legacy.ConsoleMapNames4D09B0(); !reflect.DeepEqual(got, test.want) {
				t.Fatalf("map catalog = %q, want %q", got, test.want)
			}
		})
	}
}

func TestMapCatalogSkipsInvalidMapInfo(t *testing.T) {
	previousPath := datapath.Data()
	datapath.SetData(t.TempDir())
	t.Cleanup(func() { datapath.SetData(previousPath) })
	t.Cleanup(legacy.FreeMapList_4D0970)

	dir := datapath.Maps("badmap")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "badmap.map"), []byte("invalid"), 0o600); err != nil {
		t.Fatal(err)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	if err := scanMapCatalog_4D07F0(log); err != nil {
		t.Fatal(err)
	}
	if got := legacy.ConsoleMapNames4D09B0(); len(got) != 0 {
		t.Fatalf("invalid map appeared in catalog: %q", got)
	}
}
