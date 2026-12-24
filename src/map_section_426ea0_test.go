package opennox

import (
	"encoding/binary"
	"errors"
	"io"
	"path/filepath"
	"testing"

	"github.com/opennox/libs/maps"
	"github.com/opennox/noxcrypt"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestMapSection426EA0RootBinding(t *testing.T) {
	if legacy.ReadMapSection_426EA0 == nil {
		t.Fatal("legacy map section callback is not bound")
	}
	if ok, err := legacy.ReadMapSection_426EA0(nil, "__missing_section__"); ok || err != nil {
		t.Fatalf("unknown section = %v, %v; want false, nil", ok, err)
	}
	context := ntype.MapRegionCorners{North: ntype.Point32{X: 0x5a}}
	seen := false
	section := mapSection{Name: "__map_section_426ea0_probe__"}
	section.Transfer = func(_ *cryptfile.CryptFile, region *ntype.MapRegionCorners) error {
		seen = true
		if region != &context || region.North.X != 0x5a {
			t.Fatalf("section context = %p; want %p", region, &context)
		}
		return nil
	}
	mapSectionByName[section.Name] = &section
	defer delete(mapSectionByName, section.Name)
	if ok, err := legacy.ReadMapSection_426EA0(&context, section.Name); !ok || err != nil || !seen {
		t.Fatalf("known section = %v, %v, seen=%v; want true, nil, true", ok, err, seen)
	}
	if ok, err := legacy.ReadMapSection_426EA0(nil, "__MAP_SECTION_426EA0_PROBE__"); ok || err != nil {
		t.Fatalf("case-changed section = %v, %v; want false, nil", ok, err)
	}
}

func TestMapSection426EA0FailureClosesActiveStream(t *testing.T) {
	const sectionName = "SectionWithTransferError"
	transferErr := errors.New("fixture transfer failure")
	mapSectionByName[sectionName] = &mapSection{
		Name: sectionName,
		Transfer: func(*cryptfile.CryptFile, *ntype.MapRegionCorners) error {
			return transferErr
		},
	}
	t.Cleanup(func() { delete(mapSectionByName, sectionName) })
	oldFile := cryptfile.Global()
	t.Cleanup(func() { cryptfile.SetGlobal(oldFile) })
	mapFile := openPlainMapTestFile(t, nil)
	cryptfile.SetGlobal(mapFile)

	if handled, err := legacy.ReadMapSection_426EA0(nil, "sectionwithtransfererror"); handled || err != nil {
		t.Fatalf("case-changed lookup returned %v, %v", handled, err)
	}
	if cryptfile.Global() != mapFile || mapFile.File == nil {
		t.Fatal("an unknown section closed the map stream")
	}
	if handled, err := legacy.ReadMapSection_426EA0(nil, sectionName); handled || !errors.Is(err, transferErr) {
		t.Fatalf("failed transfer returned %v, %v", handled, err)
	}
	if cryptfile.Global() != nil || mapFile.File != nil {
		t.Fatal("a failed section transfer left the map stream open")
	}
}

func TestReadMapSectionNameUsesLengthAndCString(t *testing.T) {
	for _, test := range []struct {
		name      string
		encoded   []byte
		wantName  string
		wantEnd   bool
		wantError bool
	}{
		{name: "terminator", encoded: []byte{0}, wantEnd: true},
		{name: "end of file", wantError: true},
		{name: "stored name", encoded: []byte{5, 'A', 0, 'B', 'C', 0}, wantName: "A"},
		{name: "nonzero length and empty name", encoded: []byte{2, 0, 0}},
		{name: "truncated name", encoded: []byte{5, 'A', 0}, wantError: true},
		{name: "missing name after the length", encoded: []byte{1}, wantError: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			mapFile := openPlainMapTestFile(t, test.encoded)
			name, end, err := readMapSectionName_4CFD18(mapFile)
			if name != test.wantName || end != test.wantEnd || (err != nil) != test.wantError {
				t.Errorf("section name = %q, end = %t, error = %v", name, end, err)
			}
		})
	}
}

func TestMapReaderRejectsTruncatedSectionLength(t *testing.T) {
	if noxflags.HasGame(noxflags.GameHost) {
		noxflags.UnsetGame(noxflags.GameHost)
		t.Cleanup(func() { noxflags.SetGame(noxflags.GameHost) })
	}
	previousStream := cryptfile.Global()
	cryptfile.SetGlobal(nil)
	t.Cleanup(func() { cryptfile.SetGlobal(previousStream) })

	const sectionName = "TruncatedHeaderProbe"
	path := filepath.Join(t.TempDir(), "short-section.map")
	file, err := cryptfile.OpenFile(path, cryptfile.WriteOnly, crypt.MapKey)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = file.Close() })
	header := binary.LittleEndian.AppendUint32(nil, maps.MagicOld)
	header = append(header, make([]byte, 8)...)
	header = append(header, byte(len(sectionName)+1))
	header = append(header, sectionName...)
	if _, err := file.Write(append(header, 0)); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}

	transferred := false
	mapSectionByName[sectionName] = &mapSection{
		Name: sectionName,
		Transfer: func(*cryptfile.CryptFile, *ntype.MapRegionCorners) error {
			transferred = true
			return nil
		},
	}
	t.Cleanup(func() { delete(mapSectionByName, sectionName) })
	t.Run("server", func(t *testing.T) {
		input, err := cryptfile.OpenFile(path, cryptfile.ReadOnly, crypt.MapKey)
		if err != nil {
			t.Fatal(err)
		}
		defer input.Close()
		if _, err := readMapHeaderCRC_4AC458(input); err != nil {
			t.Fatal(err)
		}
		srv := &Server{Server: &server.Server{}}
		err = srv.readServerMapSections_4CFCE0(input)
		if !errors.Is(err, io.ErrUnexpectedEOF) || transferred || input.File != nil {
			t.Fatalf("read = %v, transferred = %t, stream closed = %t", err, transferred, input.File == nil)
		}
	})
	t.Run("client", func(t *testing.T) {
		transferred = false
		c := &Client{}
		err := c.readClientMapSections_4AC432(path)
		if !errors.Is(err, io.ErrUnexpectedEOF) || transferred || cryptfile.Global() != nil {
			t.Fatalf("read = %v, transferred = %t, stream closed = %t", err, transferred, cryptfile.Global() == nil)
		}
	})
}

