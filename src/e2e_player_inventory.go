package opennox

import (
	"fmt"
	"image"
	"math"
	"unsafe"

	"github.com/opennox/libs/client/seat"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func (sc *e2eScenario) SetPlayerEquipmentPalette(index int, name string) {
	sc.add(0, name, func() {
		if !legacy.Nox_client_selColorSetEquipmentPalette(index) {
			e2eError(fmt.Errorf("cannot set player equipment palette index %d", index))
			return
		}
		e2eLog.Printf("PLAYER EQUIPMENT PALETTE: index=%d", index)
	})
}

func e2eInventoryItemCount(typeID string) (int, error) {
	typ := noxServer.Types.ByID(typeID)
	if typ == nil {
		return 0, fmt.Errorf("unknown inventory fixture type %q", typeID)
	}
	unit := noxServer.Players.HostUnit()
	if unit == nil {
		return 0, fmt.Errorf("host unit is unavailable for inventory fixture %q", typeID)
	}
	count := 0
	for item := unit.InvFirstItem; item != nil; item = item.InvNextItem {
		if int(item.TypeInd) == typ.Ind() {
			count++
		}
	}
	return count, nil
}

func e2eInventoryItem(typeID string) (*server.Object, int, error) {
	typ := noxServer.Types.ByID(typeID)
	if typ == nil {
		return nil, 0, fmt.Errorf("unknown inventory fixture type %q", typeID)
	}
	unit := noxServer.Players.HostUnit()
	if unit == nil {
		return nil, typ.Ind(), fmt.Errorf("host unit is unavailable for inventory fixture %q", typeID)
	}
	for item := unit.InvFirstItem; item != nil; item = item.InvNextItem {
		if int(item.TypeInd) == typ.Ind() {
			return item, typ.Ind(), nil
		}
	}
	return nil, typ.Ind(), fmt.Errorf("inventory item %q is unavailable", typeID)
}

func (sc *e2eScenario) GrantInventoryItems(typeID string, count int, name string) {
	sc.add(0, name, func() {
		if count <= 0 {
			e2eError(fmt.Errorf("inventory fixture count for %q must be positive, got %d", typeID, count))
			return
		}
		before, err := e2eInventoryItemCount(typeID)
		if err != nil {
			e2eError(err)
			return
		}
		unit := noxServer.Players.HostUnit()
		for i := 0; i < count; i++ {
			if item := legacy.CreatePlayerInventoryItem_4EF750(unit, typeID, nil, 1, 0); item == nil {
				e2eError(fmt.Errorf("failed to grant inventory fixture %q at index %d", typeID, i))
				return
			}
		}
		after, err := e2eInventoryItemCount(typeID)
		if err != nil {
			e2eError(err)
			return
		}
		if want := before + count; after != want {
			e2eError(fmt.Errorf("inventory fixture %q count = %d, want %d", typeID, after, want))
			return
		}
		e2eLog.Printf("INVENTORY FIXTURE: item=%s before=%d granted=%d after=%d", typeID, before, count, after)
	})
}

func (sc *e2eScenario) GrantEngageItem(typeID, modifierName string, mask uint32, name string) {
	sc.addWhen(0, name, 1200, func() bool {
		return noxServer.Players.HostUnit() != nil
	}, func() {
		if e2e.engageItem != nil {
			e2eError(fmt.Errorf("engage-item fixture is already active: %p", e2e.engageItem))
			return
		}
		if mask == 0 {
			e2eError(fmt.Errorf("engage-item fixture mask must be nonzero"))
			return
		}
		beforeCount, err := e2eInventoryItemCount(typeID)
		if err != nil {
			e2eError(err)
			return
		}
		if beforeCount != 0 {
			e2eError(fmt.Errorf("engage-item fixture type %q is not unique: inventory count = %d", typeID, beforeCount))
			return
		}
		modifierID := noxServer.Modif.ModifierEffectIndexByName_413290(modifierName)
		modifier := noxServer.Modif.ModifierEffectByIndex_413330(modifierID)
		if modifier == nil || modifier.Name() != modifierName || modifier.Engage == nil {
			e2eError(fmt.Errorf("engage modifier %q is unavailable: id=%d modifier=%p callback=%p", modifierName, modifierID, modifier, func() unsafe.Pointer {
				if modifier == nil {
					return nil
				}
				return modifier.Engage
			}()))
			return
		}
		owner := noxServer.Players.HostUnit()
		beforeMask := owner.EquipmentEnchantFlags
		if beforeMask&mask != 0 {
			e2eError(fmt.Errorf("engage owner mask %#x already contains fixture mask %#x", beforeMask, mask))
			return
		}
		attrs := &server.ModifierInitData{Modifiers: [4]*server.ModifierEff{nil, nil, modifier, nil}}
		item := legacy.CreatePlayerInventoryItem_4EF750(owner, typeID, attrs, 1, 0)
		if item == nil || !owner.HasItem(item) || item.InvHolder != owner || item.Flags().Has(object.FlagEquipped) {
			e2eError(fmt.Errorf("engage item %q was not placed unequipped: item=%p holder=%p flags=%v", typeID, item, func() *server.Object {
				if item == nil {
					return nil
				}
				return item.InvHolder
			}(), func() object.Flags {
				if item == nil {
					return 0
				}
				return item.Flags()
			}()))
			return
		}
		data := item.InitDataModifier()
		if data == nil || data.Modifiers[2] != modifier || data.Modifiers[3] != nil {
			e2eError(fmt.Errorf("engage item %q modifier state = %p/%p/%p, want slot2 %p and nil slot3", typeID, data, func() *server.ModifierEff {
				if data == nil {
					return nil
				}
				return data.Modifiers[2]
			}(), func() *server.ModifierEff {
				if data == nil {
					return nil
				}
				return data.Modifiers[3]
			}(), modifier))
			return
		}
		e2e.engageItem = item
		e2e.engageItemTypeID = typeID
		e2e.engageModifier = modifier
		e2e.engageOwner = owner
		e2e.engageOwnerMask = mask
		e2e.engageOwnerMaskBefore = beforeMask
		e2eLog.Printf("ENGAGE ITEM GRANTED: item=%s object=%p modifier=%s modifier_object=%p callback=%p owner=%p mask_before=%#x mask_expected=%#x",
			typeID, item, modifierName, modifier, modifier.Engage, owner, beforeMask, beforeMask|mask)
	})
}

func (sc *e2eScenario) AssertEngageItemEquipped(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		return e2e.engageItem != nil && e2e.engageItem.Flags().Has(object.FlagEquipped)
	}, func() {
		item := e2e.engageItem
		owner := e2e.engageOwner
		if item == nil || owner == nil || !owner.HasItem(item) || item.InvHolder != owner || !item.Flags().Has(object.FlagEquipped) {
			e2eError(fmt.Errorf("engage item was not equipped: item=%p owner=%p holder=%p flags=%v", item, owner, func() *server.Object {
				if item == nil {
					return nil
				}
				return item.InvHolder
			}(), func() object.Flags {
				if item == nil {
					return 0
				}
				return item.Flags()
			}()))
			return
		}
		data := item.InitDataModifier()
		if data == nil || data.Modifiers[2] != e2e.engageModifier || data.Modifiers[3] != nil {
			e2eError(fmt.Errorf("equipped engage item modifier identity changed: data=%p slot2=%p slot3=%p want=%p", data, func() *server.ModifierEff {
				if data == nil {
					return nil
				}
				return data.Modifiers[2]
			}(), func() *server.ModifierEff {
				if data == nil {
					return nil
				}
				return data.Modifiers[3]
			}(), e2e.engageModifier))
			return
		}
		update := owner.UpdateDataPlayer()
		if update == nil || update.EquippedWeapon != item {
			e2eError(fmt.Errorf("equipped weapon pointer = %p, want engage item %p", func() *server.Object {
				if update == nil {
					return nil
				}
				return update.EquippedWeapon
			}(), item))
			return
		}
		wantMask := e2e.engageOwnerMaskBefore | e2e.engageOwnerMask
		if owner.EquipmentEnchantFlags != wantMask {
			e2eError(fmt.Errorf("engage owner mask = %#x, want %#x after native callback", owner.EquipmentEnchantFlags, wantMask))
			return
		}
		e2eLog.Printf("ENGAGE ITEM EQUIPPED: item=%s object=%p modifier=%s modifier_object=%p callback=%p owner=%p equipped_weapon=%p mask=%#x",
			e2e.engageItemTypeID, item, e2e.engageModifier.Name(), e2e.engageModifier, e2e.engageModifier.Engage, owner, update.EquippedWeapon, owner.EquipmentEnchantFlags)
	})
}

