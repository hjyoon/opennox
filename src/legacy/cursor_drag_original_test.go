package legacy

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/object"
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
)

type cursorDragTestClient struct {
	Client
	core client.Client
}

type inventoryDragRestoreClient struct {
	cursorDragTestClient
	allocateDrawable func(int) *client.Drawable
}

func (c *inventoryDragRestoreClient) NewDrawableForThing_45A240(typeID int) *client.Drawable {
	return c.allocateDrawable(typeID)
}

func TestInventoryDragFallbackReloadsOriginalItem_467CD0(t *testing.T) {
	var reference struct {
		RestoreCases []struct {
			ReplaceAfterPlace  bool
			ReplaceAfterPickup bool
			Events             []struct {
				PlaceType  int
				PickupType int
				PickupCode uint32
				Charges    uint32
				FindCode   uint32
			}
		}
	}
	data, err := os.ReadFile("testdata/cursor_drag_original_467cd0_478000.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &reference); err != nil {
		t.Fatal(err)
	}
	if len(reference.RestoreCases) != 4 {
		t.Fatal("unexpected GAME.EXE inventory restoration reference")
	}
	npcReflectLegacyServer4E17B0(t)
	oldClient, oldConsole, oldFrame, oldFPS := GetClient, GetConsole, gameFrameHook, gameFPSHook
	oldGrid, oldEquipment, oldItem := inventoryGrid, inventoryOwner.equipped, clientInventoryDragged
	oldColumn, oldRow := legacyWords.inventoryClickColumn_6D4A58, legacyWords.inventoryClickRow_6D4A5C
	oldEquipped, oldScroll := legacyWords.inventoryDraggingEquippedItem_6D4A94, legacyWords.inventorySavedGridScrollY_6D7C08
	oldMessageIndex, oldMessageSources := clientItemStorageNative.newestCenterMessageSlot_69DF1C, centerMessageSources
	var oldMessages [centerMessageSlotCount]centerMessageSlot
	for i := range oldMessages {
		oldMessages[i] = *centerMessageSlotAt_69D790(centerMessageMemory, uint32(i))
	}
	t.Cleanup(func() {
		GetClient, GetConsole, gameFrameHook, gameFPSHook = oldClient, oldConsole, oldFrame, oldFPS
		inventoryGrid, inventoryOwner.equipped = oldGrid, oldEquipment
		setInventoryDragged(oldItem)
		legacyWords.inventoryClickColumn_6D4A58, legacyWords.inventoryClickRow_6D4A5C = oldColumn, oldRow
		legacyWords.inventoryDraggingEquippedItem_6D4A94, legacyWords.inventorySavedGridScrollY_6D7C08 = oldEquipped, oldScroll
		clientItemStorageNative.newestCenterMessageSlot_69DF1C, centerMessageSources = oldMessageIndex, oldMessageSources
		for i, slot := range oldMessages {
			*centerMessageSlotAt_69D790(centerMessageMemory, uint32(i)) = slot
		}
	})
	logger := console.New(nil)
	GetConsole = func() *console.Console { return logger }
	gameFrameHook = func() uint32 { return 1400 }
	gameFPSHook = func() uint32 { return 30 }
	inventoryOwner.equipped = [9]*client.Drawable{}

	names := []string{"no replacement", "replacement after placement", "replacement after pickup", "replacement after both"}
	for i, tc := range reference.RestoreCases {
		t.Run(names[i], func(t *testing.T) {
			if len(tc.Events) != 3 {
				t.Fatal("unexpected GAME.EXE restoration events")
			}
			g := gui.New(nil)
			t.Cleanup(g.DestroyAll)
			inventoryGrid = new([inventoryRows * inventoryColumns]inventoryCell)
			legacyWords.inventoryClickColumn_6D4A58, legacyWords.inventoryClickRow_6D4A5C = 0, 0
			legacyWords.inventoryDraggingEquippedItem_6D4A94 = 0
			item := func(typeID, code uint32, current, max int16) *client.Drawable {
				drawable := &client.Drawable{ObjClass: object.ClassArmor, TypeIDVal: typeID, NetCode32: code}
				attrs := inventoryDrawableItemData(drawable)
				attrs.CurrentCharges, attrs.MaxCharges = current, max
				return drawable
			}
			initial := item(0x32, 0x5011, 2, 3)
			afterPlace := item(0x33, 0x5012, 4, 5)
			afterPickup := item(0x34, 0x5013, 6, 7)
			const uncheckedEquipment = 123
			inserted, previouslyPresent := saveInventoryCell(0, 0), saveInventoryCell(1, 0)
			inserted.equipped = uncheckedEquipment
			*previouslyPresent = inventoryCell{drawable: afterPickup, codes: [inventoryStackMax]uint32{afterPickup.NetCode32}, count: 1, equipped: uncheckedEquipment}
			types := make([]int, 0, 2)
			front := &inventoryDragRestoreClient{cursorDragTestClient: cursorDragTestClient{core: client.Client{GUI: g}}}
			front.allocateDrawable = func(typeID int) *client.Drawable {
				types = append(types, typeID)
				if len(types) == 1 {
					if tc.ReplaceAfterPlace {
						setInventoryDragged(afterPlace)
					}
					return nil
				}
				if tc.ReplaceAfterPickup {
					setInventoryDragged(afterPickup)
				}
				return &client.Drawable{ObjClass: object.ClassArmor, TypeIDVal: uint32(typeID)}
			}
			GetClient = func() Client { return front }
			setInventoryDragged(initial)
			front.core.SetDraggedItem_477690(initial)
			if !cancelInventoryDrag_467CD0() || clientInventoryDragged != nil || front.core.DraggedItem_477680() != nil {
				t.Fatal("inventory drag was not cancelled")
			}
			place, pickup, lookup := tc.Events[0], tc.Events[1], tc.Events[2]
			if len(types) != 2 || types[0] != place.PlaceType || types[1] != pickup.PickupType || inserted.count != 1 || inserted.codes[0] != pickup.PickupCode {
				t.Fatalf("placement/pickup: allocations=%v count=%d code=%x, GAME.EXE = %d then %d/%x", types, inserted.count, inserted.codes[0], place.PlaceType, pickup.PickupType, pickup.PickupCode)
			}
			attrs := inventoryDrawableItemData(inserted.drawable)
			if charges := uint32(uint16(attrs.CurrentCharges)) | uint32(uint16(attrs.MaxCharges))<<16; charges != pickup.Charges {
				t.Fatalf("restored charges = %08x, GAME.EXE = %08x", charges, pickup.Charges)
			}
			var markedCode uint32
			for _, cell := range []*inventoryCell{inserted, previouslyPresent} {
				if cell.equipped == 0 {
					if markedCode != 0 {
						t.Fatal("cancel rewrote two equipment markers")
					}
					markedCode = cell.codes[0]
				}
			}
			if markedCode != lookup.FindCode {
				t.Fatalf("equipment marker refreshed for %x, GAME.EXE = %x", markedCode, lookup.FindCode)
			}
		})
	}
}