func TestVersionOnlyFloorMapKeepsFollowingSection(t *testing.T) {
	if noxflags.HasGame(noxflags.GameHost) {
		noxflags.UnsetGame(noxflags.GameHost)
		t.Cleanup(func() { noxflags.SetGame(noxflags.GameHost) })
	}
	previousStream := cryptfile.Global()
	t.Cleanup(func() { cryptfile.SetGlobal(previousStream) })

	const nextSectionName = "FloorMapBoundaryProbe"
	const nextValue = 0x1234face
	for _, scenario := range []struct {
		name    string
		payload []byte
		wantErr bool
	}{
		{"compact version only", []byte{4, 0}, false},
		{"dense version only", []byte{3, 0}, false},
		{"unsupported version", []byte{5, 0}, true},
		{"partial grid header", []byte{4, 0, 0x42}, true},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			loadedNext := 0
			mapSectionByName[nextSectionName] = &mapSection{
				Name: nextSectionName,
				Transfer: func(file *cryptfile.CryptFile, _ *ntype.MapRegionCorners) error {
					value, err := file.ReadU32()
					if err != nil || value != nextValue {
						t.Fatalf("following section payload = %#x, %v", value, err)
					}
					loadedNext++
					return nil
				},
			}
			t.Cleanup(func() { delete(mapSectionByName, nextSectionName) })

			path := filepath.Join(t.TempDir(), "floor.map")
			writeFile, err := cryptfile.OpenFile(path, cryptfile.WriteOnly, crypt.MapKey)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = writeFile.Close() })
			mustWrite := func(err error) {
				t.Helper()
				if err != nil {
					t.Fatal(err)
				}
			}
			mustWrite(writeFile.WriteU32(maps.Magic))
			writeFile.Flush()
			mustWrite(writeFile.WriteU32(0))
			mustWrite(writeFile.WriteU32(0))
			writeSection := func(name string, payload []byte) {
				t.Helper()
				mustWrite(writeFile.WriteU8(byte(len(name) + 1)))
				_, err := writeFile.Write(append([]byte(name), 0))
				mustWrite(err)
				writeFile.SectionStart()
				_, err = writeFile.Write(payload)
				mustWrite(err)
				writeFile.SectionEnd()
			}
			writeSection("FloorMap", scenario.payload)
			writeSection(nextSectionName, binary.LittleEndian.AppendUint32(nil, nextValue))
			mustWrite(writeFile.WriteU8(0))
			mustWrite(writeFile.Close())

			t.Run("server", func(t *testing.T) {
				file, err := cryptfile.OpenFile(path, cryptfile.ReadOnly, crypt.MapKey)
				if err != nil {
					t.Fatal(err)
				}
				defer file.Close()
				if _, err := readMapHeaderCRC_4AC458(file); err != nil {
					t.Fatal(err)
				}
				loadedNext = 0
				srv := &Server{Server: &server.Server{}}
				err = srv.readServerMapSections_4CFCE0(file)
				if (err != nil) != scenario.wantErr || loadedNext != int(bool2int(!scenario.wantErr)) {
					t.Fatalf("read result: %v, next sections loaded: %d", err, loadedNext)
				}
			})
			t.Run("independent client", func(t *testing.T) {
				loadedNext = 0
				c := &Client{}
				err := c.readClientMapSections_4AC432(path)
				if (err != nil) != scenario.wantErr || loadedNext != int(bool2int(!scenario.wantErr)) {
					t.Fatalf("read result: %v, next sections loaded: %d", err, loadedNext)
				}
			})
		})
	}
}

func TestMapSectionWriterReportsLengthPatchFailure(t *testing.T) {
	file, err := cryptfile.OpenFile(filepath.Join(t.TempDir(), "map.bin"), cryptfile.WriteOnly, crypt.MapKey)
	if err != nil {
		t.Fatal(err)
	}
	oldFile, oldSections := cryptfile.Global(), mapSectionTransfers_598218
	cryptfile.SetGlobal(file)
	t.Cleanup(func() {
		_ = cryptfile.Close()
		cryptfile.SetGlobal(oldFile)
		mapSectionTransfers_598218 = oldSections
	})
	mapSectionTransfers_598218 = []mapSection{{
		Name: "LengthPatchProbe",
		Transfer: func(section *cryptfile.CryptFile, _ *ntype.MapRegionCorners) error {
			return section.File.File.File.Close()
		},
	}}
	if writeMapSections_426E20(nil) != 0 {
		t.Fatal("section writer reported success after its length patch failed")
	}
}
