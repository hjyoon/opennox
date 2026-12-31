package legacy

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/things"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestAdvancedServerRefreshTarget_4BDFC4(t *testing.T) {
	previousRoot, previousTab := advancedServerWindow, advancedServerTabIndex
	previousWindows := *serverWindows
	equipmentKind := &legacyWords.serverEquipmentFilterArmorSelected_6D3968
	counts := memmap.PtrT[[2]uint32](0x5D4594, serverEquipmentFilterRowCountsOffset_6D3974)
	spells, weapons, armor := serverSpellAllowanceMask_453F90(), serverWeaponAllowanceMask_453600(), serverArmorFilterMask_6D3964()
	previousKind, previousCounts := *equipmentKind, *counts
	previousSpells, previousWeapons, previousArmor := *spells, *weapons, *armor
	t.Cleanup(func() {
		advancedServerWindow, advancedServerTabIndex = previousRoot, previousTab
		*serverWindows, *equipmentKind, *counts = previousWindows, previousKind, previousCounts
		*spells, *weapons, *armor = previousSpells, previousWeapons, previousArmor
	})

	g := gui.NewHigh(nil)
	t.Cleanup(g.DestroyAll)
	root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 200, 100, nil)
	serverWindows.spellFilter = g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 100, 100, nil)
	serverWindows.objectFilter = g.NewWindowRaw(root, gui.StatusEnabled, 100, 0, 100, 100, nil)
	serverWindows.spellNames = g.NewWindowRaw(serverWindows.spellFilter, gui.StatusEnabled, 0, 0, 100, 60, nil)
	serverWindows.objectList = g.NewWindowRaw(serverWindows.objectFilter, gui.StatusEnabled, 0, 0, 100, 60, nil)
	spellBox := g.NewWindowRaw(serverWindows.spellFilter, gui.StatusEnabled, 0, 60, 20, 20, nil)
	spellBox.SetID(1120)
	equipmentBox := g.NewWindowRaw(serverWindows.objectFilter, gui.StatusEnabled, 0, 60, 20, 20, nil)
	equipmentBox.SetID(1520)
	*counts = [2]uint32{3, 3}

	settings := &server.GameSettingsRecord{
		AllowedSpellMask:  server.SpellAllowanceMask{Words: [5]uint32{1, 2, 3, 4, 5}},
		AllowedWeaponMask: server.WeaponAllowanceMaskFromWord(1 << 2),
		AllowedArmorMask:  1 << 30,
	}
	for _, opened := range []bool{false, true} {
		for tab := range uint32(4) {
			advancedServerWindow, advancedServerTabIndex = nil, tab
			if opened {
				advancedServerWindow = root
			}
			*equipmentKind = legacyUint32(bool2int(tab == 3))
			spellBox.SetHidden(false)
			spellBox.DrawData().StateFlags = 4
			equipmentBox.SetHidden(true)
			equipmentBox.DrawData().StateFlags = 0

			*spells, *weapons, *armor = settings.AllowedSpellMask, settings.AllowedWeaponMask, settings.AllowedArmorMask
			if refreshOpenAdvancedServerOptions_4BDF70(nil) != 0 ||
				*spells != settings.AllowedSpellMask || *weapons != settings.AllowedWeaponMask || *armor != settings.AllowedArmorMask ||
				spellBox.GetFlags().Has(gui.StatusHidden) || !equipmentBox.GetFlags().Has(gui.StatusHidden) {
				t.Fatalf("open=%t tab=%d: missing settings changed the filters or a panel", opened, tab)
			}
			*spells, *weapons, *armor = server.SpellAllowanceMask{}, server.WeaponAllowanceMask{}, 0

			wantSpellRefresh := opened && tab == 1
			wantEquipmentRefresh := opened && tab >= 2
			wantResult := int32(0)
			if opened && tab == 2 {
				wantResult = 4 // Bit 2 is allowed by the newly applied weapon mask.
			}
			if got := refreshOpenAdvancedServerOptions_4BDF70(settings); got != wantResult {
				t.Fatalf("open=%t tab=%d: refresh returned %d, want %d", opened, tab, got, wantResult)
			}
			if spellBox.GetFlags().Has(gui.StatusHidden) != wantSpellRefresh ||
				equipmentBox.GetFlags().Has(gui.StatusHidden) == wantEquipmentRefresh {
				t.Fatalf("open=%t tab=%d: refresh changed the wrong panel", opened, tab)
			}
			if opened {
				if *spells != settings.AllowedSpellMask || *weapons != settings.AllowedWeaponMask || *armor != settings.AllowedArmorMask {
					t.Fatalf("tab=%d: refresh did not apply the three settings fields", tab)
				}
			} else if *spells != (server.SpellAllowanceMask{}) || *weapons != (server.WeaponAllowanceMask{}) || *armor != 0 {
				t.Fatalf("tab=%d: refresh changed filters without an open window", tab)
			}
		}
	}
}

