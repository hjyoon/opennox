package opennox

import (
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/maps"
	"github.com/opennox/libs/strman"
	"github.com/opennox/noxcrypt"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy"
)

func TestMapIntroEditorUsesTheOpenedMap(t *testing.T) {
	previousData, previousServer, previousFlags := datapath.Data(), noxServer, noxflags.GetGame()
	previousName, previousSections := legacy.CurrentMapFilename_409B30(), mapSectionTransfers_598218
	origin := memmap.PtrT[[2]uint32](0x5D4594, 0x689020-0x5D4594)
	previousOrigin := *origin
	t.Cleanup(func() {
		datapath.SetData(previousData)
		noxServer = previousServer
		noxflags.ResetGame()
		noxflags.SetGame(previousFlags)
		legacy.SetCurrentMapFilename_409D70(previousName)
		*origin, mapSectionTransfers_598218 = previousOrigin, previousSections
	})
	datapath.SetData(t.TempDir())
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameMapEditor)
	legacy.SetCurrentMapFilename_409D70("active.map")

	newWorld := func() *Server {
		world := NewServer(nil, nil, strman.New())
		t.Cleanup(world.Close)
		return world
	}
	noxServer = newWorld()
	host, guest := newWorld(), newWorld()
	client := &Client{srv: guest}
	writeMap := func(path, intro string) {
		t.Helper()
		file, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()
		writer, err := maps.NewWriter(file, maps.Header{})
		if err != nil {
			t.Fatal(err)
		}
		if err := writer.WriteSection(&maps.MapIntro{Data: intro}); err != nil {
			t.Fatal(err)
		}
		if err := writer.Close(); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"active", "owner", "guest"} {
		dir := datapath.Maps(name)
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name+".txt"), []byte("before "+name), 0o600); err != nil {
			t.Fatal(err)
		}
		writeMap(filepath.Join(dir, name+".map"), "intro for "+name)
	}
	readServer := func(path string) error {
		file, err := cryptfile.OpenFile(path, cryptfile.ReadOnly, crypt.MapKey)
		if err != nil {
			return err
		}
		defer file.Close()
		if _, err := readMapHeaderCRC_4AC458(file); err != nil {
			return err
		}
		return host.readServerMapSections_4CFCE0(file)
	}
	for _, reader := range []struct {
		name, want string
		world      *Server
		read       func(string) error
	}{
		{"owner", "intro for owner", host, readServer},
		{"guest", "intro for guest", guest, client.readClientMapSections_4AC432},
	} {
		t.Run(reader.name, func(t *testing.T) {
			path := datapath.Maps(reader.name, reader.name+".map")
			if err := reader.read(path); err != nil {
				t.Fatal(err)
			}
			if got, err := os.ReadFile(datapath.Maps(reader.name, reader.name+".txt")); err != nil || string(got) != reader.want {
				t.Fatalf("sidecar = %q, %v, want %q", got, err, reader.want)
			}
			badPath := filepath.Join(t.TempDir(), "missing-sidecar-dir.map")
			writeMap(badPath, "no sidecar directory")
			if err := reader.read(badPath); err == nil {
				t.Fatal("read succeeded despite the missing sidecar directory")
			}
			if got := reader.world.Map.SourceFilename; got != filepath.Base(path) {
				t.Errorf("source after a failed read = %q, want %q", got, filepath.Base(path))
			}

			mapSectionTransfers_598218 = []mapSection{*mapSectionByName["MapIntro"]}
			savedPath := filepath.Join(t.TempDir(), "export.map")
			if !legacy.SaveMapFileInWorld_51E010(reader.world.Server, savedPath, 0) {
				t.Fatal("save map")
			}
			file, err := cryptfile.OpenFile(savedPath, cryptfile.ReadOnly, crypt.MapKey)
			if err != nil {
				t.Fatal(err)
			}
			defer file.Close()
			if _, err := readMapHeaderCRC_4AC458(file); err != nil {
				t.Fatal(err)
			}
			if _, err := readMapWallGridOrigin_4CFCEE(file); err != nil {
				t.Fatal(err)
			}
			section, err := readMapSectionHeader_4CFD0C(file)
			if err != nil || section.name != "MapIntro" || section.payloadSize != uint32(6+len(reader.want)) {
				t.Fatalf("map section = %+v, %v", section, err)
			}
			payload := make([]byte, section.payloadSize)
			if _, err := io.ReadFull(file, payload); err != nil {
				t.Fatal(err)
			}
			var saved maps.MapIntro
			if err := saved.UnmarshalBinary(payload); err != nil || saved.Data != reader.want {
				t.Errorf("saved MapIntro = %q, %v, want %q", saved.Data, err, reader.want)
			}
		})
	}
	if got, err := os.ReadFile(datapath.Maps("active", "active.txt")); err != nil || string(got) != "before active" {
		t.Errorf("active sidecar = %q, %v", got, err)
	}
}