func (sc *e2eScenario) AssertEngageItemDequipped(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		return e2e.engageItem != nil && !e2e.engageItem.Flags().Has(object.FlagEquipped)
	}, func() {
		item := e2e.engageItem
		owner := e2e.engageOwner
		if item == nil || owner == nil || !owner.HasItem(item) || item.InvHolder != owner || item.Flags().Has(object.FlagEquipped) {
			e2eError(fmt.Errorf("engage item was not dequipped: item=%p owner=%p holder=%p flags=%v", item, owner, func() *server.Object {
				if item == nil {
					return nil
				}
				return item.InvHolder
			}(), func() object.Flags {
				if item == nil {
					return 0
				}
				return item.Flags()
			}()))
			return
		}
		data := item.InitDataModifier()
		if data == nil || data.Modifiers[2] != e2e.engageModifier || data.Modifiers[3] != nil {
			e2eError(fmt.Errorf("dequipped engage item modifier identity changed: data=%p slot2=%p slot3=%p want=%p", data, func() *server.ModifierEff {
				if data == nil {
					return nil
				}
				return data.Modifiers[2]
			}(), func() *server.ModifierEff {
				if data == nil {
					return nil
				}
				return data.Modifiers[3]
			}(), e2e.engageModifier))
			return
		}
		update := owner.UpdateDataPlayer()
		if update == nil || update.EquippedWeapon == item {
			e2eError(fmt.Errorf("equipped weapon pointer still references dequipped item %p: update=%p equipped=%p", item, update, func() *server.Object {
				if update == nil {
					return nil
				}
				return update.EquippedWeapon
			}()))
			return
		}
		if owner.EquipmentEnchantFlags != e2e.engageOwnerMaskBefore {
			e2eError(fmt.Errorf("disengage owner mask = %#x, want original %#x after native callback", owner.EquipmentEnchantFlags, e2e.engageOwnerMaskBefore))
			return
		}
		e2eLog.Printf("ENGAGE ITEM DEQUIPPED: item=%s object=%p modifier=%s modifier_object=%p callback=%p owner=%p equipped_weapon=%p mask=%#x",
			e2e.engageItemTypeID, item, e2e.engageModifier.Name(), e2e.engageModifier, e2e.engageModifier.Disengage, owner, update.EquippedWeapon, owner.EquipmentEnchantFlags)
	})
}

