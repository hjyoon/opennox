package legacy

import (
	"math"
	"testing"

	"github.com/opennox/opennox/v1/common/memmap"
)

func TestClientProgressOverlayReadsFrameOnce_436550(t *testing.T) {
	lastTrigger := memmap.PtrUint32(0x5D4594, progressOverlayTriggerFrameOffset_69A924)
	oldFrame, oldConsole, oldTrigger := gameFrameHook, Nox_gui_console_flagXxx_451410, *lastTrigger
	oldOptions, oldEscape := serverWindows.options, escapeMenuWindow_69DF34
	oldHelp, oldConnection, oldMOTD, oldRank := gameSetupWindows.help, gameSetupWindows.connectionDialog_7131E8, motdRoot, rankRootWindow_6DE794
	t.Cleanup(func() {
		gameFrameHook, Nox_gui_console_flagXxx_451410, *lastTrigger = oldFrame, oldConsole, oldTrigger
		serverWindows.options, escapeMenuWindow_69DF34 = oldOptions, oldEscape
		gameSetupWindows.help, gameSetupWindows.connectionDialog_7131E8, motdRoot, rankRootWindow_6DE794 = oldHelp, oldConnection, oldMOTD, oldRank
	})
	serverWindows.options, escapeMenuWindow_69DF34 = nil, nil
	gameSetupWindows.help, gameSetupWindows.connectionDialog_7131E8, motdRoot, rankRootWindow_6DE794 = nil, nil, nil, nil

	for _, tc := range []struct {
		name       string
		frame      uint32
		trigger    uint32
		console    int
		visible    bool
		newTrigger uint32
	}{
		{name: "initial frame", frame: 2, trigger: 0, visible: true, newTrigger: 2},
		{name: "console opened", frame: 21, trigger: 10, console: 1, visible: true, newTrigger: 21},
		{name: "closing frame", frame: 22, trigger: 21, visible: true, newTrigger: 21},
		{name: "past closing frame", frame: 23, trigger: 21, newTrigger: 21},
		{name: "closing frame wraps", frame: 0, trigger: math.MaxUint32, visible: true, newTrigger: math.MaxUint32},
	} {
		t.Run(tc.name, func(t *testing.T) {
			*lastTrigger = tc.trigger
			Nox_gui_console_flagXxx_451410 = func() int { return tc.console }
			clockReads := uint32(0)
			gameFrameHook = func() uint32 {
				frame := tc.frame + clockReads
				clockReads++
				return frame
			}
			if got := progressOverlayVisible_436550(); got != tc.visible || clockReads != 1 || *lastTrigger != tc.newTrigger {
				t.Errorf("visible=%t, frame reads=%d, trigger=%d, want %t, 1, %d",
					got, clockReads, *lastTrigger, tc.visible, tc.newTrigger)
			}
		})
	}
}
