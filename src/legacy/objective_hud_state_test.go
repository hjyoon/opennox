package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func TestObjectiveHUDVisibilityUsesOriginalRepeatedShowBehavior(t *testing.T) {
	g := gui.NewHigh(nil)
	t.Cleanup(g.DestroyAll)
	ctf := g.NewWindowRaw(nil, gui.StatusEnabled|gui.StatusHidden, 0, 0, 30, 30, nil)
	flagBall := g.NewWindowRaw(nil, gui.StatusEnabled|gui.StatusHidden, 0, 0, 30, 30, nil)
	state := ctfHUDState_6D39FC()
	oldCTF, oldFlagBall := serverWindows.ctfHUD, serverWindows.flagballHUD
	oldCTFActive, oldFlagBallActive := state.active, legacyWords.flagBallHUDActive_6D3A1C
	t.Cleanup(func() {
		serverWindows.ctfHUD, serverWindows.flagballHUD = oldCTF, oldFlagBall
		state.active, legacyWords.flagBallHUDActive_6D3A1C = oldCTFActive, oldFlagBallActive
	})
	serverWindows.ctfHUD, serverWindows.flagballHUD = ctf, flagBall
	state.active, legacyWords.flagBallHUDActive_6D3A1C = 1, 1

	for _, hud := range []struct {
		name   string
		window *gui.Window
		update func(bool) int32
	}{
		{"CTF", ctf, updateCTFHUDVisibility_455A00},
		{"Flagball", flagBall, updateFlagBallHUDVisibility_455F10},
	} {
		t.Run(hud.name, func(t *testing.T) {
			for i, step := range []struct{ show, hidden bool }{
				{true, false}, {true, true}, {true, false}, {false, true},
			} {
				if result := hud.update(step.show); result != 0 || hud.window.Flags.IsHidden() != step.hidden {
					t.Fatalf("request %d: show=%t returned %d with flags %v", i, step.show, result, hud.window.Flags)
				}
			}
		})
	}
}

func TestObjectiveHUDStatusUsesOriginalByteLocations(t *testing.T) {
	state := ctfHUDState_6D39FC()
	ballState := memmap.PtrUint8(0x5D4594, flagBallHUDStatusOffset_6D3A20)
	oldState, oldBallState, oldGetClient := *state, *ballState, GetClient
	oldCTF, oldFlagBall := serverWindows.ctfHUD, serverWindows.flagballHUD
	t.Cleanup(func() {
		*state, *ballState, GetClient = oldState, oldBallState, oldGetClient
		serverWindows.ctfHUD, serverWindows.flagballHUD = oldCTF, oldFlagBall
	})
	GetClient = nil
	serverWindows.ctfHUD, serverWindows.flagballHUD = nil, nil
	*state = ctfHUDState{active: 1, trackedFlagCount: 2}

	setCTFHUDStatus_455D80(0, server.TeamFlagCarried)
	setCTFHUDStatus_455D80(1, server.TeamFlagDropped)
	setCTFHUDStatus_455D80(16, server.TeamFlagCarried)
	setCTFHUDStatus_455D80(17, server.TeamFlagAtHome)
	if active := memmap.Uint32(0x5D4594, 0x6D39FC-0x5D4594); active != 0x01000001 {
		t.Fatalf("team zero did not write the high byte of the active word: %#08x", active)
	}
	for address, want := range map[uintptr]byte{0x6D3A00: server.TeamFlagDropped, 0x6D3A0F: server.TeamFlagCarried, 0x6D3A10: 2} {
		if got := memmap.Uint8(0x5D4594, address-0x5D4594); got != want {
			t.Fatalf("CTF state byte at %#x = %d, want %d", address, got, want)
		}
	}
	for _, want := range []byte{server.GameBallCarriedByBlue, 3} {
		setFlagBallHUDStatus_456140(want)
		if *ballState != want {
			t.Fatalf("ball status with no HUD = %d, want %d", *ballState, want)
		}
	}
}
