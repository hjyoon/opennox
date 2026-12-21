package legacy

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type tooltipLocalizedKey struct {
	Name string
	Line int
}

func TestClientItemTooltipMatchesOriginalTextAndLogicRNG_4BF050(t *testing.T) {
	var reference struct {
		ExecutableSHA256 string
		Cases            []struct {
			Kind              string
			Language          int
			VariantCount      int
			CatalogLoaded     bool
			InitialRNG        int
			NextRNG           int
			ObjectClass       uint32
			Subclass          uint32
			EntryID           uint32
			StoredEntryID     uint32
			Modifiers         uint8
			EmptyDescriptions bool
			Text              string
			Pointer           string
			Requests          [][4]byte
			Keys              []tooltipLocalizedKey
			EquipmentLookups  []string
		}
	}
	data, err := os.ReadFile("testdata/client_item_tooltip_original_4bf050.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &reference); err != nil {
		t.Fatal(err)
	}
	if reference.ExecutableSHA256 != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" || len(reference.Cases) != 78 {
		t.Fatal("unexpected GAME.EXE tooltip reference")
	}

	active := strman.New()
	world := useLocalizedVariantTestCatalog(t, active)
	unloaded := strman.New()
	catalogs := make(map[int]*strman.StringManager)
	for _, count := range []int{0, 1, 3} {
		catalogs[count] = tooltipTestCatalog(t, count)
	}
	for i, tc := range reference.Cases {
		t.Run(fmt.Sprintf("%02d-%s-language-%d", i, tc.Kind, tc.Language), func(t *testing.T) {
			if tc.CatalogLoaded {
				active.ReplaceWith(catalogs[tc.VariantCount])
			} else {
				active.ReplaceWith(unloaded)
			}
			world.Rand.Logic.Reset(tc.InitialRNG)
			world.Rand.Other.Reset(137)
			f := newTooltipFixture4BF050(t)
			f.dr.ObjClass, f.dr.ObjSubClass = object.Class(tc.ObjectClass), object.SubClass(tc.Subclass)
			f.dr.TypeIDVal, f.dr.NetCode32 = 17, 0x1234
			if f.dr.Class().Has(object.ClassInfoBook) {
				*f.dr.BookEntryIDWord() = tc.EntryID
			}

			var keys []tooltipLocalizedKey
			var lookups []string
			var packets [][4]byte
			deps := clientItemTooltipDepsFactory_4BF050()
			f.d.language = func() int { return tc.Language }
			f.d.loadString = func(name string, line int) *uint16 {
				keys = append(keys, tooltipLocalizedKey{Name: name, Line: line})
				return deps.loadString(name, line)
			}
			title := func(uint32) *uint16 { return alloc.InternCString16("TITLE") }
			f.d.spellTitle, f.d.creatureName, f.d.abilityName = title, title, title
			f.d.unitCode = deps.unitCode
			f.d.send = func(recipient int, packet []byte, related *server.Object, removeIfDisconnected int) int {
				if recipient != 31 || related != nil || removeIfDisconnected != 1 || len(packet) != 4 {
					t.Fatalf("book request = %d/%x/%p/%d", recipient, packet, related, removeIfDisconnected)
				}
				packets = append(packets, [4]byte(packet))
				return 1
			}
			var definition *server.Modifier
			if tc.Kind == "equipment" {
				definition = &server.Modifier{DescriptionPtr: alloc.InternCString16("BASE")}
				item := f.dr.UnionItem()
				fields := [4]*unsafe.Pointer{&item.EffectivenessModifier, &item.MaterialModifier, &item.FirstEnchantment, &item.SecondEnchantment}
				for slot, field := range fields {
					if tc.Modifiers&(1<<slot) == 0 {
						continue
					}
					text := string("ABCD"[slot])
					if tc.EmptyDescriptions {
						text = ""
					}
					*field = f.modifier(text, text, "identification-only text").C()
				}
			}
			f.d.weaponDef = func(uint32) *server.Modifier { lookups = append(lookups, "weapon"); return definition }
			f.d.armorDef = func(uint32) *server.Modifier { lookups = append(lookups, "armor"); return definition }
			if tc.Kind == "nil" {
				f.dr = nil
			}
			got := f.run()
			if text := alloc.GoString16(got); text != tc.Text || (got == f.d.scratch) != (tc.Pointer == "scratch") {
				t.Errorf("tooltip = %q at %p, original %q in %s", text, got, tc.Text, tc.Pointer)
			}
			if logic, other := world.Rand.Logic.Index(), world.Rand.Other.Index(); logic != tc.NextRNG || other != 137 {
				t.Errorf("random indices = %d/%d, original %d/137", logic, other, tc.NextRNG)
			}
			if !slices.Equal(keys, tc.Keys) || !slices.Equal(lookups, tc.EquipmentLookups) || !slices.Equal(packets, tc.Requests) {
				t.Errorf("keys = %v, equipment = %v, packets = %x, original %v/%v/%x", keys, lookups, packets, tc.Keys, tc.EquipmentLookups, tc.Requests)
			}
			if f.dr != nil && f.dr.Class().Has(object.ClassInfoBook) && *f.dr.BookEntryIDWord() != tc.StoredEntryID {
				t.Errorf("book cache = %d, original %d", *f.dr.BookEntryIDWord(), tc.StoredEntryID)
			}
		})
	}
}

func tooltipTestCatalog(t *testing.T, count int) *strman.StringManager {
	t.Helper()
	var catalog struct {
		Entries []strman.Entry `json:"entries"`
	}
	if count != 0 {
		for _, key := range []string{"BookOf", "LoreScroll", "NoArmsInfo"} {
			entry := strman.Entry{ID: strman.ID("ToolTip.c:" + key)}
			for i := range count {
				text := fmt.Sprintf("%s-%d", key, i)
				if key == "NoArmsInfo" {
					text = fmt.Sprintf("No info %d: %%S", i)
				}
				entry.Vals = append(entry.Vals, strman.Variant{Str: text})
			}
			catalog.Entries = append(catalog.Entries, entry)
		}
	}
	data, err := json.Marshal(catalog)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "tooltip.csf.json")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	sm := strman.New()
	if err := sm.ReadJSON(path); err != nil {
		t.Fatal(err)
	}
	return sm
}
