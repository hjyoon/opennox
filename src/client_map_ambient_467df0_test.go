//go:build !server

package opennox

import (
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
	// The original floor grid belongs to the lifetime of this test process.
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

	if legacy.Nox_xxx_tileAlloc_410F60_init() == 0 {
		t.Fatal("initialize the floor grid")
	}
	t.Cleanup(legacy.Nox_xxx_tileFree_410FC0_free)
	receiving, other := newMapAmbientTestClient(t), newMapAmbientTestClient(t)
	noxClient = other
	if receiving.srv.Walls.InitHigh() == 0 {
		t.Fatal("initialize receiving client's walls")
	}
	t.Cleanup(receiving.srv.Walls.Free)

	initialMap := [3]uint32{11, 17, 30}
	initialRenderer := noxrender.RGB{R: 100, G: 110, B: 120}
	unrelatedRenderer := noxrender.RGB{R: 40, G: 60, B: 80}
	other.r.Data().SetLightColor(unrelatedRenderer)

	noxflags.ResetGame()
	legacy.SetMapAmbientColor_469B90(initialMap)
	receiving.r.Data().SetLightColor(initialRenderer)
	receiving.clearClientMapState_467DF0(true)
	if got := legacy.MapAmbientColor_469BB0(); got != [3]uint32{25, 25, 25} {
		t.Errorf("map ambient = %v, want [25 25 25]", got)
	}
	if got := receiving.r.Data().GetLightColor(); got != (noxrender.RGB{R: 25, G: 25, B: 25}) {
		t.Errorf("receiving renderer = %v, want {25 25 25}", got)
	}
	if got := other.r.Data().GetLightColor(); got != unrelatedRenderer {
		t.Errorf("unrelated renderer = %v, want %v", got, unrelatedRenderer)
	}

	noxflags.SetGame(noxflags.GameHost)
	legacy.SetMapAmbientColor_469B90(initialMap)
	receiving.r.Data().SetLightColor(initialRenderer)
	receiving.clearClientMapState_467DF0(false)
	if got := legacy.MapAmbientColor_469BB0(); got != initialMap {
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
			receiving.r.Data().SetLightColor(initialRenderer)
			other.r.Data().SetLightColor(otherRenderer)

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
			if got := legacy.MapAmbientColor_469BB0(); got != tc.wantMap {
				t.Errorf("map ambient = %#x, want %#x", got, tc.wantMap)
			}
			if got := receiving.r.Data().GetLightColor(); got != tc.wantRenderer {
				t.Errorf("receiving renderer = %v, want %v", got, tc.wantRenderer)
			}
			if got := other.r.Data().GetLightColor(); got != otherRenderer {
				t.Errorf("other renderer = %v, want %v", got, otherRenderer)
			}
		})
	}
}
