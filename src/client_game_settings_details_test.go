package opennox

import (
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
	// GAME.EXE sign-extends the remaining DWORD before adding it to the
	// full clock, including when the addition borrows from the high word.
	legacy.PlatformTicks = func() uint64 { return 0x100000040 }
	legacy.SetClientGameSettingsAcquired_4169D0(1)

	noxServer = other.srv
	if got := legacy.ClientGameSettingsAcquired_4169C0(); got != 0 {
		t.Errorf("new world's acquired settings = %d, want 0", got)
	}
	noxServer = active.srv

	var settings server.GameSettingsRecord
	settings.AllowedSpellMask.SetAllowed(spellID, true)
	details := server.GameSettingsDetailsPacket("Active room", &settings)
	binary.LittleEndian.PutUint32(details[server.GameSettingsDetailsRemainingMillisOffset:], 15000)
	if got := active.receiveClientDatagram_48EA70(server.HostPlayerIndex, details[:]); got != 1 {
		t.Fatalf("active settings details returned %d", got)
	}
	live := legacy.GameSettingsRecord_416590(server.GameSettingsLiveRecordIndex)
	baseline := live.PE32Bytes()
	if !active.srv.Spells.DefByInd(spellID).IsEnabled() || legacy.MatchTimerRemainingMillis_40A230() != 15000 {
		t.Fatal("active spell or match timer did not start")
	}

	otherRules := server.GameSettingsRecord{AllowedWeaponMask: server.WeaponAllowanceMask{0xa7}, AllowedArmorMask: 0x7142}
	otherDetails := server.GameSettingsDetailsPacket("Separate room", &otherRules)
	const otherRemainingMillis = ^uint32(127) // -128 ms on the wire.
	binary.LittleEndian.PutUint32(otherDetails[server.GameSettingsDetailsRemainingMillisOffset:], otherRemainingMillis)
	if got := other.receiveClientDatagram_48EA70(server.HostPlayerIndex, otherDetails[:]); got != 1 {
		t.Fatalf("separate settings details returned %d", got)
	}
	if !active.srv.Spells.DefByInd(spellID).IsEnabled() || other.srv.Spells.DefByInd(spellID).IsEnabled() {
		t.Error("the separate spell mask changed the active spell or failed to affect its own")
	}
	if live.PE32Bytes() != baseline || legacy.MatchTimerRemainingMillis_40A230() != 15000 {
		t.Error("the separate details changed the active record or its countdown")
	}
	noxServer = other.srv
	if got := legacy.MatchTimerRemainingMillis_40A230(); got != otherRemainingMillis {
		t.Errorf("separate world countdown = %d ms, want -128 ms", int32(got))
	}
	if got := other.srv.MatchTimer.DeadlineMillis(); got != 0xffffffc0 {
		t.Errorf("separate world deadline = %#x, want 0xffffffc0", got)
	}
	noxServer = active.srv
	otherLive := legacy.GameSettingsRecordInWorld_416590(other.srv.Server, server.GameSettingsLiveRecordIndex)
	name := otherLive.MapAndServerName[server.SettingsMapNameSize:]
	if string(name[:len("Separate room")]) != "Separate room" || otherLive.AllowedWeaponMask != otherRules.AllowedWeaponMask ||
		otherLive.AllowedArmorMask != otherRules.AllowedArmorMask {
		t.Errorf("separate live rules have name %q, weapons %x and armor %#x", name, otherLive.AllowedWeaponMask, otherLive.AllowedArmorMask)
	}
	if other.srv.ClientSettings.PreviousRules_6F97D8 != otherLive.PE32Bytes() ||
		active.srv.ClientSettings.PreviousRules_6F97D8 != baseline {
		t.Error("the previous rule records did not follow their worlds")
	}
	primary := server.GameSettingsPacket(1, 0, uint32(noxflags.GameModeChat), 0, 8, 0, 0)
	if got := other.receiveClientDatagram_48EA70(server.HostPlayerIndex, primary[:]); got != 1 {
		t.Fatalf("separate primary settings returned %d", got)
	}
	if got := other.receiveClientDatagram_48EA70(server.HostPlayerIndex, otherDetails[:]); got != 1 || other.srv.ClientSettings.Changed_6F9814 != 0 {
		t.Errorf("repeating the same separate rules returned %d with change flag %d", got, other.srv.ClientSettings.Changed_6F9814)
	}
	binary.LittleEndian.PutUint32(otherDetails[server.GameSettingsDetailsRemainingMillisOffset:], 0)
	if got := other.receiveClientDatagram_48EA70(server.HostPlayerIndex, otherDetails[:]); got != 1 {
		t.Fatalf("separate timer disable returned %d", got)
	}
	noxServer = other.srv
	if legacy.MatchTimerEnabled_40A220() != 0 || legacy.MatchTimerRemainingMillis_40A230() != otherRemainingMillis {
		t.Error("zero remaining time must disable the separate timer and keep its previous deadline")
	}
	noxServer = active.srv
	if legacy.MatchTimerEnabled_40A220() != 1 || legacy.MatchTimerRemainingMillis_40A230() != 15000 {
		t.Error("disabling the separate timer changed the active countdown")
	}

	guiRecord := [server.ServerGUISettingsPacketSize]byte{byte(netmsg.MSG_UPDATE_GUI_GAME_SETTINGS), server.GameSettingsOptionsRecordIndex}
	gui := legacy.GameSettingsRecord_416590(server.GameSettingsOptionsRecordIndex)
	gui.AllowedArmorMask = 0x34
	guiRecord[server.ServerGUISettingsRecordOffset+server.SettingsArmorMaskOffset] = 0x81
	if got := other.receiveClientDatagram_48EA70(server.HostPlayerIndex, guiRecord[:]); got != 1 {
		t.Fatalf("separate GUI settings returned %d", got)
	}
	if got := gui.AllowedArmorMask; got != 0x34 {
		t.Errorf("separate GUI packet changed the active armor mask to %#x", got)
	}
	if draft := legacy.GameSettingsRecordInWorld_416590(other.srv.Server, server.GameSettingsOptionsRecordIndex); draft.AllowedArmorMask != 0x81 || otherLive.PE32Bytes() != draft.PE32Bytes() {
		t.Errorf("the first separate options packet was not stored and copied to its live record")
	}
	noxServer = other.srv
	if got := legacy.ClientGameSettingsAcquired_4169C0(); got != 1 {
		t.Errorf("separate world acquired settings = %d, want 1", got)
	}
	noxServer = active.srv
	if got := active.receiveClientDatagram_48EA70(server.HostPlayerIndex, guiRecord[:]); got != 1 || gui.AllowedArmorMask != 0x81 {
		t.Errorf("active GUI settings returned %d and set armor mask to %#x", got, gui.AllowedArmorMask)
	}
}