func (sc *e2eScenario) SpawnGroundItem(typeID, pickupHandler, expectedHandler, dropHandler string, ownedByPlayer bool, amount int, offset image.Point, name string) {
	sc.addWhen(0, name, 1200, func() bool {
		return noxServer.Players.HostUnit() != nil
	}, func() {
		if e2e.groundItem != nil {
			e2eError(fmt.Errorf("ground-item fixture is already active: %p", e2e.groundItem))
			return
		}
		typ := noxServer.Types.ByID(typeID)
		if typ == nil {
			e2eError(fmt.Errorf("unknown ground-item fixture type %q", typeID))
			return
		}
		before, err := e2eInventoryItemCount(typeID)
		if err != nil {
			e2eError(err)
			return
		}
		player := noxServer.Players.HostUnit()
		item := noxServer.NewObjectByTypeID(typeID)
		if item == nil {
			e2eError(fmt.Errorf("cannot create ground item %q", typeID))
			return
		}
		if amount != 0 {
			if amount < 0 || uint64(amount) > uint64(^uint32(0)) {
				e2eError(fmt.Errorf("ground-item fixture amount must fit uint32, got %d", amount))
				return
			}
			switch typeID {
			case "Gold", "QuestGoldPile", "QuestGoldChest":
				data := item.InitDataGold()
				if data == nil {
					e2eError(fmt.Errorf("gold ground item %q has no init data", typeID))
					return
				}
				data.Amount = uint32(amount)
			default:
				e2eError(fmt.Errorf("ground-item fixture amount is unsupported for %q", typeID))
				return
			}
		}
		if pickupHandler != "" {
			handler, ok := server.ObjectPickupHandler(pickupHandler)
			if !ok || handler.Ptr == nil {
				e2eError(fmt.Errorf("unknown or nil pickup handler %q for ground item %q", pickupHandler, typeID))
				return
			}
			item.Pickup = handler
		}
		if item.Pickup.Ptr == nil {
			e2eError(fmt.Errorf("cannot create pickup-enabled ground item %q: item=%p", typeID, item))
			return
		}
		if expectedHandler != "" {
			handler, ok := server.ObjectPickupHandler(expectedHandler)
			if !ok || handler.Ptr == nil {
				e2eError(fmt.Errorf("unknown or nil expected pickup handler %q for ground item %q", expectedHandler, typeID))
				return
			}
			if item.Pickup.Ptr != handler.Ptr {
				e2eError(fmt.Errorf("ground item %q pickup callback = %p, want stock %s callback %p", typeID, item.Pickup.Ptr, expectedHandler, handler.Ptr))
				return
			}
		}
		if dropHandler != "" {
			handler, ok := server.ObjectDropHandler(dropHandler)
			if !ok || handler.Ptr == nil {
				e2eError(fmt.Errorf("unknown or nil drop handler %q for ground item %q", dropHandler, typeID))
				return
			}
			item.Drop = handler
		}
		pos := player.Pos().Add(types.Ptf(float32(offset.X), float32(offset.Y)))
		noxServer.CreateObjectAt(item, nil, pos)
		noxServer.ObjectsAddPending()
		if ownedByPlayer {
			noxServer.S().ObjSetOwner(player, item)
		}
		wireCode := noxServer.GetUnitNetCode(item)
		if wireCode <= 0 || wireCode > int(^uint16(0)) || item.InvHolder != nil ||
			!item.Flags().Has(object.FlagActive) || item.Flags().Has(object.FlagDestroyed) ||
			(ownedByPlayer && (item.ObjOwner != player || !item.HasOwner(player))) {
			e2eError(fmt.Errorf("ground item %q was not initialized: item=%p wire=%#x holder=%p owner=%p flags=%v", typeID, item, wireCode, item.InvHolder, item.ObjOwner, item.Flags()))
			return
		}
		e2e.groundItem = item
		e2e.groundItemTypeID = typeID
		e2e.groundItemPickupName = pickupHandler
		if expectedHandler != "" {
			e2e.groundItemPickupName = expectedHandler
		}
		e2e.groundItemPickupPtr = item.Pickup.Ptr
		e2e.groundItemDropName = dropHandler
		e2e.groundItemDropPtr = item.Drop.Ptr
		e2e.groundItemOwned = ownedByPlayer
		e2e.groundItemBefore = before
		e2e.groundItemWireCode = uint16(wireCode)
		e2e.groundItemLivesBefore = player.UpdateDataPlayer().ExtraLives
		e2e.groundItemDropped = nil
		e2e.groundItemDropChecks = 0
		e2e.lavaGroundItem = nil
		e2e.lavaGroundHealth = 0
		e2eLog.Printf("GROUND ITEM SPAWNED: item=%s pickup=%s pickup_callback=%p drop=%s drop_callback=%p object=%p owner=%p owned=%t amount=%d netcode=%d wire=%#x before=%d player_pos=(%.3f,%.3f) item_pos=(%.3f,%.3f)",
			typeID, e2e.groundItemPickupName, item.Pickup.Ptr, e2e.groundItemDropName, item.Drop.Ptr, item, item.ObjOwner, ownedByPlayer, amount, item.NetCode, wireCode, before, player.WorldPosition.X, player.WorldPosition.Y, item.WorldPosition.X, item.WorldPosition.Y)
	})
}

