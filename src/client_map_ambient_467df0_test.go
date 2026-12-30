//go:build !server

package opennox

import (
	"bytes"
	"encoding/binary"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/opennox/libs/maps"
	"github.com/opennox/libs/strman"
	"github.com/opennox/noxcrypt"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func newMapAmbientTestClient(t *testing.T) *Client {
	t.Helper()
	world := server.New(nil, nil, strman.New())
	t.Cleanup(world.Close)
	renderer := noxrender.NewRender(world.Log, world)
	data, release := noxrender.NewRenderData()
	t.Cleanup(release)
	renderer.SetData(data)
	return &Client{Client: &client.Client{Server: world}, srv: &Server{Server: world}, r: NewNoxRender(renderer)}
}

func TestClientMapResetOwnsItsAmbientRenderer_467DF0(t *testing.T) {
	// The other map services below still share the legacy process state.
	const childEnv = "NOX_TEST_MAP_RESET_AMBIENT_CHILD"
	if os.Getenv(childEnv) == "" {
		executable, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(executable, "-test.run=^TestClientMapResetOwnsItsAmbientRenderer_467DF0$")
		cmd.Env = append(os.Environ(), childEnv+"=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("isolated map reset: %v\n%s", err, out)
		}
		return
	}

	receiving, other := newMapAmbientTestClient(t), newMapAmbientTestClient(t)
	receiving.srv.Floor.Init()
	t.Cleanup(func() { legacy.FreeWorldFloorTiles_410FC0(receiving.srv.Server) })
	noxClient, noxServer = other, other.srv
	if receiving.srv.Walls.InitHigh() == 0 {
		t.Fatal("initialize receiving client's walls")
	}
	t.Cleanup(receiving.srv.Walls.Free)

	initialMap := [3]uint32{11, 17, 30}
	initialRenderer := noxrender.RGB{R: 100, G: 110, B: 120}
	unrelatedRenderer := noxrender.RGB{R: 40, G: 60, B: 80}
	other.r.Data().SetLightColor_434990(unrelatedRenderer)

	noxflags.ResetGame()
	legacy.SetMapAmbientColor_469B90(initialMap)
	legacy.SetMapAmbientColorInWorld_469B90(initialMap, receiving.srv.Server)
	receiving.r.Data().SetLightColor_434990(initialRenderer)
	receiving.clearClientMapState_467DF0(true)
	if got := legacy.MapAmbientColorInWorld_469BB0(receiving.srv.Server); got != [3]uint32{25, 25, 25} {
		t.Errorf("map ambient = %v, want [25 25 25]", got)
	}
	if got := legacy.MapAmbientColor_469BB0(); got != initialMap {
		t.Errorf("active map ambient = %v, want %v", got, initialMap)
	}
	if got := receiving.r.Data().GetLightColor(); got != (noxrender.RGB{R: 25, G: 25, B: 25}) {
		t.Errorf("receiving renderer = %v, want {25 25 25}", got)
	}
	if got := other.r.Data().GetLightColor(); got != unrelatedRenderer {
		t.Errorf("unrelated renderer = %v, want %v", got, unrelatedRenderer)
	}

	noxflags.SetGame(noxflags.GameHost)
	legacy.SetMapAmbientColorInWorld_469B90(initialMap, receiving.srv.Server)
	receiving.r.Data().SetLightColor_434990(initialRenderer)
	receiving.clearClientMapState_467DF0(false)
	if got := legacy.MapAmbientColorInWorld_469BB0(receiving.srv.Server); got != initialMap {
		t.Errorf("host map ambient = %v, want %v", got, initialMap)
	}
	if got := receiving.r.Data().GetLightColor(); got != initialRenderer {
		t.Errorf("host renderer = %v, want %v", got, initialRenderer)
	}
}

func TestClientMapAmbientDataUsesReceivingRenderer_429200(t *testing.T) {
	// Keep map stream, palette and game flags local to the test process.
	const childEnv = "NOX_TEST_MAP_LOAD_AMBIENT_CHILD"
	if os.Getenv(childEnv) == "" {
		executable, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(executable, "-test.run=^TestClientMapAmbientDataUsesReceivingRenderer_429200$")
		cmd.Env = append(os.Environ(), childEnv+"=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("isolated ambient map load: %v\n%s", err, out)
		}
		return
	}

	receiving, other := newMapAmbientTestClient(t), newMapAmbientTestClient(t)
	noxClient, noxServer = other, other.srv
	initialAmbient := [3]uint32{11, 17, 30}
	initialRenderer := noxrender.RGB{R: 100, G: 110, B: 120}
	otherRenderer := noxrender.RGB{R: 40, G: 60, B: 80}
	color := [3]uint32{0x0010017f, 0x80000000, 0xffffffff}
	colorRGB := noxrender.RGB{R: int(color[0]), G: int(color[1]), B: int(color[2])}
	for _, tc := range []struct {
		name         string
		flags        noxflags.GameFlag
		version      uint16
		wantMap      [3]uint32
		wantRenderer noxrender.RGB
		wantErr      bool
	}{
		{"guest", noxflags.GameClient, 1, color, colorRGB, false},
		{"editor", noxflags.GameMapEditor, 3, color, colorRGB, false},
		{"without rendering flag", 0, 1, color, initialRenderer, false},
		{"host skips already loaded ambient", noxflags.GameHost | noxflags.GameClient, 1, initialAmbient, initialRenderer, false},
		{"invalid version", noxflags.GameClient, 0xffff, initialAmbient, initialRenderer, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			noxflags.ResetGame()
			noxflags.SetGame(tc.flags)
			legacy.SetMapAmbientColor_469B90(initialAmbient)
			legacy.SetMapAmbientColorInWorld_469B90(initialAmbient, receiving.srv.Server)
			receiving.r.Data().SetLightColor_434990(initialRenderer)
			other.r.Data().SetLightColor_434990(otherRenderer)

			path := filepath.Join(t.TempDir(), "ambient.map")
			file, err := cryptfile.OpenFile(path, cryptfile.WriteOnly, crypt.MapKey)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = file.Close() })
			mustWrite := func(err error) {
				t.Helper()
				if err != nil {
					t.Fatal(err)
				}
			}
			mustWrite(file.WriteU32(maps.MagicOld))
			mustWrite(file.WriteU32(0))
			mustWrite(file.WriteU32(0))
			const sectionName = "AmbientData\x00"
			mustWrite(file.WriteU8(byte(len(sectionName))))
			_, err = file.Write([]byte(sectionName))
			mustWrite(err)
			file.SectionStart()
			mustWrite(file.WriteU16(tc.version))
			for _, channel := range color {
				mustWrite(file.WriteU32(channel))
			}
			file.SectionEnd()
			mustWrite(file.WriteU8(0))
			mustWrite(file.Close())

			if err := receiving.loadClientMap_4AC2B0(path); (err != nil) != tc.wantErr {
				t.Fatalf("load map: %v, want error %t", err, tc.wantErr)
			}
			if cryptfile.Global() != nil {
				t.Error("map stream remained open")
			}
			if got := legacy.MapAmbientColorInWorld_469BB0(receiving.srv.Server); got != tc.wantMap {
				t.Errorf("map ambient = %#x, want %#x", got, tc.wantMap)
			}
			if got := legacy.MapAmbientColor_469BB0(); got != initialAmbient {
				t.Errorf("active map ambient = %#x, want %#x", got, initialAmbient)
			}
			if got := receiving.r.Data().GetLightColor(); got != tc.wantRenderer {
				t.Errorf("receiving renderer = %v, want %v", got, tc.wantRenderer)
			}
			if got := other.r.Data().GetLightColor(); got != otherRenderer {
				t.Errorf("other renderer = %v, want %v", got, otherRenderer)
			}

			output := filepath.Join(t.TempDir(), "saved.ambient")
			out, err := cryptfile.OpenFile(output, cryptfile.WriteOnly, -1)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = out.Close() })
			mustWrite(mapSectionByName["AmbientData"].transfer(out, nil, receiving.srv.Server))
			mustWrite(out.Close())
			wantWire := binary.LittleEndian.AppendUint16(nil, 1)
			for _, channel := range tc.wantMap {
				wantWire = binary.LittleEndian.AppendUint32(wantWire, channel)
			}
			if got, err := os.ReadFile(output); err != nil || !bytes.Equal(got, wantWire) {
				t.Errorf("saved ambient = %x, %v, want %x", got, err, wantWire)
			}
		})
	}
}
