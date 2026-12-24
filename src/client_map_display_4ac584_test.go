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
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestClientMapDisplayUsesReceivingRoster_4AC584(t *testing.T) {
	// Loading a map also resets the process-wide legacy palettes.
	const childEnv = "NOX_TEST_MAP_DISPLAY_ROSTER_CHILD"
	if os.Getenv(childEnv) == "" {
		executable, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(executable, "-test.run=^TestClientMapDisplayUsesReceivingRoster_4AC584$")
		cmd.Env = append(os.Environ(), childEnv+"=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("isolated map load: %v\n%s", err, out)
		}
		return
	}

	const code = 0x1234
	initialColors := server.PlayerUnitColors{Hair: 0x11223344, ThirdMaterial: 0x55667788}
	makeWorld := func() (*Server, *server.Player) {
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
	receiving, player := makeWorld()
	other, otherPlayer := makeWorld()
	c := &Client{Client: &client.Client{Server: receiving.Server}, srv: receiving}
	noxServer = other
	noxClient = &Client{Client: &client.Client{Server: other.Server}, srv: other}
	noxflags.ResetGame()
	legacy.ClientSetPlayerNetCode(code)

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
}