func (c *cursorDragTestClient) Cli() *client.Client { return &c.core }

type cursorDragSnapshot struct {
	Result        int
	Capture       string
	CursorItem    string
	InventoryItem bool
	Equipped      uint32
	SpellID       uint32
	SpellSource   uint32
}

func TestCursorDragCancellationMatchesGAMEEXE(t *testing.T) {
	const referenceSHA = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	var reference struct {
		ExecutableSHA256 string
		Cases            []struct {
			Name          string
			Operation     string
			Capture       string
			CursorItem    string
			InventoryItem bool
			SpellID       uint64
			SpellSource   uint64
			BeforeID      uint32
			BeforeSource  uint32
			Result        cursorDragSnapshot
		}
	}
	data, err := os.ReadFile("testdata/cursor_drag_original_467cd0_478000.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &reference); err != nil {
		t.Fatal(err)
	}
	if reference.ExecutableSHA256 != referenceSHA || len(reference.Cases) != 16 {
		t.Fatal("unexpected GAME.EXE reference")
	}
	oldClient, oldRoot := GetClient, inventoryOwner.root
	oldItem, oldEquipped := clientInventoryDragged, legacyWords.inventoryDraggingEquippedItem_6D4A94
	t.Cleanup(func() {
		GetClient, inventoryOwner.root = oldClient, oldRoot
		setInventoryDragged(oldItem)
		legacyWords.inventoryDraggingEquippedItem_6D4A94 = oldEquipped
	})
	for _, tc := range reference.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			g := gui.New(nil)
			t.Cleanup(g.DestroyAll)
			front := &cursorDragTestClient{core: client.Client{GUI: g}}
			GetClient = func() Client { return front }
			core := front.Cli()
			window := func(parent *gui.Window) *gui.Window {
				return g.NewWindowRaw(parent, gui.StatusEnabled, 0, 0, 10, 10, nil)
			}
			root := window(nil)
			child := window(root)
			inventoryOwner.root = root
			windows := map[string]*gui.Window{"none": nil, "inventory": root, "child": child, "nested": window(child), "other": window(nil)}
			if captured := windows[tc.Capture]; captured != nil && !captured.Capture(true) {
				t.Fatal("failed to set GUI capture")
			}
			items := map[string]*client.Drawable{"none": nil, "inventory": {}, "trade": {}}
			core.SetDraggedItem_477690(items[tc.CursorItem])
			setInventoryDragged(nil)
			legacyWords.inventoryDraggingEquippedItem_6D4A94 = 0
			if tc.InventoryItem {
				setInventoryDragged(items["inventory"])
				legacyWords.inventoryDraggingEquippedItem_6D4A94 = 1
			}
			core.StoreDraggedSpell_477640(uint32(tc.SpellID), int32(tc.SpellSource))
			if id, source := core.DraggedSpellID(), uint32(core.DraggedSpellSource_477670()); id != tc.BeforeID || source != tc.BeforeSource {
				t.Fatalf("stored ID/source = %08x/%08x, GAME.EXE = %08x/%08x", id, source, tc.BeforeID, tc.BeforeSource)
			}
			var got cursorDragSnapshot
			switch tc.Operation {
			case "all":
				got.Result = CancelInventoryAndSpellDrag_478000()
			case "inventory":
				got.Result = bool2int(cancelInventoryDrag_467CD0())
			default:
				t.Fatalf("unknown operation %q", tc.Operation)
			}
			for name, win := range windows {
				if win == g.Captured() {
					got.Capture = name
				}
			}
			for name, item := range items {
				if item == core.DraggedItem_477680() {
					got.CursorItem = name
				}
			}
			got.InventoryItem = clientInventoryDragged != nil
			got.Equipped = uint32(legacyWords.inventoryDraggingEquippedItem_6D4A94)
			got.SpellID = core.DraggedSpellID()
			got.SpellSource = uint32(core.DraggedSpellSource_477670())
			if got != tc.Result {
				t.Fatalf("drag state = %+v, GAME.EXE = %+v", got, tc.Result)
			}
		})
	}
}