func (sc *e2eScenario) AssertGroundItemConsumedExtraLife(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		player := noxServer.Players.HostUnit()
		if player == nil || e2e.groundItem == nil || e2e.groundItemWireCode == 0 {
			return false
		}
		update := player.UpdateDataPlayer()
		if update.ExtraLives != e2e.groundItemLivesBefore+1 {
			return false
		}
		count, err := e2eInventoryItemCount(e2e.groundItemTypeID)
		if err != nil || count != e2e.groundItemBefore {
			return false
		}
		return noxServer.S().ObjectFromNetCode4ECCB0(uint32(e2e.groundItemWireCode)) == nil &&
			noxClient.Objs.ByNetCode(e2e.groundItemWireCode) == nil
	}, func() {
		player := noxServer.Players.HostUnit()
		if player == nil {
			e2eError(fmt.Errorf("host player disappeared while asserting consumed extra life"))
			return
		}
		update := player.UpdateDataPlayer()
		wantLives := e2e.groundItemLivesBefore + 1
		count, err := e2eInventoryItemCount(e2e.groundItemTypeID)
		if err != nil {
			e2eError(err)
			return
		}
		serverObject := noxServer.S().ObjectFromNetCode4ECCB0(uint32(e2e.groundItemWireCode))
		clientObject := noxClient.Objs.ByNetCode(e2e.groundItemWireCode)
		if update.ExtraLives != wantLives || count != e2e.groundItemBefore || serverObject != nil || clientObject != nil {
			e2eError(fmt.Errorf("consumed extra-life item state = lives:%d inventory:%d server:%p client:%p, want lives:%d inventory:%d and no objects",
				update.ExtraLives, count, serverObject, clientObject, wantLives, e2e.groundItemBefore))
			return
		}
		e2eLog.Printf("GROUND ITEM CONSUMED: item=%s pickup=%s callback=%p object=%p wire=%#x extra_lives=%d->%d server_inventory=%d server_object=%p client_drawable=%p",
			e2e.groundItemTypeID, e2e.groundItemPickupName, e2e.groundItemPickupPtr, e2e.groundItem,
			e2e.groundItemWireCode, e2e.groundItemLivesBefore, update.ExtraLives, count, serverObject, clientObject)
	})
}

func (sc *e2eScenario) PickupGroundItem(name string) {
	sc.addWhen(0, name+" visible", 1200, func() bool {
		item := e2e.groundItem
		if item == nil {
			return false
		}
		wireCode := noxServer.GetUnitNetCode(item)
		return wireCode > 0 && wireCode <= int(^uint16(0)) && noxClient.Objs.ByNetCode(uint16(wireCode)) != nil
	}, func() {
		item := e2e.groundItem
		wireCode := noxServer.GetUnitNetCode(item)
		drawable := noxClient.Objs.ByNetCode(uint16(wireCode))
		pos := noxClient.Viewport().ToScreenPos(drawable.Pos())
		if !pos.In(noxClient.Viewport().Screen) {
			e2eError(fmt.Errorf("ground item %q is outside the viewport: world=%v screen=%v viewport=%v", e2e.groundItemTypeID, drawable.Pos(), pos, noxClient.Viewport().Screen))
			return
		}
		e2eLog.Printf("GROUND ITEM MOUSE: item=%s object=%p drawable=%p wire=%#x world=%v screen=%v", e2e.groundItemTypeID, item, drawable, wireCode, drawable.Pos(), pos)
		// Queue a single tap before the next frame can update the hover.
		e2eQueueInput(
			&seat.MouseMoveEvent{Pos: pos},
			&seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: true},
			&seat.MouseButtonEvent{Button: seat.MouseButtonLeft},
		)
	})
}

