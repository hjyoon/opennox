package opennox

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"unsafe"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/strman"
	crypt "github.com/opennox/noxcrypt"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func setUpCharacterPickerSaveTest(t *testing.T) string {
	t.Helper()
	oldWindow, oldSaves := characterSelectionWindow_713A08, characterSelectionSaves_713A18
	oldList, oldDetail, oldDescription := characterSelectionList_7139F4, characterSelectionDetailColumn_713A14, characterSelectionDescriptionColumn_713A0C
	oldData, oldStrings, oldFlags := datapath.Data(), strMan, noxflags.GetGame()
	questMode := memmap.PtrUint32(0x5D4594, legacy.QuestModeSelectionOffset_750454)
	questJoin := memmap.PtrUint32(0x5D4594, legacy.QuestJoinSelectionOffset_750458)
	oldQuestMode, oldQuestJoin := *questMode, *questJoin
	*questMode, *questJoin = 0, 0
	// The preview reader checks that the first two save-section entries exist.
	first, next := memmap.PtrUint32(0x587000, 55936), memmap.PtrUint32(0x587000, 55948)
	oldFirst, oldNext := *first, *next
	*first, *next = 1, 1
	t.Cleanup(func() {
		characterSelectionWindow_713A08, characterSelectionSaves_713A18 = oldWindow, oldSaves
		characterSelectionList_7139F4, characterSelectionDetailColumn_713A14, characterSelectionDescriptionColumn_713A0C = oldList, oldDetail, oldDescription
		datapath.SetData(oldData)
		strMan = oldStrings
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
		*questMode, *questJoin = oldQuestMode, oldQuestJoin
		*first, *next = oldFirst, oldNext
	})

	noxflags.ResetGame()
	dataDir := t.TempDir()
	t.Chdir(dataDir)
	datapath.SetData(dataDir)
	strMan = strman.New()
	if err := os.Mkdir(datapath.Save(), 0o755); err != nil {
		t.Fatal(err)
	}
	return datapath.Save()
}

func writeCharacterPickerSavePreview(t *testing.T, path string, flags uint32, minute uint16) {
	t.Helper()
	file, err := cryptfile.OpenFile(path, cryptfile.WriteOnly, crypt.SaveKey)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if err := file.WriteU32(1); err != nil {
		t.Fatal(err)
	}
	file.SectionStart()
	// Version 10 file-info record with empty strings and a Warrior player.
	var preview [49]byte
	binary.LittleEndian.PutUint16(preview[:2], 10)
	binary.LittleEndian.PutUint32(preview[2:6], flags)
	binary.LittleEndian.PutUint16(preview[9:11], 2026)
	binary.LittleEndian.PutUint16(preview[11:13], 1)
	binary.LittleEndian.PutUint16(preview[15:17], 1)
	binary.LittleEndian.PutUint16(preview[19:21], minute)
	if _, err := file.Write(preview[:]); err != nil {
		t.Fatal(err)
	}
	file.SectionEnd()
	if err := file.WriteU32(0); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}

func newCharacterPickerSaveTestWindow(g *gui.GUI) *gui.Window {
	win := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 640, 480, handleCharacterSelection_4A5710)
	win.SetID(500)
	characterSelectionWindow_713A08 = win
	for _, id := range []uint{501, 502, 503} {
		g.NewWindowRaw(win, gui.StatusEnabled, 0, 0, 10, 10, nil).SetID(id)
	}
	list := func() *gui.Window {
		draw := gui.WindowData{Style: gui.StyleScrollListBox}
		return gui.NewScrollListBoxRaw(g, win, gui.StatusEnabled, 0, 0, 200, 300, &draw,
			&gui.ScrollListBoxData{Capacity: 128, LineHeight: 17})
	}
	characterSelectionList_7139F4 = list()
	characterSelectionDetailColumn_713A14 = list()
	characterSelectionDescriptionColumn_713A0C = list()
	return win
}

