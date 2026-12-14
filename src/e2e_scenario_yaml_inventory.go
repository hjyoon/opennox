package opennox

import (
	"image"
	"time"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/spell"
	"github.com/opennox/opennox/v1/legacy"
)

func (sc *e2eScenario) scheduleInventoryStep(step e2eStepYML, dt time.Duration) bool {
	switch step.Action {
	case "check-trap-quickbar-icons":
		sc.Wait(dt, "")
		sc.CheckTrapQuickbarIcons(step.Name)
	case "check-book-reward-default":
		sc.Wait(dt, "")
		sc.CheckBookRewardDefault(spell.ID(step.Spell), step.Active, step.AwardMessageVariant, step.Name)
	case "check-quickbar-buff-cast":
		sc.Wait(dt, "")
		sc.CheckQuickbarBuffCast(spell.ID(step.Spell), step.AwardMessageVariant, step.CastMessageVariants, step.Name)
	case "check-inventory-clipping":
		sc.Wait(dt, "")
		sc.CheckInventoryClipping(step.Mode, step.Name)
	case "click-inventory-scroll":
		sc.Wait(dt, "")
		sc.ClickInventoryScroll(step.Mode == 0, step.Name)
	case "click-inventory-identify":
		sc.Wait(dt, "")
		sc.ClickInventoryIdentify(step.Name)
	case "drag-inventory-alternate":
		sc.Wait(dt, "")
		sc.DragInventoryItemToAlternate(step.Item, step.Name)
	case "check-item-description-clipping":
		sc.Wait(dt, "")
		sc.CheckItemDescriptionClipping(step.Mode, step.Name)
	case "click-item-description-scroll":
		sc.Wait(dt, "")
		sc.ClickItemDescriptionScroll(step.Name)
	case "set-player-equipment-palette":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.SetPlayerEquipmentPalette(step.Color, step.Name)
	case "click-inventory-item":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.ClickInventoryItem(step.Item, step.Name)
	case "click-item-amount-accept":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.ClickItemAmountAccept(image.Pt(step.X, step.Y), step.Name)
	case "pickup-named-object-input":
		sc.Wait(dt, "")
		sc.PickupNamedObject(step.Item, image.Pt(step.X, step.Y), step.Name)
	case "pickup-map-object-input":
		sc.Wait(dt, "")
		sc.PickupMapObjectInput(step.Extent, step.Item, image.Pt(step.X, step.Y), step.Name)
	case "inventory":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.Key(keybind.KeyI, step.Name)
	case "check-player-armor-report":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CheckPlayerArmorReport(step.Item, step.Name)
	case "check-player-quest-keys-report":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CheckPlayerQuestKeysReport(step.Count, step.Amount, step.Name)
	case "check-player-item-enchantment-report":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CheckPlayerItemEnchantmentReport(step.Item, step.Name)
	case "grant-item":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.GrantInventoryItems(step.Item, step.Count, step.Name)
	case "grant-engage-item":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.GrantEngageItem(step.Item, step.Modifier, step.Mask, step.Name)
	case "assert-engage-item-equipped":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertEngageItemEquipped(step.Name)
	case "assert-engage-item-dequipped":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertEngageItemDequipped(step.Name)
	case "spawn-ground-item":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.SpawnGroundItem(step.Item, step.Handler, step.Expected, step.Drop, step.Owned, step.Amount, image.Pt(step.X, step.Y), step.Name)
	case "pickup-ground-item":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.PickupGroundItem(step.Name)
	case "assert-ground-item-picked":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertGroundItemPicked(step.Name)
	case "drop-ground-trap-by-gameex":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.DropGroundTrapByGameEx(step.Name)
	case "assert-ground-item-consumed-extra-life":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertGroundItemConsumedExtraLife(step.Name)
	case "drag-inventory-item-out":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.DragInventoryItemOut(step.Item, image.Pt(step.X, step.Y), step.Name)
	case "assert-ground-item-dropped":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertGroundItemDropped(step.Name)
	case "assert-inventory-count":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertInventoryItemCount(step.Item, step.Count, step.Name)
	case "assert-server-inventory-count":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertServerInventoryItemCount(step.Item, step.Count, step.Name)
	case "assert-client-inventory-count":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertClientInventoryItemCount(step.Item, step.Count, step.Name)
	case "damage-inventory-item":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.DamageInventoryItem(step.Item, step.Health, step.Name)
	case "set-inventory-charges":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.SetInventoryItemCharges(step.Item, step.Amount, step.Name)
	case "assert-inventory-charges":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertInventoryItemCharges(step.Item, step.Amount, step.Full, step.Name)
	case "assert-inventory-health":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertInventoryItemHealth(step.Item, step.Health, step.Full, step.Name)
	case "acquire-field-guide-fixture":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AcquireFieldGuideFixture(step.Item, step.Name)
	case "assert-field-guide-reward":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertFieldGuideReward(step.Item, step.Name)
	case "assert-field-guide-reward-open":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertFieldGuideRewardOpen(step.Item, step.Name)
	case "close-field-guide-reward":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.CloseFieldGuideReward(step.Name)
	case "assert-field-guide-learned":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertFieldGuideLearned(step.Creature, step.Name)
	case "spell-set-next":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.Key(keybind.KeyE, step.Name)
	case "spell-set-prev":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.Key(keybind.KeyW, step.Name)
	case "spell-set-select":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.Key(keybind.KeyR, step.Name)
	case "assert-spell-set-row":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertSpellSetRow(step.Row, step.Name)
	case "assert-quickbar-expanded":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertQuickbarExpanded(step.Active, step.Name)
	case "toggle-expanded-quickbar":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.add(0, step.Name, legacy.Nox_xxx_quickBarToggle_460920)
	case "set-quickbar-spell":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.SetQuickbarSpell(step.Spell, step.Slot, step.Name)
	case "assert-quickbar-spell":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertQuickbarSpell(step.Spell, step.Slot, step.Name)
	case "assert-last-spell-slot":
		if dt != 0 {
			sc.Wait(dt, "")
		}
		sc.AssertLastSpellSlot(step.Slot, step.Name)
	default:
		return false
	}
	return true
}
