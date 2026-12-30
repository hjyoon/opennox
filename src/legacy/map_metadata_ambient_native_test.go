package legacy

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

func TestMapMetadataNativeVersionsRetainLegacyFields(t *testing.T) {
	metadata := CurrentMapMetadata_974880()
	fallback1, fallback2 := memmap.PtrUint8(0x5D4594, 741376), memmap.PtrUint8(0x5D4594, 741380)
	original, old1, old2 := *metadata, *fallback1, *fallback2
	t.Cleanup(func() { *metadata, *fallback1, *fallback2 = original, old1, old2 })
	*fallback1, *fallback2 = 'I', 'G'
	for _, test := range []struct {
		version        uint16
		intro, graphic string
	}{
		{version: 0},
		{version: 1},
		{version: 2},
		{version: 3, intro: "QuestIntro", graphic: "QuestGraphics"},
		{version: 3, intro: strings.Repeat("i", 32), graphic: strings.Repeat("g", 32)},
		{version: 0x8000},
		{version: 0xFFFF},
	} {
		for i := range metadata {
			metadata[i] = 0x93
		}
		metadata[0x5B6], metadata[0x5B7] = 0xA4, 0x5C
		want := *metadata
		version := int16(test.version)
		wire := binary.LittleEndian.AppendUint16(nil, test.version)
		if version >= 1 {
			for i := range want[:1396] {
				want[i] = byte(i % 251)
			}
			wire = append(wire, want[:1396]...)
			want[1396], want[1397] = 2, 16
		}
		if version == 2 {
			want[1396], want[1397] = 3, 13
			wire = append(wire, 3, 13)
		}
		if version == 3 {
			for _, f := range []struct {
				offset int
				value  string
			}{
				{1398, test.intro},
				{1430, test.graphic},
			} {
				wire = append(wire, byte(len(f.value)))
				wire = append(wire, f.value...)
				n := copy(want[f.offset:], f.value)
				want[f.offset+n] = 0
			}
		} else {
			want[1398], want[1430] = 'I', 'G'
		}

		path := filepath.Join(t.TempDir(), "metadata.mapinfo")
		if err := os.WriteFile(path, wire, 0o600); err != nil {
			t.Fatal(err)
		}
		cf, err := cryptfile.OpenFile(path, cryptfile.ReadOnly, -1)
		if err != nil {
			t.Fatal(err)
		}
		if err := ReadWriteMapMetadata_42A6E0(cf, metadata); err != nil {
			_ = cf.Close()
			t.Fatalf("version %d: %v", version, err)
		}
		if err := cf.Close(); err != nil {
			t.Fatal(err)
		}
		if *metadata != want {
			t.Fatalf("version %d changed unexpected legacy metadata bytes", version)
		}
		if version != 3 {
			continue
		}

		replay := filepath.Join(t.TempDir(), "roundtrip.mapinfo")
		cf, err = cryptfile.OpenFile(replay, cryptfile.WriteOnly, -1)
		if err != nil {
			t.Fatal(err)
		}
		if err := ReadWriteMapMetadata_42A6E0(cf, metadata); err != nil {
			_ = cf.Close()
			t.Fatal(err)
		}
		if err := cf.Close(); err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(replay)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, wire) {
			t.Fatal("map metadata version 3 did not round-trip byte-for-byte")
		}
	}
}

type ambientMapTestClient struct {
	Client
	renderer *ambientMapTestRender
}

func (c ambientMapTestClient) R2() Render2 { return c.renderer }

type ambientMapTestRender struct {
	Render2
	data noxrender.RenderData
}

func (r *ambientMapTestRender) Data() *noxrender.RenderData { return &r.data }

