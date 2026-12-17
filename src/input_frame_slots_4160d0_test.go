package opennox

import (
	"testing"

	"github.com/opennox/libs/client/keybind"

	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestLegacyInputFrameSlots4160D0(t *testing.T) {
	oldServer, oldSlots, oldEvents := noxServer, legacyInputSlotFrames_62EFD8, keybindEventFrames
	t.Cleanup(func() { noxServer, legacyInputSlotFrames_62EFD8, keybindEventFrames = oldServer, oldSlots, oldEvents })
	noxServer = &Server{Server: new(server.Server)}
	keybindEventFrames = make(map[keybind.Event]uint32)
	clearInputSlotFrames_416190()

	noxServer.SetFrame(14)
	if legacy.LegacyInputSlotFrameDiffers_416120(24) || legacy.LegacyInputSlotElapsed_4160F0(255, 0) {
		t.Error("the original ignores input slots outside the 24-entry table")
	}
	// GAME.EXE reads the low byte of the slot and the low DWORD of the frame.
	legacy.SetLegacyInputSlotFrame_416150(0x117, -16)
	if !legacy.LegacyInputSlotFrameDiffers_416120(23) || legacy.LegacyInputSlotElapsed_4160F0(23, 30) || !legacy.LegacyInputSlotElapsed_4160F0(23, 29) {
		t.Error("stored frame should wrap to exactly 30 elapsed ticks")
	}
	legacy.MarkLegacyInputSlotFrame_4160D0(23)
	if legacy.LegacyInputSlotFrameDiffers_416120(23) || legacy.LegacyInputSlotElapsed_4160F0(23, 0) {
		t.Error("marking a slot should store the current game frame")
	}
	legacy.ClearLegacyInputSlotFrame_416170(0x117)
	if !legacy.LegacyInputSlotElapsed_4160F0(23, 13) {
		t.Error("clearing a slot should restore frame zero")
	}

	legacy.MarkLegacyInputSlotFrame_4160D0(0)
	legacy.MarkLegacyInputSlotFrame_4160D0(23)
	markKeybindEventFrame(keybind.EventTrapDrop)
	clearInputSlotFrames_416190()
	if !legacy.LegacyInputSlotElapsed_4160F0(0, 13) || !legacy.LegacyInputSlotElapsed_4160F0(23, 13) || len(keybindEventFrames) != 0 {
		t.Error("reset should clear the original slot table and the OpenNox extension timers")
	}
}
