package opennox

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/maps"
	"github.com/opennox/libs/strman"
	"github.com/opennox/noxcrypt"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy"
)

func TestServerMapLoadStateBelongsToTheLoadingWorld(t *testing.T) {
	const sectionName = "MapLoadStateProbe"
	const badMarker = 3
	oldData, oldServer, oldFlags := datapath.Data(), noxServer, noxflags.GetGame()
	oldCRC, oldName := currentMapCRC_409B00(), append([]byte(nil), lastLoadedServerMapName_74831C()...)
	metadata := legacy.CurrentMapMetadata_974880()
	origin := memmap.PtrT[[2]uint32](0x5D4594, 0x689020-0x5D4594)
	oldMetadata, oldOrigin := *metadata, *origin
	t.Cleanup(func() {
		datapath.SetData(oldData)
		noxServer = oldServer
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
		setCurrentMapCRC_409B10(oldCRC)
		copy(lastLoadedServerMapName_74831C(), oldName)
		*metadata, *origin = oldMetadata, oldOrigin
		delete(mapSectionByName, sectionName)
	})
	dir := t.TempDir()
	datapath.SetData(dir)
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameMapEditor)
	sectionErr := errors.New("invalid map section probe")
	mapSectionByName[sectionName] = &mapSection{
		Name: sectionName,
		Transfer: func(file *cryptfile.CryptFile, _ *ntype.MapRegionCorners) error {
			marker, err := file.ReadU8()
			if err == nil && marker == badMarker {
				return sectionErr
			}
			return err
		},
	}
	writeMap := func(name string, marker byte, magic uint32) (string, uint32) {
		t.Helper()
		path := filepath.Join(dir, name+".map")
		file, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()
		writer, err := maps.NewWriter(file, maps.Header{Magic: magic})
		if err != nil {
			t.Fatal(err)
		}
		if err := writer.WriteRawSection(maps.RawSection{Name: sectionName, Data: []byte{marker}}); err != nil {
			t.Fatal(err)
		}
		if err := writer.Close(); err != nil {
			t.Fatal(err)
		}
		reader, err := cryptfile.OpenFile(path, cryptfile.ReadOnly, crypt.MapKey)
		if err != nil {
			t.Fatal(err)
		}
		defer reader.Close()
		crc, err := readMapHeaderCRC_4AC458(reader)
		if err != nil {
			t.Fatal(err)
		}
		return path, crc
	}
	activeMap, activeCRC := writeMap("active", 1, maps.Magic)
	ownerMap, ownerCRC := writeMap("owner", 2, maps.Magic)
	badMap, badCRC := writeMap("bad", badMarker, maps.Magic)
	oldMap, zeroCRC := writeMap("old", 4, maps.MagicOld)
	if activeCRC == 0 || ownerCRC == activeCRC || badCRC == activeCRC || zeroCRC != 0 {
		t.Fatalf("unexpected fixture CRCs: %#x %#x %#x %#x", activeCRC, ownerCRC, badCRC, zeroCRC)
	}
	active, owner := NewServer(nil, nil, strman.New()), NewServer(nil, nil, strman.New())
	t.Cleanup(active.Close)
	t.Cleanup(owner.Close)
	noxServer = active
	load := func(world *Server, path string, wantErr error) {
		t.Helper()
		if err := world.loadServerMapFile_4CF5F0(path, false); !errors.Is(err, wantErr) {
			t.Fatalf("load %q: %v, want %v", path, err, wantErr)
		}
	}
	checkReturn := func(world *Server, want string) {
		t.Helper()
		if got, err := world.resolveRequestedServerMap_4CF617("#ReTuRn"); err != nil || got != want {
			t.Errorf("#return = %q, %v, want %q", got, err, want)
		}
	}
	checkActiveCRC := func(want uint32) {
		t.Helper()
		if got := currentMapCRC_409B00(); got != want {
			t.Errorf("active map CRC = %#x, want %#x", got, want)
		}
	}
	checkOwnerCRC := func(want uint32) {
		t.Helper()
		if got := owner.publishedMapCRC_409B00(); got != want {
			t.Errorf("owner's map CRC = %#x, want %#x", got, want)
		}
	}
	load(active, activeMap, nil)
	checkReturn(active, activeMap)
	checkActiveCRC(activeCRC)
	checkReturn(owner, "")
	checkOwnerCRC(0)
	load(owner, ownerMap, nil)
	checkReturn(owner, ownerMap)
	checkOwnerCRC(ownerCRC)
	checkReturn(active, activeMap)
	checkActiveCRC(activeCRC)
	load(owner, badMap, sectionErr)
	checkReturn(owner, ownerMap)
	checkOwnerCRC(badCRC)
	checkActiveCRC(activeCRC)
	load(owner, "#ReTuRn", nil)
	checkReturn(owner, ownerMap)
	checkOwnerCRC(ownerCRC)
	load(owner, oldMap, nil)
	checkReturn(owner, oldMap)
	checkOwnerCRC(0)
	checkActiveCRC(activeCRC)

	// The active game's legacy CRC is published after the header with the
	// original timing. A failed section keeps the previous #return target.
	load(active, badMap, sectionErr)
	checkReturn(active, activeMap)
	checkActiveCRC(badCRC)
	load(active, oldMap, nil)
	checkReturn(active, oldMap)
	checkActiveCRC(0)
}
