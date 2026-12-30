package legacy

import (
	"encoding/json"
	"fmt"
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
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestServerSpellAllowanceCopy453F70RetainsOverlappingSource(t *testing.T) {
	words := memmap.PtrT[[6]uint32](0x5D4594, serverSpellFilterMaskOffset_6D3984-4)
	previous := *words
	t.Cleanup(func() { *words = previous })
	*words = [6]uint32{1, 3, 5, 7, 9, 11}
	source := (*server.SpellAllowanceMask)(unsafe.Pointer(words))
	storeServerSpellAllowanceMask_453F70(source)
	if got := serverSpellAllowanceMask_453F90().Words; got != ([5]uint32{1, 3, 5, 7, 9}) {
		t.Fatalf("stored mask = %v", got)
	}
}

func TestServerSpellFilterAllOriginal453C50(t *testing.T) {
	// The executable ran both button actions and resolved each title before
	// capturing its resulting mask, refresh, dirty flag and click requests.
	var fixture struct {
		GameExeSHA256 string
		Capacity      uint16
		Cases         []struct {
			Name                        string
			Enable                      bool
			Game                        noxflags.GameFlag
			Draft                       uint16
			Names, Replacement, Lookups []string
			Events                      []string
			RowCount, LimitAfterLookup  *uint16
			Initial, Online             []spell.ID
			EmptyTitleSpell             spell.ID
			Mask                        [5]uint32
		}
	}
	raw, err := os.ReadFile("testdata/server_spell_filter_all_original_453c50.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) == 0 || fixture.Capacity == 0 {
		t.Fatal("missing original spell filter button fixtures")
	}

	dataDir := t.TempDir()
	oldData := datapath.Data("")
	datapath.SetData(dataDir)
	t.Cleanup(func() { datapath.SetData(oldData) })
	if err := things.WriteSpellsYAML(filepath.Join(dataDir, "spells.yml"), []things.Spell{
		{ID: spell.SPELL_ARACHNAPHOBIA.String(), Title: "ArachnophobiaTitle", Flags: things.SpellClassWizard},
		{ID: spell.SPELL_FIREBALL.String(), Title: "FireballTitle", Flags: things.SpellClassWizard},
		{ID: spell.SPELL_WALL.String(), Title: "WallTitle", Flags: things.SpellClassWizard},
	}); err != nil {
		t.Fatal(err)
	}
	world := useLocalizedVariantTestCatalog(t, serverOptionModeTestCatalog(t, map[string][]string{
		"speltree.c:ArachnophobiaTitle": {"Arachnophobia"},
		"speltree.c:FireballTitle":      {"Fireball"},
		"speltree.c:WallTitle":          {"Wall"},
	}))
	t.Cleanup(pushGameSettingsNativeObserver4161E0(&gameSettingsNativeObserver4161E0{World: world}))
	section, _ := alloc.Make([]byte{}, 4)
	file := binfile.NewMemFile(unsafe.Pointer(&section[0]), len(section))
	defer file.Free()
	if err := world.Spells.Read(file, nil, false); err != nil {
		t.Fatal(err)
	}

	probe := GetServer()
	oldWindows, oldSound := *serverWindows, ClientPlaySoundSpecial
	oldFlags, oldInternet, oldDirty := noxflags.GetGame(), InternetGameFlag_85B7B0(), ServerOptionsDirty_459D60()
	oldRuleMode, oldIndex := legacyWords.mapRuleSectionMode_83C808, ActiveGameSettingsIndex_416580()
	live := (*server.GameSettingsRecord)(selectGameSettingsRecord_4165D0(server.GameSettingsLiveRecordIndex))
	mask := serverSpellAllowanceMask_453F90()
	oldGameFlags, oldMask := live.GameFlags, *mask
	t.Cleanup(func() {
		*serverWindows, ClientPlaySoundSpecial = oldWindows, oldSound
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
		SetInternetGameFlag_85B7B0(oldInternet)
		SetServerOptionsDirty_459D50(oldDirty)
		legacyWords.mapRuleSectionMode_83C808 = oldRuleMode
		live.GameFlags, *mask = oldGameFlags, oldMask
		selectGameSettingsRecord_4165D0(oldIndex)
	})

	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			wantOrder := []string{"refresh", "dirty", "click"}
			if len(tc.Events) < len(wantOrder) || !slices.Equal(tc.Events[len(tc.Events)-len(wantOrder):], wantOrder) {
				t.Fatalf("original fixture did not observe refresh, dirty and click in order, got %q", tc.Events)
			}
			noxflags.ResetGame()
			noxflags.SetGame(noxflags.GameHost | tc.Game)
			live.GameFlags = tc.Draft
			SetServerOptionsDirty_459D50(0)
			legacyWords.mapRuleSectionMode_83C808 = 0
			SetInternetGameFlag_85B7B0(0)
			*mask = server.SpellAllowanceMask{}
			for _, id := range tc.Initial {
				mask.SetAllowed(id, true)
			}
			if tc.Online != nil {
				t.Chdir(t.TempDir())
				var rules strings.Builder
				for _, id := range []spell.ID{spell.SPELL_ARACHNAPHOBIA, spell.SPELL_FIREBALL, spell.SPELL_WALL} {
					if !slices.Contains(tc.Online, id) {
						fmt.Fprintf(&rules, "set spell %s off\n", id)
					}
				}
				if err := os.WriteFile(internetRuleFilename, []byte(rules.String()), 0o600); err != nil {
					t.Fatal(err)
				}
				SetInternetGameFlag_85B7B0(1)
			}
			if tc.EmptyTitleSpell != 0 {
				def := world.Spells.DefByInd(tc.EmptyTitleSpell)
				if def == nil {
					t.Fatal("missing spell for the empty title")
				}
				title := def.Title
				def.Title = ""
				t.Cleanup(func() { def.Title = title })
			}

			items, freeItems := alloc.MakeHigh([]gui.ScrollListBoxItem{}, fixture.Capacity)
			replacement, freeReplacement := alloc.MakeHigh([]gui.ScrollListBoxItem{}, fixture.Capacity)
			t.Cleanup(freeItems)
			t.Cleanup(freeReplacement)
			for i, title := range tc.Names {
				items[i].ContentBottom = uint32(10 * (i + 1))
				alloc.StrCopy16(items[i].Text[:], title)
			}
			for i, title := range tc.Replacement {
				replacement[i].ContentBottom = uint32(10 * (i + 1))
				alloc.StrCopy16(replacement[i].Text[:], title)
			}
			count := uint16(len(tc.Names))
			if tc.RowCount != nil {
				count = *tc.RowCount
			}
			listData, freeListData := alloc.New(gui.ScrollListBoxData{})
			t.Cleanup(freeListData)
			*listData = gui.ScrollListBoxData{Items: &items[0], Capacity: fixture.Capacity, ItemCount: count}

			g := gui.NewHigh(nil)
			t.Cleanup(g.DestroyAll)
			root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 100, 100, serverSpellFilterEvent)
			names := g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 40, 30, nil)
			names.WidgetData = listData.CWidgetData()
			serverWindows.spellFilter, serverWindows.spellNames = root, names
			button := g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 20, 15, nil)
			button.SetID(1116)
			if tc.Enable {
				button.SetID(1115)
			}
			checkbox := g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 20, 15, nil)
			checkbox.SetID(1127)
			checkbox.DrawData().StateFlags = 0x44

			var lookups, clicks int
			originalServer := GetServer
			t.Cleanup(func() { GetServer = originalServer })
			GetServer = func() Server {
				// The Internet rule parser sets its section mode before reading spells.
				if legacyWords.mapRuleSectionMode_83C808 == 0 {
					lookups++
					if lookups == 1 && tc.Replacement != nil {
						listData.Items = &replacement[0]
						if tc.LimitAfterLookup != nil {
							listData.Capacity = *tc.LimitAfterLookup
						}
					}
				}
				return probe
			}
			ClientPlaySoundSpecial = func(id sound.ID, volume int) {
				clicks++
				if id != 766 || volume != 100 {
					t.Errorf("click sound = %d at %d, want 766 at 100", id, volume)
				}
				if mask.Words != tc.Mask || !checkbox.Flags.IsHidden() || checkbox.DrawData().StateFlags != 0x40 || ServerOptionsDirty_459D60() != 1 {
					t.Errorf("click preceded the expected state, mask %#x, checkbox hidden %v state %#x, dirty %d",
						mask.Words, checkbox.Flags.IsHidden(), checkbox.DrawData().StateFlags, ServerOptionsDirty_459D60())
				}
			}
			event := gui.AsWindowPointerEvent(gui.EventControlActivated, button.C(), 0)
			if got := root.DispatchWindowMessage(event).EventRespC(); got != 0 {
				t.Errorf("button returned %d, want 0", got)
			}
			if lookups != len(tc.Lookups) || clicks != 1 {
				t.Errorf("title lookups and clicks = %d and %d, want %d and 1", lookups, clicks, len(tc.Lookups))
			}
			if mask.Words != tc.Mask {
				t.Errorf("spell mask = %#x, want %#x", mask.Words, tc.Mask)
			}
		})
	}
}
