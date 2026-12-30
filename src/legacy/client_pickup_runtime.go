package legacy

import (
	"time"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
)

const pickupGoldTypeIndicesOffset_6D8574 = 0x6D8574 - 0x5D4594

type pickupGoldTypeIndices struct {
	gold           uint32 // GAME.EXE 0046C159 stores this index at 006D8574.
	questGoldPile  uint32 // 0046C168 stores this index at 006D8578.
	questGoldChest uint32 // 0046C175 stores this index at 006D857C.
}

type alternateWeaponPickup struct {
	typeID  uint32
	expires time.Time
}

var pendingAlternateWeaponPickups = make(map[uint32]alternateWeaponPickup)

// RequestItemPickup_46C140 checks inventory capacity and queues MSG_TRY_GET.
// GAME.EXE 0046C140 is at PE32 file offset 0x6C140.
func RequestItemPickup_46C140(drawable *client.Drawable) {
	TryQueueItemPickup(drawable)
}

// TryQueueItemPickup reports whether MSG_TRY_GET entered the send queue.
func TryQueueItemPickup(drawable *client.Drawable) bool {
	currencyTypes := memmap.PtrT[pickupGoldTypeIndices](0x5D4594, pickupGoldTypeIndicesOffset_6D8574)
	if currencyTypes.gold == 0 {
		things := &GetClient().Cli().Things
		currencyTypes.gold = uint32(things.IndByID("Gold"))
		currencyTypes.questGoldPile = uint32(things.IndByID("QuestGoldPile"))
		currencyTypes.questGoldChest = uint32(things.IndByID("QuestGoldChest"))
	}
	if drawable == nil {
		return false
	}
	itemTypeIndex := drawable.TypeIDVal
	if itemTypeIndex == currencyTypes.gold || itemTypeIndex == currencyTypes.questGoldPile ||
		itemTypeIndex == currencyTypes.questGoldChest || checkInventoryItemCapacity_467B00(itemTypeIndex, 1) != 0 {
		queued := sendInventoryItem(netmsg.MSG_TRY_GET, drawable) != 0
		if queued &&
			drawable.Class().HasAny(object.ClassWeapon|object.ClassWand) &&
			!inventoryAlternateWeaponBlocksShield(drawable) {
			now := time.Now()
			for code, pickup := range pendingAlternateWeaponPickups {
				if !now.Before(pickup.expires) {
					delete(pendingAlternateWeaponPickups, code)
				}
			}
			if code := objectFieldDrawableCode578B00(drawable) & 0x7fff; code != 0 {
				pendingAlternateWeaponPickups[code] = alternateWeaponPickup{itemTypeIndex, now.Add(5 * time.Second)}
			}
		}
		return queued
	}
	Nox_xxx_clientPlaySoundSpecial_452D80(sound.SoundNoCanDo, 100)
	printLocalizedCenterMessage("pickup.c:CarryingTooMuch", `C:\\NoxPost\\src\\Client\\Gui\\GameWin\\gamewin.c`)
	return false
}
