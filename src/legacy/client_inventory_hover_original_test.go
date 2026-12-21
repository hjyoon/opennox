package legacy

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/strman"
	"github.com/opennox/opennox/v1/client"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type originalInventoryHoverCase struct {
	Name, Route, Catalog, Selection string
	X, Y, Scroll                    int32
	State, Journal, Stats, Items    uint8
	Quest, Equipped, BlankZones     bool
	Sharing, Enchant, Button        uint32
	Result                          int32
	Text                            string
	Cell                            [2]int32
	ItemCodes                       [3]uint32
	Lookups                         [][2]string
	ItemCalls                       [][2]int64
}

type originalInventoryHover struct {
	ExecutableSHA256 string
	Zones            [9][4]int32
	Panels           [3][4]int32
	QuestRegions     [2][4]int32
	SpellIDs         [32]uint32
	Enchantments     [6]struct {
		Flag byte
		Key  string
	}
	Cases []originalInventoryHoverCase
}

func readOriginalInventoryHover(t *testing.T) originalInventoryHover {
	t.Helper()
	const path = "testdata/inventory_hover_original_466160_466e20.json"
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var original originalInventoryHover
	if err := json.Unmarshal(data, &original); err != nil {
		t.Fatal(err)
	}
	if original.ExecutableSHA256 != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" ||
		len(original.Cases) != 224 {
		t.Fatal("unexpected inventory hover reference")
	}
	return original
}

