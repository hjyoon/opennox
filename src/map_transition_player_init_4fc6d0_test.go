package opennox

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/server"
)

func TestMapTransitionPlayerInitTemporaryFile_4FC6D0(t *testing.T) {
	root := t.TempDir()
	r := new(Server).mapTransitionPlayerRuntime()
	path := r.FormatTempSavePath(root)
	if path != filepath.Join(root, "save", "_temp_.dat") {
		t.Fatalf("temporary Quest save = %q", path)
	}
	if err := os.Mkdir(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(filepath.Dir(path), "Player.plr")
	for _, name := range []string{path, other} {
		if err := os.WriteFile(name, []byte("test"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	r.DeleteTempFile(path)
	r.DeleteTempFile(path)
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("temporary file after deletion: %v", err)
	}
	if b, err := os.ReadFile(other); err != nil || string(b) != "test" {
		t.Fatalf("neighboring save changed: %q %v", b, err)
	}
}

func TestMapTransitionPlayerInitRoot4FC6D0BindsExactStateAndUnitGates(t *testing.T) {
	for _, tc := range []struct {
		name       string
		initState  int32
		entryState int32
	}{
		{name: "both states zero"},
		{name: "map-init exact one without a unit", initState: 1},
		{name: "entry exact one without a unit", initState: 2, entryState: 1},
		{name: "noncanonical states", initState: -1, entryState: 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			base := server.NewHigh(nil, nil, strman.New())
			t.Cleanup(base.Close)
			base.SetMapInitState4FC570(tc.initState)
			base.SetMapEntryState4FC580(tc.entryState)

			s := &Server{Server: base}
			s.mapTransitionPlayerInit4FC6D0()
		})
	}
}
