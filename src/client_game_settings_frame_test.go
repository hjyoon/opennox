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
	other.srv.GameFlags.Flags_5D53A4 = noxflags.GameMapIOInProgress
	restoreFlags := noxflags.BindGameFlagState(&active.srv.GameFlags, &active.srv.ServerRuleWords().Dirty_5D5360)
	defer restoreFlags()
	legacy.SetLastGameSettingsFrame_40A340(0)
	noxflags.ResetGame()
	legacy.SelectMapFilenameInWorld_409D70(active.srv.Server, "so_beach.map")
	legacy.SelectMapFilenameInWorld_409D70(other.srv.Server, "inferno.map")

	const versionBase = 0x8000039a
	settings := func(c *Client, frame uint32, mode noxflags.GameFlag, players, score, minutes byte) {
		t.Helper()
		ruleFlags := 0x80000000 | uint32(players)
		version := versionBase | uint32(players)<<16
		packet := server.GameSettingsPacket(frame, version, uint32(mode), ruleFlags, players, score, minutes)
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
	checkOtherMode := func(want noxflags.GameFlag) {
		t.Helper()
		if got := legacy.GameFlagsInWorld_40A5B0(other.srv.Server) & noxflags.GameModeMask; got != want {
			t.Errorf("other world's mode = %v, want %v", got, want)
		}
	}
	checkRules := func(c *Client, mode noxflags.GameFlag, name string, players int, score uint16, minutes uint8) {
		t.Helper()
		record := legacy.GameSettingsRecordInWorld_416590(c.srv.Server, server.GameSettingsLiveRecordIndex)
		if record.GameFlags != uint16(mode) || record.MapName() != name || record.ScoreLimit != score || record.TimeLimitMinutes != minutes {
			t.Errorf("world rules = (%#x, %q, %d, %d), want (%#x, %q, %d, %d)",
				record.GameFlags, record.MapName(), record.ScoreLimit, record.TimeLimitMinutes, uint16(mode), name, score, minutes)
		}
		if got := legacy.ServerPlayerLimitInWorld_409FA0(c.srv.Server); got != players {
			t.Errorf("world player limit = %d, want %d", got, players)
		}
		previous := noxServer
		noxServer = c.srv
		flags := legacy.ServerRuleFlags_409E60()
		noxServer = previous
		if want := 0x80000000 | uint32(players); flags != want {
			t.Errorf("world rule flags = %#08x, want %#08x", flags, want)
		}
		if got, want := legacy.ClientProtocolVersionInWorld_409AD0(c.srv.Server), versionBase|uint32(players)<<16; got != want {
			t.Errorf("world protocol version = %#08x, want %#08x", got, want)
		}
	}

	settings(active, 200, noxflags.GameModeChat, 8, 10, 20)
	checkMode(noxflags.GameModeChat)
	checkRules(active, 0, "", 8, 10, 20)
	settings(other, 100, noxflags.GameModeArena, 15, 30, 40)
	checkMode(noxflags.GameModeChat)
	checkOtherMode(noxflags.GameModeArena)
	if !legacy.GameFlagsInWorld_40A5B0(other.srv.Server).Has(noxflags.GameMapIOInProgress) {
		t.Error("receiving rules cleared a bit outside the server settings mask")
	}
	checkRules(other, noxflags.GameModeArena, "inferno", 15, 30, 40)
	settings(other, 250, noxflags.GameModeArena, 16, 255, 128)
	checkMode(noxflags.GameModeChat)
	checkRules(other, noxflags.GameModeArena, "inferno", 16, 255, 128)
	checkRules(active, 0, "", 8, 10, 20)
	settings(active, 220, noxflags.GameModeElimination, 9, 17, 32)
	checkMode(noxflags.GameModeElimination)
	settings(active, 220, noxflags.GameModeArena, 13, 11, 42)
	settings(active, 219, noxflags.GameModeArena, 13, 11, 42)
	checkMode(noxflags.GameModeElimination)
	checkRules(active, noxflags.GameModeElimination, "so_beach", 9, 17, 32)
	if got := active.srv.LastGameSettingsFrame_5D534C; got != 220 {
		t.Errorf("active settings frame = %d, want 220", got)
	}
	if got := other.srv.LastGameSettingsFrame_5D534C; got != 250 {
		t.Errorf("separate settings frame = %d, want 250", got)
	}
	legacy.SelectMapFilenameInWorld_409D70(other.srv.Server, "bludeath.map")
	settings(other, 0x80000000, noxflags.GameModeChat, 19, 129, 254)
	checkMode(noxflags.GameModeElimination)
	checkOtherMode(noxflags.GameModeChat)
	checkRules(other, noxflags.GameModeArena, "inferno", 19, 129, 254)
	if other.srv.ClientSettings.Changed_6F9814 != 1 || active.srv.ClientSettings.Changed_6F9814 != 0 {
		t.Error("fresh score and time limits should set the change word only in the receiving world")
	}
	settings(other, 0x7fffffff, noxflags.GameModeArena, 20, 200, 10)
	checkOtherMode(noxflags.GameModeChat)
	checkRules(other, noxflags.GameModeArena, "inferno", 19, 129, 254)
	if got := other.srv.LastGameSettingsFrame_5D534C; got != 0x80000000 {
		t.Errorf("separate settings frame = %#x, want 0x80000000", got)
	}
	if other.srv.ClientSettings.Changed_6F9814 != 0 {
		t.Error("stale packet did not clear the receiving world's change word")
	}
	noxflags.SetGame(noxflags.GameHost)
	settings(other, 0x80000001, noxflags.GameModeArena, 20, 201, 210)
	checkOtherMode(noxflags.GameModeArena)
	checkRules(other, noxflags.GameModeArena, "bludeath", 20, 201, 210)
	checkMode(noxflags.GameModeElimination)
	checkRules(active, noxflags.GameModeElimination, "so_beach", 9, 17, 32)

	other.srv.GameFlags.Flags_5D53A4 |= noxflags.GameHost
	settings(other, 0x80000002, noxflags.GameModeChat, 22, 99, 22)
	checkOtherMode(noxflags.GameModeArena)
	checkRules(other, noxflags.GameModeArena, "bludeath", 20, 201, 210)
	if got := other.srv.LastGameSettingsFrame_5D534C; got != 0x80000002 {
		t.Errorf("hosting world should still record the frame, got %#x", got)
	}
}
