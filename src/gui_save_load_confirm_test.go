package opennox

import (
	"testing"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/server"
)

func TestSaveLoadConfirmRejectsUnavailableSlot(t *testing.T) {
	oldList, oldSlots := campaignSaveDateColumn_6DCB84, campaignSaveSlots_6D8588
	t.Cleanup(func() {
		campaignSaveDateColumn_6DCB84, campaignSaveSlots_6D8588 = oldList, oldSlots
	})
	g := gui.NewHigh(nil)
	t.Cleanup(g.DestroyAll)
	win := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 10, 10, nil)
	for _, tc := range []struct {
		name     string
		index    int
		missing  bool
		nilReply bool
	}{
		{name: "missing list", missing: true},
		{name: "nil response", nilReply: true},
		{name: "unselected", index: -1},
		{name: "negative", index: -2},
		{name: "past slots", index: maxSaveSlots},
		{name: "large index", index: 1 << 30},
		{name: "empty first manual slot", index: 1},
		{name: "empty last manual slot", index: maxSaveSlots - 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			campaignSaveSlots_6D8588 = [maxSaveSlots]server.SaveGameInfo{}
			// Selecting an empty manual slot must not fall back to a populated
			// AUTOSAVE. No client or loader is installed in this unit test.
			copy(campaignSaveSlots_6D8588[0].PathBuf[:], "Save/AUTOSAVE/Player.plr")
			before := campaignSaveSlots_6D8588
			calls := 0
			win.SetMessageProc(func(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
				calls++
				a, b := ev.EventArgsC()
				if ev.EventCode() != 0x4014 || a != 0 || b != 0 {
					t.Fatal("load confirmation wrote to the save list")
				}
				if tc.nilReply {
					return nil
				}
				return gui.RawEventResp(uintptr(uint32(int32(tc.index))))
			})
			t.Cleanup(func() { win.SetMessageProc(nil) })
			campaignSaveDateColumn_6DCB84 = win
			if tc.missing {
				campaignSaveDateColumn_6DCB84 = nil
			}
			loadSelectedCampaignSave_46CBD0()
			wantCalls := 1
			if tc.missing {
				wantCalls = 0
			}
			if calls != wantCalls || campaignSaveSlots_6D8588 != before {
				t.Fatalf("rejected selection changed saves or query count: calls=%d, want=%d", calls, wantCalls)
			}
		})
	}
}
