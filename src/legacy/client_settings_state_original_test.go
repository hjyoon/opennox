package legacy

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"github.com/opennox/libs/noxnet/netmsg"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

func TestClientSettingsStateAgainstGAMEEXE(t *testing.T) {
	var fixture struct {
		GameExeSHA256 string `json:"game_exe_sha256"`
		Transitions   []struct {
			Before, Written, Returned, After uint32
			InitialRead                      uint32 `json:"initial_read"`
		}
		GUIPackets []struct {
			Before, After uint32
			Index         byte
			Size          int
			Live, Options string
		} `json:"gui_packets"`
		Snapshots []struct {
			Name           string
			Host           bool
			WireOffset     int    `json:"wire_offset"`
			LiveOffset     int    `json:"live_offset"`
			PriorChanged   uint32 `json:"prior_changed"`
			Changed        uint32
			Size           int
			Live, Snapshot string
		}
	}
	data, err := os.ReadFile("testdata/client_settings_state_original.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.GameExeSHA256 != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" ||
		len(fixture.Transitions) != 36 || len(fixture.GUIPackets) != 12 || len(fixture.Snapshots) != 6 {
		t.Fatal("unexpected GAME.EXE settings state reference")
	}

	live := clientSettingsRecordBytes(server.GameSettingsLiveRecordIndex)
	options := clientSettingsRecordBytes(server.GameSettingsOptionsRecordIndex)
	snapshot := clientPreviousGameSettings_6F97D8[:]
	oldLive, oldOptions := bytes.Clone(live), bytes.Clone(options)
	oldSnapshot := clientPreviousGameSettings_6F97D8
	oldWord, oldChanged := ClientGameSettingsAcquired_4169C0(), legacyWords.clientGameSettingsChanged_6F9814
	oldTimer, oldFlags := matchTimerEnabledNative_40A220(), noxflags.GetGame()
	oldOptionsWindow, oldRosterWindow := serverWindows.options, serverWindows.players
	oldSpell := *serverSpellFilterMask_6D3984()
	oldWeapon := *serverWeaponFilterMask_6D3960()
	oldArmor := *serverArmorFilterMask_6D3964()
	oldGameServer, oldConnected := GetServer, Nox_client_isConnected
	t.Cleanup(func() {
		copy(live, oldLive)
		copy(options, oldOptions)
		clientPreviousGameSettings_6F97D8 = oldSnapshot
		SetClientGameSettingsAcquired_4169D0(oldWord)
		legacyWords.clientGameSettingsChanged_6F9814 = oldChanged
		noxflags.ResetGame()
		setMatchTimerEnabledNative_40A1F0(oldTimer)
		noxflags.SetGame(oldFlags)
		serverWindows.options, serverWindows.players = oldOptionsWindow, oldRosterWindow
		*serverSpellFilterMask_6D3984() = oldSpell
		*serverWeaponFilterMask_6D3960() = oldWeapon
		*serverArmorFilterMask_6D3964() = oldArmor
		GetServer, Nox_client_isConnected = oldGameServer, oldConnected
	})
	noxflags.ResetGame()
	serverWindows.options, serverWindows.players = nil, nil
	world := &netClientSendTestServer{srv: &server.Server{}}
	GetServer = func() Server { return world }
	Nox_client_isConnected = func() bool { return false }

	for _, tc := range fixture.Transitions {
		t.Run(fmt.Sprintf("word/%#x to %#x", tc.Before, tc.Written), func(t *testing.T) {
			SetClientGameSettingsAcquired_4169D0(tc.Before)
			if got := ClientGameSettingsAcquired_4169C0(); got != tc.InitialRead {
				t.Fatalf("initial word = %#x, original %#x", got, tc.InitialRead)
			}
			returned := SetClientGameSettingsAcquired_4169D0(tc.Written)
			if after := ClientGameSettingsAcquired_4169C0(); returned != tc.Returned || after != tc.After {
				t.Fatalf("returned %#x, stored %#x; original %#x, %#x", returned, after, tc.Returned, tc.After)
			}
		})
	}

	for _, tc := range fixture.GUIPackets {
		t.Run(fmt.Sprintf("gui record %d/word %#x", tc.Index, tc.Before), func(t *testing.T) {
			SetClientGameSettingsAcquired_4169D0(tc.Before)
			copy(live, bytes.Repeat([]byte{0x11}, len(live)))
			copy(options, bytes.Repeat([]byte{0x55}, len(options)))
			const op = netmsg.MSG_UPDATE_GUI_GAME_SETTINGS
			packet := [server.ServerGUISettingsPacketSize]byte{byte(op), tc.Index}
			record := packet[server.ServerGUISettingsRecordOffset:]
			for i := range record {
				record[i] = byte(0x80 + i)
			}
			record[server.SettingsModeFlagsOffset] = 0x15
			size := Nox_xxx_netOnPacketRecvCli_48EA70_switch(0, op, packet[:])
			if word := ClientGameSettingsAcquired_4169C0(); size != tc.Size || word != tc.After {
				t.Fatalf("consumed %d, acquired %#x; original %d, %#x", size, word, tc.Size, tc.After)
			}
			if hex.EncodeToString(live) != tc.Live || hex.EncodeToString(options) != tc.Options {
				t.Errorf("live %x, options %x; original %s, %s", live, options, tc.Live, tc.Options)
			}
		})
	}

	for _, tc := range fixture.Snapshots {
		t.Run(tc.Name, func(t *testing.T) {
			noxflags.ResetGame()
			if tc.Host {
				noxflags.SetGame(noxflags.GameHost)
			}
			for i := range snapshot {
				snapshot[i] = byte(i)
			}
			copy(live, snapshot)
			legacyWords.clientGameSettingsChanged_6F9814 = legacyUint32(tc.PriorChanged)

			const op = netmsg.MSG_GAME_SETTINGS_2
			packet := [server.GameSettingsDetailsPacketSize]byte{byte(op)}
			copy(packet[server.GameSettingsDetailsNameOffset:], "New Room")
			const maskStart, maskEnd = server.SettingsSpellMaskOffset, server.SettingsModeFlagsOffset
			wire := packet[server.GameSettingsDetailsSpellMaskOffset:server.GameSettingsDetailsRemainingMillisOffset]
			copy(wire, snapshot[maskStart:maskEnd])
			if tc.LiveOffset >= 0 {
				live[maskStart+tc.LiveOffset] ^= 0x80
			}
			if tc.WireOffset >= 0 {
				wire[tc.WireOffset] ^= 0x80
			}

			size := Nox_xxx_netOnPacketRecvCli_48EA70_switch(0, op, packet[:])
			if changed := uint32(legacyWords.clientGameSettingsChanged_6F9814); size != tc.Size || changed != tc.Changed {
				t.Fatalf("consumed %d, changed %d; original %d, %d", size, changed, tc.Size, tc.Changed)
			}
			if hex.EncodeToString(live) != tc.Live || hex.EncodeToString(snapshot) != tc.Snapshot {
				t.Errorf("live %x, snapshot %x; original %s, %s", live, snapshot, tc.Live, tc.Snapshot)
			}
		})
	}
}
