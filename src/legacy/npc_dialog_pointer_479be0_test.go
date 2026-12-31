package legacy

import (
	"image"
	"testing"

	"github.com/opennox/opennox/v1/client/gui"
)

type npcPointerProbe struct {
	gui.RawEvent
	reads int
}

func (p *npcPointerProbe) EventArgsC() (uintptr, uintptr) {
	p.reads++
	return p.RawEvent.EventArgsC()
}

func TestNPCDialogPointerEvents_479BE0(t *testing.T) {
	g := gui.NewHigh(nil)
	t.Cleanup(g.DestroyAll)
	parent := g.NewWindowRaw(nil, gui.StatusEnabled, 10, 20, 120, 140, nil)
	win := g.NewWindowRaw(parent, gui.StatusEnabled, 5, 8, 40, 60, nil)
	win.SetInputProc(handleNPCDialogPointerEvent_479BE0)
	for event := range 22 {
		// game_exe_quest_file_and_dialog.py runs both 00479BE0 and 0046AAB0.
		check := event >= 5 && event <= 15 && event%4 != 0
		for _, pos := range []image.Point{{0, 0}, {15, 28}, {55, 88}, {56, 88}, {65535, 65535}} {
			probe := &npcPointerProbe{RawEvent: gui.RawEvent{Event: event, Arg1: uintptr(pos.X | pos.Y<<16)}}
			if got := gui.EventRespInt(win.DispatchInputEvent(probe)); got != 1 || probe.reads != bool2int(check) {
				t.Fatalf("event %d at %v: result %d coordinate reads %d", event, pos, got, probe.reads)
			}
			if check && win.ContainsScreenPoint(pos) != pos.In(image.Rect(15, 28, 56, 89)) {
				t.Fatalf("event %d: wrong absolute bounds at %v", event, pos)
			}
		}
	}
}