func (sc *e2eScenario) AssertGroundItemPicked(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		item := e2e.groundItem
		player := noxServer.Players.HostUnit()
		if item == nil || player == nil || item.Pickup.Ptr != e2e.groundItemPickupPtr || !player.HasItem(item) || item.InvHolder != player || item.ObjOwner != player || item.Flags().Has(object.FlagActive) {
			return false
		}
		count, err := e2eInventoryItemCount(e2e.groundItemTypeID)
		if err != nil || count != e2e.groundItemBefore+1 {
			return false
		}
		typ := noxServer.Types.ByID(e2e.groundItemTypeID)
		found, clientCount, _, _ := legacy.Nox_client_inventoryItemState(uint32(typ.Ind()))
		return found && clientCount == uint32(count)
	}, func() {
		item := e2e.groundItem
		count, _ := e2eInventoryItemCount(e2e.groundItemTypeID)
		typ := noxServer.Types.ByID(e2e.groundItemTypeID)
		_, clientCount, _, _ := legacy.Nox_client_inventoryItemState(uint32(typ.Ind()))
		e2eLog.Printf("GROUND ITEM PICKED: item=%s pickup=%s callback=%p object=%p netcode=%d holder=%p owner=%p active=%t server_count=%d client_count=%d",
			e2e.groundItemTypeID, e2e.groundItemPickupName, item.Pickup.Ptr, item, item.NetCode, item.InvHolder, item.ObjOwner, item.Flags().Has(object.FlagActive), count, clientCount)
	})
}

func (sc *e2eScenario) DropGroundTrapByGameEx(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		player := noxServer.Players.HostUnit()
		return player != nil && e2e.groundItem != nil && player.HasItem(e2e.groundItem)
	}, func() {
		player := noxServer.Players.HostUnit()
		item := e2e.groundItem
		e2eLog.Printf("TRAP GAMEEX DROP: owner=%p item=%p class=%#x player_pos=%v", player, item, uint32(item.ObjClass), player.UpdateDataPlayer().Player.ViewCenter())
		legacy.DropPlayerTrap_10002030(player)
	})
}

func (sc *e2eScenario) DragInventoryItemOut(typeID string, destination image.Point, name string) {
	if destination == (image.Point{}) {
		destination = image.Pt(100, 400)
	}
	sc.addWhen(0, name+" item visible", 1200, func() bool {
		typ := noxServer.Types.ByID(typeID)
		if typ == nil {
			return false
		}
		found, column, row, _ := legacy.Nox_client_inventoryItemLocation(uint32(typ.Ind()))
		if !found {
			return false
		}
		offset := legacy.Nox_client_inventoryAnimationOffset()
		pos := image.Pt(314+50*column+25, 13+50*row-offset+25)
		return pos.X >= 314 && pos.X < 514 && pos.Y >= 13 && pos.Y < 213
	}, func() {
		typ := noxServer.Types.ByID(typeID)
		_, column, row, netCode := legacy.Nox_client_inventoryItemLocation(uint32(typ.Ind()))
		offset := legacy.Nox_client_inventoryAnimationOffset()
		pos := image.Pt(314+50*column+25, 13+50*row-offset+25)
		e2eLog.Printf("INVENTORY DROP MOUSE: item=%s column=%d row=%d netcode=%d offset=%d start=%v", typeID, column, row, netCode, offset, pos)
		e2eQueueInput(&seat.MouseMoveEvent{Pos: pos, Relative: false})
	})
	sc.Input(2, "", &seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: true})
	sc.Input(4, "", &seat.MouseMoveEvent{Pos: destination, Relative: false})
	sc.addWhen(1, name+" dragging", 600, legacy.Nox_client_inventoryHasDragged, func() {
		e2eLog.Printf("INVENTORY DROP DRAGGING: item=%s destination=%v", typeID, destination)
	})
	sc.Input(1, "", &seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: false})
}