func TestCharacterPickerSaveRecordLifetime(t *testing.T) {
	saveDir := setUpCharacterPickerSaveTest(t)
	writeCharacterPickerSavePreview(t, filepath.Join(saveDir, "multiplayer.plr"), 2, 0)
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
			oldPicker := newCharacterPickerSaveTestWindow(g)
			populateCharacterSelectionSaves_4A5150()
			oldRecords := characterSelectionSaves_713A18
			if len(oldRecords) != tc.count {
				t.Fatalf("initial records = %d, want %d", len(oldRecords), tc.count)
			}

			oldPicker.Destroy()
			activePicker := newCharacterPickerSaveTestWindow(g)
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

func TestCharacterPickerListAndButtonsUseSameSaves(t *testing.T) {
	for _, tc := range []struct {
		name                            string
		questMode, questJoin            uint32
		questFiles                      int
		addDuringDraw, removeDuringDraw bool
		wantRows                        int
		wantNewEnabled                  bool
	}{
		{name: "multiplayer", questFiles: 15, wantRows: 1, wantNewEnabled: true},
		{name: "no valid quest saves", questMode: 1, wantNewEnabled: true},
		{name: "add fourteenth file", questMode: 1, questFiles: 13, addDuringDraw: true, wantRows: 13, wantNewEnabled: true},
		{name: "remove fourteenth file", questJoin: 1, questFiles: 14, removeDuringDraw: true, wantRows: 14},
		{name: "quest with fifteen saves", questMode: 1, questJoin: 1, questFiles: 15, wantRows: 15},
	} {
		t.Run(tc.name, func(t *testing.T) {
			saveDir := setUpCharacterPickerSaveTest(t)
			*memmap.PtrUint32(0x5D4594, legacy.QuestModeSelectionOffset_750454) = tc.questMode
			*memmap.PtrUint32(0x5D4594, legacy.QuestJoinSelectionOffset_750458) = tc.questJoin
			writeCharacterPickerSavePreview(t, filepath.Join(saveDir, "multiplayer.plr"), 2, 0)
			questPath := func(n int) string {
				return filepath.Join(saveDir, fmt.Sprintf("quest-%02d.PLR", n))
			}
			for i := 1; i <= tc.questFiles; i++ {
				writeCharacterPickerSavePreview(t, questPath(i), 6, uint16(i))
			}
			if err := os.WriteFile(filepath.Join(saveDir, "unreadable.plr"), nil, 0o600); err != nil {
				t.Fatal(err)
			}
			g := gui.NewHigh(nil)
			t.Cleanup(g.DestroyAll)
			window := newCharacterPickerSaveTestWindow(g)
			var changed bool
			characterSelectionList_7139F4.SetMessageProc(func(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
				if _, add := event.(*WindowListAddText); add && !changed {
					switch {
					case tc.addDuringDraw:
						writeCharacterPickerSavePreview(t, questPath(14), 4, 14)
					case tc.removeDuringDraw:
						if err := os.Remove(questPath(14)); err != nil {
							t.Fatal(err)
						}
					}
					changed = true
				}
				return nil
			})
			populateCharacterSelectionSaves_4A5150()
			if !changed && (tc.addDuringDraw || tc.removeDuringDraw) {
				t.Fatal("fixture did not change the save directory after reading the previews")
			}
			for _, button := range []struct {
				id      uint
				enabled bool
			}{{501, tc.wantNewEnabled}, {502, tc.wantRows > 0}, {503, tc.wantRows > 0}} {
				if enabled := window.ChildByID(button.id).GetFlags().IsEnabled(); enabled != button.enabled {
					t.Errorf("button %d enabled = %t, want %t", button.id, enabled, button.enabled)
				}
			}
			saves := characterSelectionSaves_713A18
			if len(saves) != tc.wantRows {
				t.Errorf("selectable records = %d, want %d", len(saves), tc.wantRows)
			}
			for _, column := range []*gui.Window{characterSelectionDetailColumn_713A14, characterSelectionDescriptionColumn_713A0C} {
				if rows := int((*gui.ScrollListBoxData)(column.WidgetData).ItemCount); rows != tc.wantRows {
					t.Errorf("column rows = %d, want %d", rows, tc.wantRows)
				}
				if tc.wantRows > 0 && gui.ScrollListBoxSelection(column) != 0 {
					t.Error("nonempty column did not select row zero")
				}
			}
			if tc.wantRows != 0 && len(saves) != 0 {
				want := "multiplayer.plr"
				if tc.questMode != 0 || tc.questJoin != 0 {
					want = filepath.Base(questPath(tc.questFiles))
				}
				if got := filepath.Base(saves[0].Path()); got != want {
					t.Errorf("first displayed record = %q, want %q", got, want)
				}
			}
		})
	}
}