func TestServerFilterRefreshOriginal453750(t *testing.T) {
	// GAME.EXE ran the refresh routines, the shared first-visible-row routine,
	// and the window operations with actual equipment and spell ID masks.
	var fixture struct {
		GameExeSHA256         string
		WeaponMask, ArmorMask uint32
		AllowedSpell          spell.ID
		Cases                 []struct {
			Name, Family       string
			RowCount, Scroll   uint16
			Armor              bool
			Counts             [2]uint32
			Bottoms            []uint32
			Names, Replacement []string
			Lookups            []string
			Result             int32
			Panels             map[string]struct {
				Hidden     []int
				StateFlags [14]uint32
			}
		}
	}
	raw, err := os.ReadFile("testdata/server_filter_refresh_original_453750.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) == 0 {
		t.Fatal("missing original server filter refresh cases")
	}

	dataDir := t.TempDir()
	oldData := datapath.Data("")
	datapath.SetData(dataDir)
	t.Cleanup(func() { datapath.SetData(oldData) })
	if err := things.WriteSpellsYAML(filepath.Join(dataDir, "spells.yml"), []things.Spell{
		{ID: spell.SPELL_FIREBALL.String(), Title: "FireballTitle", Flags: things.SpellClassWizard},
		{ID: spell.SPELL_WALL.String(), Title: "WallTitle", Flags: things.SpellClassWizard},
	}); err != nil {
		t.Fatal(err)
	}
	world := useLocalizedVariantTestCatalog(t, serverOptionModeTestCatalog(t, map[string][]string{
		"speltree.c:FireballTitle": {"Fireball"},
		"speltree.c:WallTitle":     {"Wall"},
	}))
	section, _ := alloc.Make([]byte{}, 4)
	file := binfile.NewMemFile(unsafe.Pointer(&section[0]), len(section))
	defer file.Free()
	if err := world.Spells.Read(file, nil, false); err != nil {
		t.Fatal(err)
	}
	if world.Spells.ByTitle("Fireball") != fixture.AllowedSpell || world.Spells.ByTitle("Wall") != spell.SPELL_WALL {
		t.Fatal("fixture spell titles are unavailable")
	}
	probe := GetServer()
	weapon, armor, spells := serverWeaponAllowanceMask_453600(), serverArmorFilterMask_6D3964(), serverSpellAllowanceMask_453F90()
	counts := memmap.PtrT[[2]uint32](0x5D4594, serverEquipmentFilterRowCountsOffset_6D3974)
	originalWeapon, originalArmor, originalSpells, originalCounts := *weapon, *armor, *spells, *counts
	originalKind, originalWindows := legacyWords.serverEquipmentFilterArmorSelected_6D3968, *serverWindows
	t.Cleanup(func() {
		*weapon, *armor, *spells, *counts = originalWeapon, originalArmor, originalSpells, originalCounts
		legacyWords.serverEquipmentFilterArmorSelected_6D3968, *serverWindows = originalKind, originalWindows
	})
	*weapon = server.WeaponAllowanceMaskFromWord(fixture.WeaponMask)
	*armor, *spells = fixture.ArmorMask, server.SpellAllowanceMask{}
	spells.SetAllowed(fixture.AllowedSpell, true)

	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			panel, list := &serverWindows.objectFilter, &serverWindows.objectList
			refresh, firstID := refreshServerObjectFilter_453750, uint(1520)
			switch tc.Family {
			case "equipment":
			case "spells":
				panel, list = &serverWindows.spellFilter, &serverWindows.spellNames
				refresh, firstID = refreshServerSpellFilter_454120, 1120
			default:
				t.Fatalf("unknown filter family %q", tc.Family)
			}
			*counts = tc.Counts
			legacyWords.serverEquipmentFilterArmorSelected_6D3968 = legacyUint32(bool2int(tc.Armor))
			g := gui.NewHigh(nil)
			t.Cleanup(g.DestroyAll)
			roots := make(map[string]*gui.Window)
			controls := make(map[string][14]*gui.Window)
			for _, side := range []string{"a", "b"} {
				root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 200, 200, nil)
				roots[side] = root
				var boxes [14]*gui.Window
				for i := range boxes {
					box := g.NewWindowRaw(root, gui.StatusEnabled, 0, i*10, 15, 10, nil)
					box.SetID(firstID + uint(i))
					box.SetHidden(i%2 != 0)
					box.DrawData().StateFlags = uint32(0x44 + 8*i)
					boxes[i] = box
				}
				controls[side] = boxes
			}

			const capacity = 40
			items, freeItems := alloc.MakeHigh([]gui.ScrollListBoxItem{}, capacity)
			t.Cleanup(freeItems)
			for i := range int(tc.RowCount) {
				items[i].ContentBottom = uint32(11 * (i + 1))
			}
			for i, bottom := range tc.Bottoms {
				items[i].ContentBottom = bottom
			}
			for i, name := range tc.Names {
				alloc.StrCopy16(items[i].Text[:], name)
			}
			replacement, freeReplacement := alloc.MakeHigh([]gui.ScrollListBoxItem{}, capacity)
			t.Cleanup(freeReplacement)
			copy(replacement, items)
			for i, name := range tc.Replacement {
				alloc.StrCopy16(replacement[i].Text[:], name)
			}
			data, freeData := alloc.New(gui.ScrollListBoxData{})
			*data = gui.ScrollListBoxData{
				Items: &items[0], Capacity: capacity, ItemCount: tc.RowCount, ScrollOffset: tc.Scroll,
			}
			t.Cleanup(freeData)
			win := g.NewWindowRaw(roots["a"], gui.StatusEnabled, 0, 0, 30, 30, nil)
			win.WidgetData = data.CWidgetData()
			*list, *panel = win, roots["a"]

			var lookups int
			previousServer := GetServer
			t.Cleanup(func() { GetServer = previousServer })
			GetServer = func() Server {
				lookups++
				if lookups == 1 && tc.Replacement != nil {
					*panel, data.Items = roots["b"], &replacement[0]
				}
				return probe
			}

			if got := refresh(); got != tc.Result {
				t.Errorf("result = %#x, want %#x", got, tc.Result)
			}
			if lookups != len(tc.Lookups) {
				t.Errorf("spell lookups = %d, want %q", lookups, tc.Lookups)
			}
			for side, boxes := range controls {
				var hidden []int
				var flags [14]uint32
				for i, box := range boxes {
					if box.Flags.IsHidden() {
						hidden = append(hidden, i)
					}
					flags[i] = box.DrawData().StateFlags
				}
				want := tc.Panels[side]
				if !slices.Equal(hidden, want.Hidden) || flags != want.StateFlags {
					t.Errorf("panel %s hidden = %v and draw flags = %x, want %v and %x", side, hidden, flags, want.Hidden, want.StateFlags)
				}
			}
		})
	}
}
