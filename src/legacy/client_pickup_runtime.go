package legacy

import (
	"time"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/memmap"
)

type alternateWeaponPickup struct {
	typeID  uint32
	expires time.Time
}

var pendingAlternateWeaponPickups = make(map[uint32]alternateWeaponPickup)

func Nox_xxx_clientPickup_46C140(drawable *client.Drawable) {
	gold := memmap.PtrT[[3]uint32](0x5D4594, 1064928)
	if gold[0] == 0 {
		things := &GetClient().Cli().Things
		gold[0] = uint32(things.IndByID("Gold"))
		gold[1] = uint32(things.IndByID("QuestGoldPile"))
		gold[2] = uint32(things.IndByID("QuestGoldChest"))
	}
	if drawable == nil {
		return
	}
	typeID := drawable.TypeIDVal
	if typeID == gold[0] || typeID == gold[1] || typeID == gold[2] || inventoryCapacity(typeID, 1) != 0 {
		if sendInventoryItem(netmsg.MSG_TRY_GET, drawable) != 0 &&
			drawable.Class().HasAny(object.ClassWeapon|object.ClassWand) &&
			!inventoryAlternateWeaponBlocksShield(drawable) {
			now := time.Now()
			for code, pickup := range pendingAlternateWeaponPickups {
				if !now.Before(pickup.expires) {
					delete(pendingAlternateWeaponPickups, code)
				}
			}
			if code := objectFieldDrawableCode578B00(drawable) & 0x7fff; code != 0 {
				pendingAlternateWeaponPickups[code] = alternateWeaponPickup{typeID, now.Add(5 * time.Second)}
			}
		}
		return
	}
	Nox_xxx_clientPlaySoundSpecial_452D80(925, 100)
	printCenteredText445490(loadLocalizedString("pickup.c:CarryingTooMuch", `C:\\NoxPost\\src\\Client\\Gui\\GameWin\\gamewin.c`))
}