func TestAmbientMapArchiveUpdatesSharedColorAndClientLight(t *testing.T) {
	oldColor, oldGame, oldClient := MapAmbientColor_469BB0(), noxflags.GetGame(), GetClient
	t.Cleanup(func() {
		SetMapAmbientColor_469B90(oldColor)
		noxflags.ResetGame()
		noxflags.SetGame(oldGame)
		GetClient = oldClient
	})
	renderer := new(ambientMapTestRender)
	GetClient = func() Client { return ambientMapTestClient{renderer: renderer} }
	color := [3]uint32{37, 11, 203}
	wantWire := binary.LittleEndian.AppendUint16(nil, 1)
	for _, channel := range color {
		wantWire = binary.LittleEndian.AppendUint32(wantWire, channel)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "ambient.mapsection")
	if err := os.WriteFile(path, wantWire, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name  string
		flags noxflags.GameFlag
		light noxrender.RGB
	}{
		{"host", noxflags.GameHost, noxrender.RGB{R: 7}},
		{"client", noxflags.GameClient, noxrender.RGB{R: 37, G: 11, B: 203}},
		{"editor", noxflags.GameMapEditor, noxrender.RGB{R: 37, G: 11, B: 203}},
	} {
		t.Run(test.name, func(t *testing.T) {
			noxflags.ResetGame()
			noxflags.SetGame(test.flags)
			renderer.data.SetLightColor_434990(noxrender.RGB{R: 7})
			SetMapAmbientColor_469B90(initialMapAmbientColor)
			cf, err := cryptfile.OpenFile(path, cryptfile.ReadOnly, -1)
			if err != nil {
				t.Fatal(err)
			}
			defer cf.Close()
			if err := Nox_server_mapRWAmbientData_429200(cf, nil); err != nil {
				t.Fatal(err)
			}
			if got := MapAmbientColor_469BB0(); got != color {
				t.Fatalf("map ambient color = %v, want %v", got, color)
			}
			if got := renderer.data.GetLightColor(); got != test.light {
				t.Fatalf("render light = %+v, want %+v", got, test.light)
			}
		})
	}
	t.Run("private world", func(t *testing.T) {
		world := new(server.Server)
		if got := MapAmbientColorInWorld_469BB0(world); got != initialMapAmbientColor {
			t.Fatalf("default map color = %v, want %v", got, initialMapAmbientColor)
		}
		noxflags.ResetGame()
		noxflags.SetGame(noxflags.GameMapEditor)
		legacyColor := [3]uint32{100, 120, 150}
		legacyLight := noxrender.RGB{R: 7}
		SetMapAmbientColor_469B90(legacyColor)
		renderer.data.SetLightColor_434990(legacyLight)
		cf, err := cryptfile.OpenFile(path, cryptfile.ReadOnly, -1)
		if err != nil {
			t.Fatal(err)
		}
		defer cf.Close()
		if err := ReadWriteMapAmbientSectionInWorld_429200(cf, nil, world); err != nil {
			t.Fatal(err)
		}
		if got := MapAmbientColorInWorld_469BB0(world); got != color {
			t.Errorf("world's map color = %v, want %v", got, color)
		}
		if MapAmbientColor_469BB0() != legacyColor || renderer.data.GetLightColor() != legacyLight {
			t.Error("reading another world's color changed the active map or renderer")
		}
		path := filepath.Join(dir, "truncated.mapsection")
		incomplete := bytes.Clone(wantWire[:len(wantWire)-4])
		binary.LittleEndian.PutUint32(incomplete[2:], 1)
		if err := os.WriteFile(path, incomplete, 0o600); err != nil {
			t.Fatal(err)
		}
		truncated, err := cryptfile.OpenFile(path, cryptfile.ReadOnly, -1)
		if err != nil {
			t.Fatal(err)
		}
		defer truncated.Close()
		if err := ReadWriteMapAmbientSectionInWorld_429200(truncated, nil, world); err == nil ||
			MapAmbientColorInWorld_469BB0(world) != color ||
			MapAmbientColor_469BB0() != legacyColor || renderer.data.GetLightColor() != legacyLight {
			t.Fatalf("truncated map read returned %v or changed a live map color", err)
		}
	})
	SetMapAmbientColor_469B90(color)
	path = filepath.Join(dir, "saved.mapsection")
	cf, err := cryptfile.OpenFile(path, cryptfile.WriteOnly, -1)
	if err != nil {
		t.Fatal(err)
	}
	writeErr := Nox_server_mapRWAmbientData_429200(cf, nil)
	closeErr := cf.Close()
	if writeErr != nil || closeErr != nil {
		t.Fatalf("ambient section write = %v, close = %v", writeErr, closeErr)
	}
	if got, err := os.ReadFile(path); err != nil || !bytes.Equal(got, wantWire) {
		t.Fatalf("ambient section = %x (%v), want %x", got, err, wantWire)
	}
}

func TestMapMetadataFailedNameReadKeepsCurrentRecord(t *testing.T) {
	metadata := CurrentMapMetadata_974880()
	previous := *metadata
	t.Cleanup(func() { *metadata = previous })
	known := MapMetadataRecord{0: 'M', 1392: 4, 1462: 0x55, 1463: 0x33}
	*metadata = known
	prefix := binary.LittleEndian.AppendUint16(nil, 3)
	prefix = append(prefix, make([]byte, 1396)...)
	prefix = append(prefix, 2, 'O', 'K')
	for _, test := range []struct {
		name    string
		graphic []byte
	}{
		{"oversize", []byte{33}},
		{"truncated", []byte{2, 'x'}},
	} {
		t.Run(test.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "metadata.mapinfo")
			if err := os.WriteFile(path, append(bytes.Clone(prefix), test.graphic...), 0o600); err != nil {
				t.Fatal(err)
			}
			cf, err := cryptfile.OpenFile(path, cryptfile.ReadOnly, -1)
			if err != nil {
				t.Fatal(err)
			}
			defer cf.Close()
			if err := ReadWriteMapMetadata_42A6E0(cf, metadata); err == nil || *metadata != known {
				t.Fatalf("MapInfo read returned %v, record modified = %t", err, *metadata != known)
			}
		})
	}
}
