package opennox

import (
	"bytes"
	"encoding/binary"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/things"

	"github.com/opennox/opennox/v1/client"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestGameSettingsDetailsUseTheirWorldAndActiveGUI(t *testing.T) {
	const isolated = "OPENNOX_TEST_GAME_SETTINGS_DETAILS_WORLD"
	if os.Getenv(isolated) != "1" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestGameSettingsDetailsUseTheirWorldAndActiveGUI$", "-test.timeout=30s")
		cmd.Env = append(os.Environ(), isolated+"=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("isolated settings details test: %v\n%s", err, out)
		}
		return
	}

	const spellID = spell.SPELL_MAGIC_MISSILE
	dir := t.TempDir()
	datapath.SetData(dir)
	if err := things.WriteSpellsYAML(filepath.Join(dir, "spells.yml"), []things.Spell{{ID: spellID.String()}}); err != nil {
		t.Fatal(err)
	}
	data := filepath.Join(dir, "spell-section.bin")
	if err := os.WriteFile(data, make([]byte, 4), 0o600); err != nil {
		t.Fatal(err)
	}
	newClient := func() *Client {
		t.Helper()
		world := &Server{Server: server.New(nil, nil, strman.New())}
		t.Cleanup(world.Server.Close)
		file, err := binfile.LoadMemFile(data, -1)
		if err != nil {
			t.Fatal(err)
		}
		defer file.Free()
		if err := world.Spells.Read(file, nil, false); err != nil {
			t.Fatal(err)
		}
		return &Client{Client: &client.Client{Server: world.Server, Log: world.Log}, srv: world}
	}
	active, other := newClient(), newClient()
	noxClient, noxServer = active, active.srv
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameModeArena)
	legacy.SetClientGameSettingsAcquired_4169D0(1)

	var settings server.GameSettingsRecord
	settings.AllowedSpellMask.SetAllowed(spellID, true)
	details := server.GameSettingsDetailsPacket("Active room", &settings)
	binary.LittleEndian.PutUint32(details[server.GameSettingsDetailsRemainingMillisOffset:], 15000)
	if got := active.receiveClientDatagram_48EA70(server.HostPlayerIndex, details[:]); got != 1 {
		t.Fatalf("active settings details returned %d", got)
	}
	const liveRecord = 0x62F048 - 0x5D4594
	live := memmap.Slice(0x5D4594, liveRecord)[:server.SettingsRecordSizePE32]
	baseline := bytes.Clone(live)
	if !active.srv.Spells.DefByInd(spellID).IsEnabled() || legacy.MatchTimerRemainingMillis_40A230() == 0 {
		t.Fatal("active spell or match timer did not start")
	}

	otherDetails := server.GameSettingsDetailsPacket("Separate room", &server.GameSettingsRecord{})
	if got := other.receiveClientDatagram_48EA70(server.HostPlayerIndex, otherDetails[:]); got != 1 {
		t.Fatalf("separate settings details returned %d", got)
	}
	if !active.srv.Spells.DefByInd(spellID).IsEnabled() || other.srv.Spells.DefByInd(spellID).IsEnabled() {
		t.Error("the separate spell mask changed the active spell or failed to affect its own")
	}
	if !bytes.Equal(live, baseline) || legacy.MatchTimerRemainingMillis_40A230() == 0 {
		t.Error("the separate details changed the active record or its countdown")
	}

	guiRecord := [server.ServerGUISettingsPacketSize]byte{byte(netmsg.MSG_UPDATE_GUI_GAME_SETTINGS), server.GameSettingsOptionsRecordIndex}
	gui := memmap.Slice(0x5D4594, liveRecord+server.SettingsRecordSizePE32)[:server.SettingsRecordSizePE32]
	gui[server.SettingsArmorMaskOffset] = 0x34
	guiRecord[server.ServerGUISettingsRecordOffset+server.SettingsArmorMaskOffset] = 0x81
	if got := other.receiveClientDatagram_48EA70(server.HostPlayerIndex, guiRecord[:]); got != 1 {
		t.Fatalf("separate GUI settings returned %d", got)
	}
	if got := gui[server.SettingsArmorMaskOffset]; got != 0x34 {
		t.Errorf("separate GUI packet changed the active armor mask to %#x", got)
	}
	if got := active.receiveClientDatagram_48EA70(server.HostPlayerIndex, guiRecord[:]); got != 1 || gui[server.SettingsArmorMaskOffset] != 0x81 {
		t.Errorf("active GUI settings returned %d and set armor mask to %#x", got, gui[server.SettingsArmorMaskOffset])
	}
}
