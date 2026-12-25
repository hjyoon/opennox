//go:build !server

package opennox

import (
	"encoding/binary"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/opennox/libs/maps"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/types"
	"github.com/opennox/noxcrypt"

	"github.com/opennox/opennox/v1/client"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

func TestClientMapDisplayUsesReceivingClient_4AC584(t *testing.T) {
	// Loading a map also resets the process-wide legacy palettes.
	const childEnv = "NOX_TEST_MAP_DISPLAY_CLIENT_CHILD"
	if os.Getenv(childEnv) == "" {
		executable, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(executable, "-test.run=^TestClientMapDisplayUsesReceivingClient_4AC584$")
		cmd.Env = append(os.Environ(), childEnv+"=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("isolated map load: %v\n%s", err, out)
		}
		return
	}

	const receivingCode, activeCode = 0x1234, 0x2345
	initialColors := server.PlayerUnitColors{Hair: 0x11223344, ThirdMaterial: 0x55667788}
	makeWorld := func(code uint32) (*Server, *server.Player) {
		world := &Server{Server: server.New(nil, nil, strman.New())}
		t.Cleanup(world.Close)
		player := world.Players.ResetInd(4)
		player.NetCodeVal = code
		player.SetLocalPolygonID(11)
		player.SetCurrentPolygonID(12)
		player.Info().Colors.Hair = types.RGB{R: 195, G: 82, B: 27}
		player.Colors = initialColors
		return world, player
	}
	receiving, player := makeWorld(receivingCode)
	other, otherPlayer := makeWorld(activeCode)
	makeClient := func(world *Server, names ...string) *Client {
		c := &Client{Client: &client.Client{Server: world.Server}, srv: world}
		c.Things.Nox_things_free_44C580_B()
		t.Cleanup(c.Things.Nox_things_free_44C580_B)
		var records []byte
		for _, name := range names {
			records = append(records, byte(len(name)))
			records = append(records, name...)
			records = append(records, 0) // End of the thing's attribute list.
		}
		path := filepath.Join(t.TempDir(), "things.bin")
		if err := os.WriteFile(path, records, 0o600); err != nil {
			t.Fatal(err)
		}
		file, err := binfile.LoadMemFile(path, -1)
		if err != nil {
			t.Fatal(err)
		}
		defer file.Free()
		for range names {
			if err := c.Things.ReadType(file, nil); err != nil {
				t.Fatal(err)
			}
		}
		return c
	}
	c := makeClient(receiving, "BlueSpark", "YellowSpark", "GreenSpark")
	c.setPlayerNetCode_85319C(receivingCode)
	noxServer = other
	noxClient = makeClient(other, "YellowSpark", "GreenSpark", "BlueSpark")
	noxflags.ResetGame()
	noxClient.setPlayerNetCode_85319C(activeCode)

	mapPath := filepath.Join(t.TempDir(), "empty.map")
	mapFile, err := cryptfile.OpenFile(mapPath, cryptfile.WriteOnly, crypt.MapKey)
	if err != nil {
		t.Fatal(err)
	}
	header := binary.LittleEndian.AppendUint32(nil, maps.MagicOld)
	_, writeErr := mapFile.Write(append(header, make([]byte, 9)...)) // Wall origin and section terminator.
	closeErr := mapFile.Close()
	if writeErr != nil || closeErr != nil {
		t.Fatalf("write map: %v, close: %v", writeErr, closeErr)
	}

	if err := c.loadClientMap_4AC2B0(mapPath); err != nil {
		t.Fatal(err)
	}
	if cryptfile.Global() != nil {
		t.Error("map stream remained open after a successful load")
	}
	if local, current := player.LocalPolygonID(), player.CurrentPolygonID(); local != 0xdeadface || current != 0xdeadface {
		t.Errorf("receiving player's polygons = %#x/%#x", local, current)
	}
	if local, current := otherPlayer.LocalPolygonID(), otherPlayer.CurrentPolygonID(); local != 11 || current != 12 {
		t.Errorf("other player's polygons = %#x/%#x", local, current)
	}
	wantColors := server.PlayerUnitColors{}
	wantColors.Set(&player.Info().Colors)
	if player.Colors != wantColors || otherPlayer.Colors != initialColors {
		t.Errorf("sprite palettes = receiving %#v, other %#v", player.Colors, otherPlayer.Colors)
	}
	for i, want := range [3]uint32{1, 2, 3} {
		if got := memmap.Uint32(0x5D4594, 0x715C3C-0x5D4594+4*uintptr(i)); got != want {
			t.Errorf("lightning spark type %d = %d, want %d", i, got, want)
		}
	}
}