func (sc *e2eScenario) AssertGroundItemDropped(name string) {
	sc.addWhen(0, name, 1200, func() bool {
		item := e2e.groundItem
		player := noxServer.Players.HostUnit()
		e2e.groundItemDropChecks++
		if e2e.groundItemDropChecks == 1 || e2e.groundItemDropChecks%300 == 0 {
			var (
				count       = -1
				clientFound bool
				clientCount uint32
				wireCode    int
				drawable    bool
				serverType  uint16
				clientType  uint32
				serverClass object.Class
				clientClass object.Class
				pickupMatch bool
				dropMatch   bool
			)
			if item != nil {
				serverType = item.TypeInd
				serverClass = item.Class()
				pickupMatch = item.Pickup.Ptr == e2e.groundItemPickupPtr
				dropMatch = item.Drop.Ptr == e2e.groundItemDropPtr
				count, _ = e2eInventoryItemCount(e2e.groundItemTypeID)
				if typ := noxServer.Types.ByID(e2e.groundItemTypeID); typ != nil {
					clientFound, clientCount, _, _ = legacy.Nox_client_inventoryItemState(uint32(typ.Ind()))
				}
				wireCode = noxServer.GetUnitNetCode(item)
				if wireCode > 0 && wireCode <= int(^uint16(0)) {
					if dr := noxClient.Objs.ByNetCode(uint16(wireCode)); dr != nil {
						drawable = true
						clientType = dr.TypeIDVal
						clientClass = dr.Class()
					}
				}
			}
			e2eLog.Printf("GROUND ITEM DROP WAIT: item=%p player=%p in_inventory=%t holder=%p owner=%p active=%t destroyed=%t pickup_match=%t drop_match=%t server_type=%d client_type=%d server_class=%v client_class=%v server_count=%d client_found=%t client_count=%d wire=%#x drawable=%t checks=%d",
				item, player, item != nil && player != nil && player.HasItem(item), func() *server.Object {
					if item == nil {
						return nil
					}
					return item.InvHolder
				}(), func() *server.Object {
					if item == nil {
						return nil
					}
					return item.ObjOwner
				}(), item != nil && item.Flags().Has(object.FlagActive), item != nil && item.Flags().Has(object.FlagDestroyed), pickupMatch, dropMatch, serverType, clientType, serverClass, clientClass, count, clientFound, clientCount, wireCode, drawable, e2e.groundItemDropChecks)
		}
		if item == nil || player == nil || player.HasItem(item) || item.InvHolder != nil ||
			item.Pickup.Ptr != e2e.groundItemPickupPtr || item.Drop.Ptr != e2e.groundItemDropPtr || !item.Flags().Has(object.FlagActive) ||
			item.Flags().Has(object.FlagDestroyed) || (e2e.groundItemOwned && item.ObjOwner != player) {
			return false
		}
		count, err := e2eInventoryItemCount(e2e.groundItemTypeID)
		if err != nil || count != e2e.groundItemBefore {
			return false
		}
		typ := noxServer.Types.ByID(e2e.groundItemTypeID)
		found, clientCount, _, _ := legacy.Nox_client_inventoryItemState(uint32(typ.Ind()))
		if clientCount != uint32(count) || found != (count != 0) {
			return false
		}
		wireCode := noxServer.GetUnitNetCode(item)
		if wireCode <= 0 || wireCode > int(^uint16(0)) {
			return false
		}
		drawable := noxClient.Objs.ByNetCode(uint16(wireCode))
		return drawable != nil && drawable.TypeIDVal == uint32(item.TypeInd)
	}, func() {
		item := e2e.groundItem
		player := noxServer.Players.HostUnit()
		wireCode := noxServer.GetUnitNetCode(item)
		drawable := noxClient.Objs.ByNetCode(uint16(wireCode))
		count, _ := e2eInventoryItemCount(e2e.groundItemTypeID)
		delta := item.WorldPosition.Sub(player.WorldPosition)
		distance := math.Hypot(float64(delta.X), float64(delta.Y))
		if distance > 200 {
			e2eError(fmt.Errorf("dropped ground item %q is %.3f units from player", e2e.groundItemTypeID, distance))
			return
		}
		e2e.groundItemDropped = item
		e2eLog.Printf("GROUND ITEM DROPPED: item=%s pickup=%s pickup_callback=%p drop=%s drop_callback=%p object=%p drawable=%p server_type=%d client_type=%d server_class=%v client_class=%v netcode=%d wire=%#x holder=%p owner=%p active=%t server_count=%d distance=%.3f pos=(%.3f,%.3f)",
			e2e.groundItemTypeID, e2e.groundItemPickupName, item.Pickup.Ptr, e2e.groundItemDropName, item.Drop.Ptr, item, drawable, item.TypeInd, drawable.TypeIDVal, item.Class(), drawable.Class(), item.NetCode, wireCode, item.InvHolder, item.ObjOwner, item.Flags().Has(object.FlagActive), count, distance, item.WorldPosition.X, item.WorldPosition.Y)
	})
}

func (sc *e2eScenario) AssertInventoryItemCount(typeID string, want int, name string) {
	sc.add(0, name, func() {
		got, err := e2eInventoryItemCount(typeID)
		if err != nil {
			e2eError(err)
			return
		}
		if got != want {
			e2eError(fmt.Errorf("inventory %q count = %d, want %d", typeID, got, want))
			return
		}
		typ := noxServer.Types.ByID(typeID)
		found, clientCount, _, _ := legacy.Nox_client_inventoryItemState(uint32(typ.Ind()))
		if clientCount != uint32(want) || found != (want != 0) {
			e2eError(fmt.Errorf("client inventory %q = found:%t count:%d, want found:%t count:%d", typeID, found, clientCount, want != 0, want))
			return
		}
		e2eLog.Printf("INVENTORY COUNT: item=%s server=%d client=%d", typeID, got, clientCount)
	})
}

