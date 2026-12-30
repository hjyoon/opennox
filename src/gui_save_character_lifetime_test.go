package opennox

import (
	"os"
	"path/filepath"
	"testing"
	"unsafe"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestCharacterPickerSaveRecordLifetime(t *testing.T) {
	oldWindow, oldSaves := characterSelectionWindow_713A08, characterSelectionSaves_713A18
	oldList, oldDetail, oldDescription := characterSelectionList_7139F4, characterSelectionDetailColumn_713A14, characterSelectionDescriptionColumn_713A0C
	oldData, oldStrings, oldFlags := datapath.Data(), strMan, noxflags.GetGame()
	t.Cleanup(func() {
		characterSelectionWindow_713A08, characterSelectionSaves_713A18 = oldWindow, oldSaves
		characterSelectionList_7139F4, characterSelectionDetailColumn_713A14, characterSelectionDescriptionColumn_713A0C = oldList, oldDetail, oldDescription
		datapath.SetData(oldData)
		strMan = oldStrings
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
	})

	dataDir := t.TempDir()
	t.Chdir(dataDir)
	datapath.SetData(dataDir)
	strMan = strman.New()
	if err := os.Mkdir(datapath.Save(), 0o755); err != nil {
		t.Fatal(err)
	}
	// Even an unreadable character file exercises allocating records for
	// the result of a multiplayer scan.
	if err := os.WriteFile(filepath.Join(datapath.Save(), "unreadable.plr"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name  string
		flags noxflags.GameFlag
		count int
	}{
		{name: "multiplayer", count: 1},
		{name: "campaign", flags: noxflags.GameModeCoop, count: maxSaveSlots},
	} {
		t.Run(tc.name, func(t *testing.T) {
			noxflags.ResetGame()
			noxflags.SetGame(tc.flags)
			g := gui.NewHigh(nil)
			t.Cleanup(g.DestroyAll)
			newPicker := func() *gui.Window {
				win := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 640, 480, handleCharacterSelection_4A5710)
				win.SetID(500)
				characterSelectionWindow_713A08 = win
				list := func() *gui.Window {
					draw := gui.WindowData{Style: gui.StyleScrollListBox}
					return gui.NewScrollListBoxRaw(g, win, gui.StatusEnabled, 0, 0, 200, 300, &draw,
						&gui.ScrollListBoxData{Capacity: maxSaveSlots, LineHeight: 17})
				}
				characterSelectionList_7139F4 = list()
				characterSelectionDetailColumn_713A14 = list()
				characterSelectionDescriptionColumn_713A0C = list()
				return win
			}
			oldPicker := newPicker()
			populateCharacterSelectionSaves_4A5150()
			oldRecords := characterSelectionSaves_713A18
			if len(oldRecords) != tc.count {
				t.Fatalf("initial records = %d, want %d", len(oldRecords), tc.count)
			}

			oldPicker.Destroy()
			activePicker := newPicker()
			populateCharacterSelectionSaves_4A5150()
			g.FreeDestroyed()
			if _, retained := alloc.AllocationSize(unsafe.Pointer(&oldRecords[0])); retained {
				t.Error("replaced records still belong to the manual allocator")
			}
			if characterSelectionWindow_713A08 != activePicker || len(characterSelectionSaves_713A18) != tc.count {
				t.Fatal("destroying the old picker cleared the active picker")
			}

			activePicker.Destroy()
			g.FreeDestroyed()
			if characterSelectionWindow_713A08 != nil || characterSelectionSaves_713A18 != nil {
				t.Error("closing the picker retained its window or save records")
			}
		})
	}
}
