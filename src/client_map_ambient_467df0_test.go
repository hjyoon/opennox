//go:build !server

package opennox

import (
	"os"
	"os/exec"
	"testing"

	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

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
	makeClient := func() *Client {
		world := server.New(nil, nil, strman.New())
		t.Cleanup(world.Close)
		renderer := noxrender.NewRender(world.Log, world)
		data, release := noxrender.NewRenderData()
		t.Cleanup(release)
		renderer.SetData(data)
		return &Client{Client: &client.Client{Server: world}, srv: &Server{Server: world}, r: NewNoxRender(renderer)}
	}
	receiving, other := makeClient(), makeClient()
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