func (sc *e2eScenario) AssertServerInventoryItemCount(typeID string, want int, name string) {
	sc.add(0, name, func() {
		got, err := e2eInventoryItemCount(typeID)
		if err != nil {
			e2eError(err)
			return
		}
		if got != want {
			e2eError(fmt.Errorf("server inventory %q count = %d, want %d", typeID, got, want))
			return
		}
		e2eLog.Printf("SERVER INVENTORY COUNT: item=%s count=%d", typeID, got)
	})
}

func (sc *e2eScenario) AssertClientInventoryItemCount(typeID string, want int, name string) {
	sc.add(0, name, func() {
		typ := noxClient.Things.TypeByID(typeID)
		if typ == nil {
			e2eError(fmt.Errorf("unknown client inventory type %q", typeID))
			return
		}
		found, got, _, _ := legacy.Nox_client_inventoryItemState(uint32(typ.Index()))
		if got != uint32(want) || found != (want != 0) {
			e2eError(fmt.Errorf("client inventory %q = found:%t count:%d, want found:%t count:%d", typeID, found, got, want != 0, want))
			return
		}
		e2eLog.Printf("CLIENT INVENTORY COUNT: item=%s count=%d", typeID, got)
	})
}

func (sc *e2eScenario) ClickInventoryItem(typeID, name string) {
	sc.add(0, name, func() {
		typ := noxClient.Things.TypeByID(typeID)
		if typ == nil {
			e2eError(fmt.Errorf("unknown client inventory type %q", typeID))
			return
		}
		found, column, row, netCode := legacy.Nox_client_inventoryItemLocation(uint32(typ.Index()))
		if !found {
			e2eError(fmt.Errorf("client inventory item %q has no visible cell", typeID))
			return
		}
		offset := legacy.Nox_client_inventoryAnimationOffset()
		pos := image.Point{
			X: 314 + 50*column + 25,
			Y: 13 + 50*row - offset + 25,
		}
		if pos.X < 314 || pos.X >= 514 || pos.Y < 13 || pos.Y >= 213 {
			e2eError(fmt.Errorf("client inventory item %q cell column:%d row:%d is outside the visible tray at offset %d (point %v)", typeID, column, row, offset, pos))
			return
		}
		e2eLog.Printf("INVENTORY CLICK: item=%s column=%d row=%d netcode=%d offset=%d point=%v cursor_mode=%d shop_mode=%d", typeID, column, row, netCode, offset, pos, legacy.InventoryInteractionMode_4675B0(), legacy.ShopInteractionMode_479590())
		e2eQueueInput(
			&seat.MouseMoveEvent{Pos: pos, Relative: false},
			&seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: true},
		)
	})
	sc.Input(1, "", &seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: false})
}

func (sc *e2eScenario) ClickItemAmountAccept(offset image.Point, name string) {
	sc.add(0, name, func() {
		dialog := legacy.Get_nox_gui_itemAmount_dialog_1319228()
		if dialog == nil || dialog.GetFlags().IsHidden() {
			e2eError(fmt.Errorf("item amount dialog is not active"))
			return
		}
		accept := dialog.ChildByID(3604)
		if accept == nil {
			e2eError(fmt.Errorf("item amount accept control is unavailable"))
			return
		}
		size := accept.Size()
		pos := accept.GlobalPos().Add(image.Pt(size.X/2, size.Y/2)).Add(offset)
		e2eLog.Printf("ITEM AMOUNT CLICK: accept point=%v offset=%v dialog=%v size=%v", pos, offset, dialog.GlobalPos(), dialog.Size())
		e2eQueueInput(
			&seat.MouseMoveEvent{Pos: pos, Relative: false},
			&seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: true},
		)
	})
	sc.Input(1, "", &seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: false})
}

func (sc *e2eScenario) DamageInventoryItem(typeID string, health int, name string) {
	sc.add(0, name, func() {
		item, _, err := e2eInventoryItem(typeID)
		if err != nil {
			e2eError(err)
			return
		}
		if item.HealthData == nil || item.HealthData.Max == 0 {
			e2eError(fmt.Errorf("inventory item %q has no durability", typeID))
			return
		}
		if health <= 0 || health >= int(item.HealthData.Max) || health > int(^uint16(0)) {
			e2eError(fmt.Errorf("damage health for %q must be in 1..%d, got %d", typeID, item.HealthData.Max-1, health))
			return
		}
		before := item.HealthData.Cur
		legacy.Nox_xxx_unitSetHP_4E4560(item, uint16(health))
		packet := server.BuildShopItemHealthPacket4D87A0(item)
		player := noxServer.Players.HostUnit().UpdateDataPlayer().Player
		noxServer.QueueSequencedImportantPacket_4E5390(player.Index(), packet[:], nil, 0)
		e2eLog.Printf("INVENTORY DAMAGE FIXTURE: item=%s netcode=%d before=%d after=%d max=%d worth=%d", typeID, item.NetCode, before, item.HealthData.Cur, item.HealthData.Max, item.Worth)
	})
}

