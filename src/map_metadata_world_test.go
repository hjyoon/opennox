package opennox

import (
	"io"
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
	"github.com/opennox/opennox/v1/server"
)

func TestMapMetadataReadAndSaveUseTheOwningWorld(t *testing.T) {
	previousData, previousServer, previousFlags := datapath.Data(), noxServer, noxflags.GetGame()
	activeRecord := legacy.CurrentMapMetadata_974880()
	previousMetadata, previousSections := *activeRecord, mapSectionTransfers_598218
	origin := memmap.PtrT[[2]uint32](0x5D4594, 0x689020-0x5D4594)
	previousOrigin := *origin
	t.Cleanup(func() {
		datapath.SetData(previousData)
		noxServer = previousServer
		noxflags.ResetGame()
		noxflags.SetGame(previousFlags)
		*activeRecord, *origin, mapSectionTransfers_598218 = previousMetadata, previousOrigin, previousSections
	})
	datapath.SetData(t.TempDir())
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameMapEditor)

	fixtures := []struct {
		name  string
		world *Server
		info  maps.MapInfo
	}{
		{"active", nil, maps.MapInfo{Format: 3, Summary: "Active", Flags: uint32(mapModeQuest), QuestIntro: "Before", QuestGraphics: "Live"}},
		{"owner", nil, maps.MapInfo{Format: 3, Summary: "Owner", Flags: uint32(mapModeArena), QuestIntro: "OwnerIntro", QuestGraphics: "OwnerArt"}},
		{"other", nil, maps.MapInfo{Format: 3, Summary: "Other", Flags: uint32(mapModeFlagBall), QuestIntro: "OtherIntro", QuestGraphics: "OtherArt"}},
	}
	for i := range fixtures {
		entry := &fixtures[i]
		entry.world = &Server{Server: server.New(nil, nil, strman.New())}
		t.Cleanup(entry.world.Server.Close)
		writeCatalogTestMap(t, entry.name, &entry.info)
	}
	noxServer = fixtures[0].world
	read := func(world *Server, path string) {
		t.Helper()
		file, err := cryptfile.OpenFile(path, cryptfile.ReadOnly, crypt.MapKey)
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()
		if _, err := readMapHeaderCRC_4AC458(file); err != nil {
			t.Fatal(err)
		}
		if err := world.readServerMapSections_4CFCE0(file); err != nil {
			t.Fatal(err)
		}
	}
	read(fixtures[0].world, datapath.Maps("active", "active.map"))
	activeMetadata := *activeRecord
	if activeMetadata.ModeFlags() != uint32(mapModeQuest) {
		t.Fatal("the active server's MapInfo did not reach the legacy record")
	}
	read(fixtures[1].world, datapath.Maps("owner", "owner.map"))
	joiningClient := &Client{srv: fixtures[2].world}
	if err := joiningClient.readClientMapSections_4AC432(datapath.Maps("other", "other.map")); err != nil {
		t.Fatal(err)
	}
	if *activeRecord != activeMetadata {
		t.Error("another world's MapInfo replaced the active map")
	}

	mapSectionTransfers_598218 = []mapSection{*mapSectionByName["MapInfo"]}
	dir := t.TempDir()
	for _, entry := range fixtures {
		t.Run(entry.name, func(t *testing.T) {
			path := filepath.Join(dir, entry.name+".map")
			if !legacy.SaveMapFileInWorld_51E010(entry.world.Server, path, 0) {
				t.Fatal("save map")
			}
			file, err := cryptfile.OpenFile(path, cryptfile.ReadOnly, crypt.MapKey)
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
			header, err := readMapSectionHeader_4CFD0C(file)
			if err != nil || header.name != "MapInfo" || header.payloadSize > 2048 {
				t.Fatalf("map section = %+v, %v", header, err)
			}
			payload := make([]byte, header.payloadSize)
			if _, err := io.ReadFull(file, payload); err != nil {
				t.Fatal(err)
			}
			var saved maps.MapInfo
			if err := saved.UnmarshalBinary(payload); err != nil {
				t.Fatal(err)
			}
			if saved.Summary != entry.info.Summary || saved.Flags != entry.info.Flags ||
				saved.QuestIntro != entry.info.QuestIntro || saved.QuestGraphics != entry.info.QuestGraphics {
				t.Errorf("saved MapInfo = %q, mode %#x, Quest names %q/%q", saved.Summary, saved.Flags, saved.QuestIntro, saved.QuestGraphics)
			}
		})
	}
}
