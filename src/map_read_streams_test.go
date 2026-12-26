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

func TestMapReadsPreserveTheCallersStream(t *testing.T) {
	const sectionName = "MapReadLifetimeProbe"
	const metadataName = "probe"
	const objectMarker = 0x42
	var (
		previousData, previousFile = datapath.Data(), cryptfile.Global()
		flags, crc                 = noxflags.GetGame(), currentMapCRC_409B00()
		mapName                    = legacy.CurrentMapFilename_409B30()
		lastName                   = append([]byte(nil), lastLoadedServerMapName_74831C()...)
		metadata                   = legacy.CurrentMapMetadata_974880()
		oldMetadata                = *metadata
		wallOrigin                 = memmap.PtrT[[2]uint32](0x5D4594, 0x689020-0x5D4594)
		oldOrigin                  = *wallOrigin
	)
	t.Cleanup(func() {
		datapath.SetData(previousData)
		cryptfile.SetGlobal(previousFile)
		noxflags.ResetGame()
		noxflags.SetGame(flags)
		setCurrentMapCRC_409B10(crc)
		legacy.SetCurrentMapFilename_409D70(mapName)
		copy(lastLoadedServerMapName_74831C(), lastName)
		*metadata, *wallOrigin = oldMetadata, oldOrigin
		delete(mapSectionByName, sectionName)
	})
	dir := t.TempDir()
	datapath.SetData(dir)
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameMapEditor)
	legacy.SetCurrentMapFilename_409D70(metadataName + ".map")
	writeCatalogTestMap(t, metadataName, &maps.MapInfo{Format: 3, Flags: 4})
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	writeMap := func(name string, marker byte) string {
		t.Helper()
		path := filepath.Join(dir, name)
		file, err := cryptfile.OpenFile(path, cryptfile.WriteOnly, crypt.MapKey)
		must(err)
		defer file.Close()
		for _, word := range []uint32{maps.MagicOld, 0, 0} {
			must(file.WriteU32(word))
		}
		must(file.WriteU8(byte(len(sectionName) + 1)))
		_, err = file.Write(append([]byte(sectionName), 0))
		must(err)
		must(file.BeginSection_426C90())
		must(file.WriteU8(marker))
		must(file.EndSection_426D40())
		must(file.WriteU8(0))
		must(file.Close())
		return path
	}
	valid, invalid := writeMap("good.map", objectMarker), writeMap("bad.map", 0)
	s := NewServer(nil, nil, strman.New())
	t.Cleanup(s.Close)
	sectionErr := errors.New("invalid probe section")
	for _, reader := range []struct {
		name string
		read func(string) error
	}{
		{"client", (&Client{}).readClientMapSections_4AC432},
		{"server", func(path string) error { return s.loadServerMapFile_4CF5F0(path, false) }},
	} {
		t.Run(reader.name, func(t *testing.T) {
			for _, tc := range []struct {
				name, path string
				want       error
				opens      bool
			}{
				{"read", valid, nil, true},
				{"section error", invalid, sectionErr, true},
				{"missing", filepath.Join(dir, "missing.map"), os.ErrNotExist, false},
			} {
				t.Run(tc.name, func(t *testing.T) {
					caller := openPlainMapTestFile(t, []byte{0x13, 0x24})
					cryptfile.SetGlobal(caller)
					t.Cleanup(func() { cryptfile.SetGlobal(previousFile) })
					if _, err := caller.ReadU8(); err != nil {
						t.Fatal(err)
					}
					var opened *cryptfile.CryptFile
					mapSectionByName[sectionName] = &mapSection{
						Name: sectionName,
						Transfer: func(file *cryptfile.CryptFile, _ *ntype.MapRegionCorners) error {
							opened = file
							if err := readNamedMapMetadata_4CFE10(metadataName); err != nil {
								return err
							}
							if file.File == nil || cryptfile.Global() != caller {
								t.Fatal("a metadata probe displaced a reader's file")
							}
							value, err := file.ReadU8()
							if err == nil && value != objectMarker {
								return sectionErr
							}
							return err
						},
					}
					if err := reader.read(tc.path); !errors.Is(err, tc.want) {
						t.Fatalf("read error = %v, want %v", err, tc.want)
					}
					if tc.opens != (opened != nil) || opened != nil && opened.File != nil {
						t.Fatal("map reader did not release its own file")
					}
					if cryptfile.Global() != caller || caller.File == nil {
						t.Fatal("map reader displaced the caller's file")
					}
					if got, err := caller.ReadU8(); got != 0x24 || err != nil {
						t.Fatalf("caller's remaining byte = %#x, %v", got, err)
					}
				})
			}
		})
	}
}

func TestLegacyMapMetadataReplacesTheActiveStream(t *testing.T) {
	previousData, previousFile := datapath.Data(), cryptfile.Global()
	metadata := legacy.CurrentMapMetadata_974880()
	oldMetadata := *metadata
	t.Cleanup(func() {
		datapath.SetData(previousData)
		cryptfile.SetGlobal(previousFile)
		*metadata = oldMetadata
	})
	datapath.SetData(t.TempDir())
	writeCatalogTestMap(t, "present", &maps.MapInfo{Format: 3, Flags: 4})
	for _, tc := range []struct {
		name string
		want error
	}{{"present", nil}, {"missing", os.ErrNotExist}} {
		t.Run(tc.name, func(t *testing.T) {
			caller := openPlainMapTestFile(t, []byte{1})
			cryptfile.SetGlobal(caller)
			t.Cleanup(func() { cryptfile.SetGlobal(previousFile) })
			before := *metadata
			if err := legacy.ReadNamedMapMetadata_4CFE10(tc.name, metadata, true); !errors.Is(err, tc.want) {
				t.Fatalf("metadata read = %v, want %v", err, tc.want)
			}
			if caller.File != nil || cryptfile.Global() != nil {
				t.Fatal("legacy metadata read did not close the active file")
			}
			if tc.want == nil && metadata.ModeFlags() != 4 || tc.want != nil && *metadata != before {
				t.Fatal("legacy probe changed the active MapInfo unexpectedly")
			}
		})
	}
}