func (sc *e2eScenario) AssertInventoryItemHealth(typeID string, health int, full bool, name string) {
	sc.add(0, name, func() {
		item, typeInd, err := e2eInventoryItem(typeID)
		if err != nil {
			e2eError(err)
			return
		}
		if item.HealthData == nil || item.HealthData.Max == 0 {
			e2eError(fmt.Errorf("inventory item %q has no durability", typeID))
			return
		}
		want := uint16(health)
		if full {
			want = item.HealthData.Max
		}
		found, clientCount, clientCurrent, clientMaximum := legacy.Nox_client_inventoryItemState(uint32(typeInd))
		if item.HealthData.Cur != want || !found || clientCount == 0 || clientCurrent != want || clientMaximum != item.HealthData.Max {
			e2eError(fmt.Errorf("inventory health %q = server:%d/%d client:%d/%d found:%t count:%d, want %d/%d", typeID, item.HealthData.Cur, item.HealthData.Max, clientCurrent, clientMaximum, found, clientCount, want, item.HealthData.Max))
			return
		}
		e2eLog.Printf("INVENTORY HEALTH: item=%s server=%d/%d client=%d/%d", typeID, item.HealthData.Cur, item.HealthData.Max, clientCurrent, clientMaximum)
	})
}

func (sc *e2eScenario) SetPlayerGold(gold int, name string) {
	sc.add(0, name, func() {
		if gold < 0 || uint64(gold) > uint64(^uint32(0)) {
			e2eError(fmt.Errorf("player gold must fit uint32, got %d", gold))
			return
		}
		unit := noxServer.Players.HostUnit()
		if unit == nil {
			e2eError(fmt.Errorf("host unit is unavailable for gold fixture"))
			return
		}
		player := unit.UpdateDataPlayer().Player
		if player == nil {
			e2eError(fmt.Errorf("host player is unavailable for gold fixture"))
			return
		}
		before := player.GoldVal
		player.GoldVal = uint32(gold)
		legacy.Nox_xxx_protectGoldDelta_56F920(player.ProtPlayerGold, int32(player.GoldVal-before))
		packet := server.BuildShopGoldReportPacket4D8870(player.GoldVal)
		noxServer.QueueUnsequencedImportantPacket_4E5420(player.Index(), packet[:], nil, 1)
		e2eLog.Printf("PLAYER GOLD FIXTURE: before=%d after=%d", before, player.GoldVal)
	})
}

func (sc *e2eScenario) AssertPlayerGold(gold int, name string) {
	sc.add(0, name, func() {
		unit := noxServer.Players.HostUnit()
		if unit == nil || unit.UpdateDataPlayer().Player == nil {
			e2eError(fmt.Errorf("host player is unavailable for gold assertion"))
			return
		}
		serverGold := unit.UpdateDataPlayer().Player.GoldVal
		clientGold := legacy.Nox_client_gold_4674A0()
		if serverGold != uint32(gold) || clientGold != uint32(gold) {
			e2eError(fmt.Errorf("player gold = server:%d client:%d, want %d", serverGold, clientGold, gold))
			return
		}
		e2eLog.Printf("PLAYER GOLD: server=%d client=%d", serverGold, clientGold)
	})
}

func (sc *e2eScenario) AssertItemAmount(amount, maxAmount, price int, name string) {
	sc.add(0, name, func() {
		active, gotAmount, gotMax := legacy.Nox_gui_itemAmountState()
		if !active || gotAmount != uint32(amount) || gotMax != uint32(maxAmount) {
			e2eError(fmt.Errorf("item amount state = active:%t amount:%d max:%d, want active:true amount:%d max:%d", active, gotAmount, gotMax, amount, maxAmount))
			return
		}
		priceEnabled, gotPrice := legacy.Nox_gui_itemAmountPrice()
		if price > 0 && (!priceEnabled || gotPrice != uint32(price)) {
			e2eError(fmt.Errorf("item amount price = enabled:%t price:%d, want enabled:true price:%d", priceEnabled, gotPrice, price))
			return
		}
		e2eLog.Printf("ITEM AMOUNT: active=true amount=%d max=%d price_enabled=%t unit_price=%d", gotAmount, gotMax, priceEnabled, gotPrice)
	})
}

func (sc *e2eScenario) AssertItemAmountClosed(name string) {
	sc.add(0, name, func() {
		active, amount, maxAmount := legacy.Nox_gui_itemAmountState()
		if active {
			e2eError(fmt.Errorf("item amount state remained open: amount=%d max=%d", amount, maxAmount))
			return
		}
		e2eLog.Printf("ITEM AMOUNT: active=false")
	})
}
