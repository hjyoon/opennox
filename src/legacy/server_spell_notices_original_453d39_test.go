package legacy

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unsafe"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/things"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestServerSpellNoticesOriginal453D39(t *testing.T) {
	type dialog struct {
		Parent, Title, Message string
		Flags                  gui.DialogFlags
	}
	var fixture struct {
		GameExeSHA256 string
		Strings       map[string][]string
		Cases         []struct {
			Name, Missing, ReplaceAt string
			Spell                    *string
			Rows                     []string
			Row                      uint
			RowCount                 *uint16
			Scroll                   uint16
			EmptyTitleSpell          spell.ID
			Mode                     noxflags.GameFlag
			Draft                    uint16
			Internet, OnlineAllowed  bool
			Checked, CheckedAfter    bool
			MaskAfter                [5]uint32
			DirtyAfter, Result       int
			Events                   []string
			Modal                    *dialog
		}
	}
	raw, err := os.ReadFile("testdata/server_spell_notices_original_453d39.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) == 0 {
		t.Fatal("missing original server spell notice cases")
	}

	// The executable captured the notice logic with observed title and rule
	// lookups. Use real spell definitions and Internet rules through the Go
	// button handler so the notice must follow the appropriate restriction.
	dataDir := t.TempDir()
	oldData := datapath.Data("")
	datapath.SetData(dataDir)
	t.Cleanup(func() { datapath.SetData(oldData) })
	defs := []things.Spell{
		{ID: spell.SPELL_ARACHNAPHOBIA.String(), Title: "ArachnophobiaTitle", Flags: things.SpellClassWizard},
		{ID: spell.SPELL_WALL.String(), Title: "WallTitle", Flags: things.SpellClassWizard},
		{ID: spell.SPELL_FIREBALL.String(), Title: "FireballTitle", Flags: things.SpellClassWizard},
	}
	if err := things.WriteSpellsYAML(filepath.Join(dataDir, "spells.yml"), defs); err != nil {
		t.Fatal(err)
	}
	savedWindows, savedModal, savedFont, savedSound := *serverWindows, OpenModalDialog_449A10, SetModalDialogFont_44A360, ClientPlaySoundSpecial
	savedFlags, savedInternet, savedDirty := noxflags.GetGame(), InternetGameFlag_85B7B0(), ServerOptionsDirty_459D60()
	savedRuleSection, savedIndex := legacyWords.mapRuleSectionMode_83C808, ActiveGameSettingsIndex_416580()
	live := (*server.GameSettingsRecord)(selectGameSettingsRecord_4165D0(server.GameSettingsLiveRecordIndex))
	mask := serverSpellFilterMask_6D3984()
	savedLive, savedMask := *live, *mask
	t.Cleanup(func() {
		*serverWindows, OpenModalDialog_449A10, SetModalDialogFont_44A360, ClientPlaySoundSpecial = savedWindows, savedModal, savedFont, savedSound
		noxflags.ResetGame()
		noxflags.SetGame(savedFlags)
		SetInternetGameFlag_85B7B0(savedInternet)
		SetServerOptionsDirty_459D50(savedDirty)
		legacyWords.mapRuleSectionMode_83C808 = savedRuleSection
		*live, *mask = savedLive, savedMask
		selectGameSettingsRecord_4165D0(savedIndex)
	})

	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			catalog := maps.Clone(fixture.Strings)
			delete(catalog, tc.Missing)
			catalog["speltree.c:ArachnophobiaTitle"] = []string{"Arachnophobia"}
			catalog["speltree.c:WallTitle"] = []string{"Wall"}
			catalog["speltree.c:FireballTitle"] = []string{"Fireball"}
			world := useLocalizedVariantTestCatalog(t, serverOptionModeTestCatalog(t, catalog))
			section, _ := alloc.Make([]byte{}, 4)
			file := binfile.NewMemFile(unsafe.Pointer(&section[0]), len(section))
			defer file.Free()
			if err := world.Spells.Read(file, nil, false); err != nil {
				t.Fatal(err)
			}

			if tc.EmptyTitleSpell != 0 {
				def := world.Spells.DefByInd(tc.EmptyTitleSpell)
				if def == nil {
					t.Fatal("missing spell for the empty title")
				}
				def.Title = ""
			}
			title := "Wall"
			if tc.Spell != nil {
				title = *tc.Spell
			}
			spellID := world.Spells.ByTitle(title)
			if spellID == 0 && (tc.Rows == nil || tc.Internet || tc.Checked) {
				t.Fatalf("fixture spell %q is unavailable", title)
			}
			SetInternetGameFlag_85B7B0(0)
			if tc.Internet {
				t.Chdir(t.TempDir())
				rule := "off"
				if tc.OnlineAllowed {
					rule = "on"
				}
				if err := os.WriteFile(internetRuleFilename, []byte(fmt.Sprintf("set spell %s %s\n", spellID, rule)), 0o600); err != nil {
					t.Fatal(err)
				}
				SetInternetGameFlag_85B7B0(1)
			}
			noxflags.ResetGame()
			noxflags.SetGame(noxflags.GameHost | tc.Mode)
			live.GameFlags = tc.Draft
			SetServerOptionsDirty_459D50(0)
			*mask = server.SpellAllowanceMask{}
			if tc.Checked {
				mask.SetAllowed(spellID, true)
			}
			rows := tc.Rows
			if rows == nil {
				rows = []string{title}
			}
			items, freeItems := alloc.MakeHigh([]gui.ScrollListBoxItem{}, len(rows))
			for i, text := range rows {
				items[i].ContentBottom = uint32(11 * (i + 1))
				alloc.StrCopy16(items[i].Text[:], text)
			}
			count := uint16(len(items))
			if tc.RowCount != nil {
				count = *tc.RowCount
			}
			listData, freeList := alloc.New(gui.ScrollListBoxData{})
			*listData = gui.ScrollListBoxData{Items: &items[0], Capacity: uint16(len(items)), ItemCount: count, ScrollOffset: tc.Scroll}
			t.Cleanup(freeItems)
			t.Cleanup(freeList)
			g := gui.NewHigh(nil)
			t.Cleanup(g.DestroyAll)
			root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 100, 100, serverSpellFilterEvent)
			replacement := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 100, 100, nil)
			names := g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 40, 30, nil)
			names.WidgetData = listData.CWidgetData()
			serverWindows.spellFilter, serverWindows.spellNames = root, names
			control := g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 20, 15, nil)
			control.SetID(1120 + tc.Row)
			const unrelatedDrawBit = 0x40
			initialState := uint32(unrelatedDrawBit)
			if tc.Checked {
				initialState |= 4
			}
			control.DrawData().StateFlags = initialState

			wantEvents := slices.Clone(tc.Events)
			var expectedLookups, replaceOnLookup int
			for i, event := range wantEvents {
				if key, ok := strings.CutPrefix(event, "lookup:"); ok {
					expectedLookups++
					if key == tc.ReplaceAt {
						replaceOnLookup = expectedLookups
					}
					wantEvents[i] = "lookup"
				}
			}
			var events []string
			var spellRead, rulesRead bool
			var lookups int
			probe := GetServer()
			GetServer = func() Server {
				// Rejection restores the checkbox before looking up any notice
				// text. Online rule parsing still sees the initial state.
				switch {
				case control.DrawData().StateFlags != initialState:
					lookups++
					events = append(events, "lookup")
					if lookups == replaceOnLookup {
						serverWindows.spellFilter = replacement
					}
				case !spellRead:
					spellRead = true
					events = append(events, "spell:"+title)
				case tc.Internet && !rulesRead:
					rulesRead = true
					events = append(events, "internet rules")
				}
				return probe
			}
			var got *dialog
			OpenModalDialog_449A10 = func(parent *gui.Window, title, message string, flags gui.DialogFlags, confirm, cancel func()) {
				parentNames := map[*gui.Window]string{root: "a", replacement: "b"}
				got = &dialog{parentNames[parent], title, message, flags}
				if confirm != nil || cancel != nil {
					t.Error("spell restriction notice has an unexpected callback")
				}
				events = append(events, "dialog")
			}
			SetModalDialogFont_44A360 = func(font int) { events = append(events, fmt.Sprintf("font:%d", font)) }
			ClientPlaySoundSpecial = func(id sound.ID, volume int) {
				events = append(events, fmt.Sprintf("sound:%d:%d", id, volume))
			}

			event := gui.AsWindowPointerEvent(gui.EventControlActivated, control.C(), 0)
			if result := int(root.DispatchWindowMessage(event).EventRespC()); result != tc.Result {
				t.Errorf("button returned %d, want %d", result, tc.Result)
			}
			if (got == nil) != (tc.Modal == nil) || got != nil && *got != *tc.Modal {
				t.Errorf("notice = %+v, want %+v", got, tc.Modal)
			}
			wantState := uint32(unrelatedDrawBit)
			if tc.CheckedAfter {
				wantState |= 4
			}
			if state, dirty := control.DrawData().StateFlags, ServerOptionsDirty_459D60(); state != wantState || mask.Words != tc.MaskAfter || dirty != tc.DirtyAfter {
				t.Errorf("checkbox, spell mask and dirty flag = %#x, %#x, %d, want %#x, %#x, %d",
					state, mask.Words, dirty, wantState, tc.MaskAfter, tc.DirtyAfter)
			}
			if !slices.Equal(events, wantEvents) {
				t.Errorf("spell button events = %q, want %q", events, wantEvents)
			}
		})
	}
}
