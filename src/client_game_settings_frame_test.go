package opennox

import (
	"os"
	"os/exec"
	"testing"

	"github.com/opennox/opennox/v1/client"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestGameSettingsFramesFollowTheirReceivingWorld(t *testing.T) {
	const isolated = "OPENNOX_TEST_GAME_SETTINGS_FRAME_WORLD"
	if os.Getenv(isolated) != "1" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestGameSettingsFramesFollowTheirReceivingWorld$", "-test.timeout=30s")
		cmd.Env = append(os.Environ(), isolated+"=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("isolated game settings test: %v\n%s", err, out)
		}
		return
	}

	newClient := func() *Client {
		world := &Server{Server: server.New(nil, nil, nil)}
		t.Cleanup(world.Server.Close)
		return &Client{Client: &client.Client{Server: world.Server, Log: world.Log}, srv: world}
	}
	active, other := newClient(), newClient()
	noxClient, noxServer = active, active.srv
	legacy.SetLastGameSettingsFrame_40A340(0)
	noxflags.ResetGame()

	settings := func(c *Client, frame uint32, mode noxflags.GameFlag) {
		t.Helper()
		packet := server.GameSettingsPacket(frame, uint32(getVersionCode()), uint32(mode), 0, 8, 10, 20)
		if got := c.receiveClientDatagram_48EA70(server.HostPlayerIndex, packet[:]); got != 1 {
			t.Fatalf("settings datagram returned %d, want 1", got)
		}
	}
	checkMode := func(want noxflags.GameFlag) {
		t.Helper()
		if got := noxflags.GetGame() & noxflags.GameModeMask; got != want {
			t.Errorf("active mode = %v, want %v", got, want)
		}
	}

	settings(active, 200, noxflags.GameModeChat)
	checkMode(noxflags.GameModeChat)
	settings(other, 100, noxflags.GameModeArena)
	checkMode(noxflags.GameModeChat)
	settings(other, 250, noxflags.GameModeArena)
	checkMode(noxflags.GameModeChat)
	settings(active, 220, noxflags.GameModeElimination)
	checkMode(noxflags.GameModeElimination)
	settings(active, 220, noxflags.GameModeArena)
	settings(active, 219, noxflags.GameModeArena)
	checkMode(noxflags.GameModeElimination)
	if got := active.srv.LastGameSettingsFrame_5D534C; got != 220 {
		t.Errorf("active settings frame = %d, want 220", got)
	}
	if got := other.srv.LastGameSettingsFrame_5D534C; got != 250 {
		t.Errorf("separate settings frame = %d, want 250", got)
	}
	settings(other, 0x80000000, noxflags.GameModeArena)
	settings(other, 0x7fffffff, noxflags.GameModeArena)
	if got := other.srv.LastGameSettingsFrame_5D534C; got != 0x80000000 {
		t.Errorf("separate settings frame = %#x, want 0x80000000", got)
	}
}