func TestInventoryHoverMatchesGAMEEXE_466160_466E20(t *testing.T) {
	original := readOriginalInventoryHover(t)
	entries := make([]strman.Entry, 0, 20)
	seen := make(map[string]bool)
	for _, tc := range original.Cases {
		for _, lookup := range tc.Lookups {
			qualified := lookup[1]
			if !seen[qualified] {
				entries = append(entries, strman.Entry{
					ID: strman.ID(qualified), Vals: []strman.Variant{{Str: "번역 " + qualified}},
				})
				seen[qualified] = true
			}
		}
	}
	data, err := json.Marshal(struct {
		Entries []strman.Entry `json:"entries"`
	}{Entries: entries})
	if err != nil {
		t.Fatal(err)
	}
	catalog := strman.New()
	loaded := weaponHUDTestCatalog(t, string(data))
	missing := weaponHUDTestCatalog(t, `{"entries":[]}`)
	unloaded := strman.New()
	useLocalizedVariantTestCatalog(t, catalog)
	for bit, expected := range original.SpellIDs {
		if id := server.EnchantID(bit).Spell(); uint32(id) != expected {
			t.Errorf("original enchantment bit %d selects spell %d, Go selects %d", bit, expected, id)
		}
	}
	oldTitle := Nox_xxx_spellTitle_424930
	Nox_xxx_spellTitle_424930 = func(id int) (string, bool) {
		if id <= 0 || id >= 137 {
			return "", false
		}
		return fmt.Sprintf("Spell %d", id), true
	}
	t.Cleanup(func() { Nox_xxx_spellTitle_424930 = oldTitle })

	const base = 0x5D4594
	const inventoryData = 0x587000
	zones := memmap.PtrT[[9][4]int32](inventoryData, 0x5A8400-inventoryData)
	panels := memmap.PtrT[[3][4]int32](inventoryData, inventoryDollBoundsOffset_5A8490)
	questRegions := memmap.PtrT[[2][4]int32](base, inventoryExtraLivesBoundsOffset_6D4A68)
	state := memmap.PtrT[[3]uint8](base, inventoryAnimationStateOffset_6D4AA0)
	playerEffects := memmap.PtrUint32(base, inventoryPlayerEnchantmentsOffset_6D7C20)
	itemEffects := memmap.PtrUint32(base, inventoryItemEnchantmentsOffset_6D7C1C)
	cursor := cursorTooltipBuffer_6E0178()
	oldZones, oldPanels, oldQuestRegions, oldState := *zones, *panels, *questRegions, *state
	oldPlayerEffects, oldItemEffects, oldCursor := *playerEffects, *itemEffects, *cursor
	oldSharing := serverKeySharingMode_716624
	oldQuest := noxflags.GetGame() & noxflags.GameModeQuest
	t.Cleanup(func() {
		*zones, *panels, *questRegions, *state = oldZones, oldPanels, oldQuestRegions, oldState
		*playerEffects, *itemEffects, *cursor = oldPlayerEffects, oldItemEffects, oldCursor
		serverKeySharingMode_716624 = oldSharing
		noxflags.UnsetGame(noxflags.GameModeQuest)
		noxflags.SetGame(oldQuest)
	})
	*panels, *questRegions = original.Panels, original.QuestRegions
	for row, item := range original.Enchantments {
		offset := itemEnchantmentRecordOffset(row)
		flag := memmap.PtrUint8(inventoryData, offset+itemEnchantmentFlagField)
		key := memmap.PtrPtr(inventoryData, offset+itemEnchantmentTooltipKeyField)
		oldFlag, oldKey := *flag, *key
		t.Cleanup(func() { *flag, *key = oldFlag, oldKey })
		*flag, *key = item.Flag, unsafe.Pointer(alloc.InternCString(item.Key))
	}

	drawables, free := alloc.New([3]client.Drawable{})
	t.Cleanup(free)
	oldGrid, oldEquipped := *inventoryGrid, inventoryOwner.equipped
	oldCell, oldSelection := savedAlternateWeaponCell(), inventoryAlternateHands.inventoryAlternateSelection
	oldScroll := legacyWords.inventoryPanelScrollY_6D7C04
	oldColumn, oldRow := legacyWords.inventoryClickColumn_6D4A58, legacyWords.inventoryClickRow_6D4A5C
	oldPreviousWord := legacyWords.trapQuickbarTargetY_6D4954
	t.Cleanup(func() {
		*inventoryGrid, inventoryOwner.equipped = oldGrid, oldEquipped
		storeAlternateInventoryCell_6D7BE4(oldCell)
		inventoryAlternateHands.inventoryAlternateSelection = oldSelection
		legacyWords.inventoryPanelScrollY_6D7C04 = oldScroll
		legacyWords.inventoryClickColumn_6D4A58, legacyWords.inventoryClickRow_6D4A5C = oldColumn, oldRow
		legacyWords.trapQuickbarTargetY_6D4954 = oldPreviousWord
	})
	inventoryAlternateHands.inventoryAlternateSelection = inventoryAlternateSelection{}
	oldFactory := clientItemTooltipDepsFactory_4BF050
	t.Cleanup(func() { clientItemTooltipDepsFactory_4BF050 = oldFactory })
	deps := oldFactory()
	deps.scratch = new(uint16)
	deps.initial = alloc.InternCString16("")
	names := [3]string{"방패", "Pouch", "Spare"}
	var itemCalls [][2]int64
	deps.copyText = func(dst, src *uint16) {
		copyLegacyWide(dst, src)
		itemCalls = append(itemCalls, [2]int64{-1, 0})
	}
	deps.prettyName = func(thingType uint32) *uint16 {
		index := int(thingType) - 61
		itemCalls[len(itemCalls)-1] = [2]int64{int64(index), int64(drawables[index].NetCode32)}
		return alloc.InternCString16(names[index])
	}
	clientItemTooltipDepsFactory_4BF050 = func() clientItemTooltipDeps_4BF050 { return deps }
	storeCell := func(row, column int, drawable *client.Drawable, code uint32, count byte) *inventoryCell {
		cell := saveInventoryCell(row, column)
		*cell = inventoryCell{drawable: drawable, codes: [inventoryStackMax]uint32{code, code + 1}, count: count}
		return cell
	}

	for _, tc := range original.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			switch tc.Catalog {
			case "", "loaded":
				catalog.ReplaceWith(loaded)
			case "missing":
				catalog.ReplaceWith(missing)
			case "unloaded":
				catalog.ReplaceWith(unloaded)
			default:
				t.Fatalf("unknown catalog state %q", tc.Catalog)
			}
			*zones = original.Zones
			if tc.BlankZones {
				for i := range zones {
					zones[i] = [4]int32{-1000, -1000, -1000, -1000}
				}
			}
			*state = [3]uint8{tc.State, tc.Journal, tc.Stats}
			*playerEffects, *itemEffects = tc.Enchant, uint32(tc.Items)|0xfedcba00
			noxflags.UnsetGame(noxflags.GameModeQuest)
			if tc.Quest {
				noxflags.SetGame(noxflags.GameModeQuest)
			}
			serverKeySharingMode_716624 = tc.Sharing
			legacyWords.inventoryPanelScrollY_6D7C04 = legacyUint32(tc.Scroll)
			legacyWords.inventoryClickColumn_6D4A58, legacyWords.inventoryClickRow_6D4A5C = 71, 72
			*inventoryGrid = [inventoryRows * inventoryColumns]inventoryCell{}
			for i := range drawables {
				drawables[i] = client.Drawable{TypeIDVal: uint32(61 + i), NetCode32: uint32(100 * (i + 1))}
			}
			inventoryOwner.equipped = [9]*client.Drawable{}
			if tc.Equipped {
				inventoryOwner.equipped[2] = &drawables[0]
			}
			storeCell(0, 0, &drawables[1], 0x120de, 2)
			storeCell(2, 0, &drawables[2], 0x13840, 1)
			storeCell(20, 0, &drawables[2], 0x13840, 1)
			alternate := storeCell(5, 3, &drawables[0], 12345, 1)
			switch tc.Selection {
			case "selected":
			case "zero-count":
				alternate.count = 0
			case "nil-drawable":
				alternate.drawable = nil
			default:
				alternate = nil
			}
			storeAlternateInventoryCell_6D7BE4(alternate)
			SetCursorTooltip_4776B0("keep me")
			itemCalls = itemCalls[:0]
			var result int32
			var text string
			packed := uint32(uint16(tc.X)) | uint32(uint16(tc.Y))<<16
			switch tc.Route {
			case "toggle":
				result = inventoryToggleTooltip_466160()
			case "button":
				result = inventoryPanelButtonTooltip_466E20(tc.Button)
			case "alternate":
				result = inventoryAlternateTooltip_4661D0()
			case "panel":
				result = inventoryPanelTooltip_466620(packed)
			case "status":
				result = inventoryStatusTooltip_4667E0(packed)
			case "direct":
				// The point's Y aliases the output column word as in the PE32 test.
				legacyWords.trapQuickbarTargetY_6D4954 = legacyUint32(tc.X)
				legacyWords.inventoryClickColumn_6D4A58 = legacyUint32(tc.Y)
				point := (*ntype.Point32)(unsafe.Pointer(&legacyWords.trapQuickbarTargetY_6D4954))
				if got := inventoryTooltipText_466660(point); got != nil {
					result, text = 1, alloc.GoString16(got)
				}
			default:
				t.Fatalf("unknown hover route %q", tc.Route)
			}
			if tc.Route != "direct" {
				text = alloc.GoString16(&cursor[0])
			}
			cell := [2]int32{int32(legacyWords.inventoryClickColumn_6D4A58), int32(legacyWords.inventoryClickRow_6D4A5C)}
			codes := [3]uint32{drawables[0].NetCode32, drawables[1].NetCode32, drawables[2].NetCode32}
			if text != tc.Text || result != tc.Result || cell != tc.Cell || codes != tc.ItemCodes || !slices.Equal(itemCalls, tc.ItemCalls) {
				t.Errorf("Go = (%q, %d, %v, %v, %v), GAME.EXE = (%q, %d, %v, %v, %v)",
					text, result, cell, codes, itemCalls, tc.Text, tc.Result, tc.Cell, tc.ItemCodes, tc.ItemCalls)
			}
		})
	}

	alternate := storeCell(5, 3, &drawables[0], 12345, 1)
	storeAlternateInventoryCell_6D7BE4(alternate)
	inventoryAlternateHands.shield = 0x120de
	inventoryAlternateTooltip_4661D0()
	if got := alloc.GoString16(&cursor[0]); got != "방패 / Pouch" {
		t.Errorf("paired secondary tooltip = %q", got)
	}
}
