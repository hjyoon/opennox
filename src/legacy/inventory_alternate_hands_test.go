package legacy

import (
	"bytes"
	"testing"
	"time"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
	"github.com/opennox/opennox/v1/client"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type alternatePickupTestClient struct {
	Client
	item *client.Drawable
}

func (c alternatePickupTestClient) NewDrawableForThing_45A240(index int) *client.Drawable {
	if index == int(c.item.TypeIDVal) {
		return c.item
	}
	return nil
}

type alternatePickupTestServer struct {
	Server
	core *server.Server
}

func (s alternatePickupTestServer) S() *server.Server { return s.core }

func TestInventoryPickupFillsEmptyAlternateHandsAfterSwap(t *testing.T) {
	hammer, freeHammer := alloc.New(client.Drawable{})
	t.Cleanup(freeHammer)
	*hammer = client.Drawable{
		TypeIDVal: 302, ObjClass: object.ClassWeapon, ObjSubClass: object.SubClass(object.WeaponHammer),
	}
	weapon, freeWeapon := alloc.New(client.Drawable{})
	t.Cleanup(freeWeapon)
	*weapon = client.Drawable{NetCode32: 12, ObjClass: object.ClassWeapon}
	shield, freeShield := alloc.New(client.Drawable{})
	t.Cleanup(freeShield)
	*shield = client.Drawable{NetCode32: 13, ObjClass: object.ClassArmor, ObjSubClass: object.SubClass(object.ArmorShield)}
	srv := server.New(nil, nil, strman.New())
	t.Cleanup(srv.Close)
	srv.NetList.Init()
	t.Cleanup(srv.NetList.Free)

	oldGrid, oldEquipment, oldHands := *inventoryGrid, inventoryOwner.equipped, inventoryAlternateHands
	oldSelected, oldPrevious := clientItemStorageNative.secondarySelected, clientItemStorageNative.secondaryPrevious
	oldDequip, oldClient, oldServer, oldFlags := weaponAwaitingDequip_6D7BF0, GetClient, GetServer, noxflags.GetGame()
	t.Cleanup(func() {
		*inventoryGrid, inventoryOwner.equipped, inventoryAlternateHands = oldGrid, oldEquipment, oldHands
		clientItemStorageNative.secondarySelected, clientItemStorageNative.secondaryPrevious = oldSelected, oldPrevious
		weaponAwaitingDequip_6D7BF0, GetClient, GetServer = oldDequip, oldClient, oldServer
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
	})
	clear(inventoryGrid[:])
	inventoryOwner.equipped = [9]*client.Drawable{7: weapon, 8: shield}
	clientItemStorageNative.secondarySelected = 0
	weaponAwaitingDequip_6D7BF0, inventoryAlternateHands.pending = nil, nil
	clearInventoryAlternateShield()
	inventoryAlternateHands.shieldSelected = true
	inventoryAlternateHands.emptyWeapon = true
	GetClient = func() Client { return alternatePickupTestClient{item: hammer} }
	GetServer = func() Server { return alternatePickupTestServer{core: srv} }
	noxflags.SetGame(noxflags.GameHost)

	const hammerCode = 499
	if !insertNewInventoryItem(hammerCode, hammer.TypeIDVal, &itemAmountAttributes{}, nil) {
		t.Fatal("failed to insert picked-up hammer")
	}
	if cell := savedAlternateWeaponCell(); cell == nil || cell.drawable != hammer || cell.codes[0] != hammerCode || cell.alternate == 0 {
		t.Fatal("picked-up hammer was not selected as the alternate weapon")
	}
	if inventoryAlternateHands.shieldSelected || inventoryAlternateHands.emptyWeapon {
		t.Fatal("selected alternate retained empty-hand state")
	}
	if inventoryOwner.equipped[7] != weapon || inventoryOwner.equipped[8] != shield {
		t.Fatal("picking up the alternate weapon changed the equipped weapon or shield")
	}
	if got := srv.NetList.CopyPacketsA(server.HostPlayerIndex, netlist.Kind0); !bytes.Equal(got, []byte{byte(netmsg.MSG_REPORT_SECONDARY_WEAPON), 0xf3, 0x01}) {
		t.Fatalf("secondary weapon packet = %x, want code %d", got, hammerCode)
	}
}

func TestInventoryAlternateHandsWaitsForWeaponBeforeChangingShield(t *testing.T) {
	start := time.Unix(1, 0)
	swap := inventoryHandSwap{
		previous: inventoryHandCodes{17, 30}, target: inventoryHandCodes{18, 31},
		selected: [inventoryHandCount]bool{true, true},
	}
	if op, code, done := swap.next(swap.previous, start); op != netmsg.MSG_TRY_EQUIP || code != 18 || done {
		t.Fatalf("first request = %v %d done=%t, want equip weapon 18", op, code, done)
	}
	if op, code, done := swap.next(swap.previous, start.Add(time.Second)); op != 0 || code != 0 || done {
		t.Fatalf("request while waiting for weapon = %v %d done=%t", op, code, done)
	}
	current := inventoryHandCodes{18, 30}
	if op, code, done := swap.next(current, start.Add(time.Second)); op != netmsg.MSG_TRY_EQUIP || code != 31 || done {
		t.Fatalf("second request = %v %d done=%t, want equip shield 31", op, code, done)
	}
	if op, code, done := swap.next(current, start.Add(4*time.Second)); op != 0 || code != 0 || !done {
		t.Fatalf("rejected shield request should expire: %v %d done=%t", op, code, done)
	}
	if !swap.changed(inventoryWeaponHand, current) || swap.changed(inventoryShieldHand, current) {
		t.Fatal("only the confirmed weapon change can replace an alternate item")
	}
}

func TestInventoryAlternateHandsCanReturnToEmptyShieldHand(t *testing.T) {
	start := time.Unix(1, 0)
	swap := inventoryHandSwap{
		previous: inventoryHandCodes{17, 30}, target: inventoryHandCodes{17, 0},
		selected: [inventoryHandCount]bool{false, true},
	}
	if op, code, done := swap.next(swap.previous, start); op != netmsg.MSG_TRY_DEQUIP || code != 30 || done {
		t.Fatalf("shield-only request = %v %d done=%t, want dequip shield 30", op, code, done)
	}
	if op, code, done := swap.next(swap.target, start); op != 0 || code != 0 || !done {
		t.Fatalf("after shield report = %v %d done=%t", op, code, done)
	}
	if swap.changed(inventoryWeaponHand, swap.target) || !swap.changed(inventoryShieldHand, swap.target) {
		t.Fatal("the main weapon should stay in hand during a shield-only switch")
	}
}

func TestInventoryAlternateHandsKeepSharedShieldEquipped(t *testing.T) {
	start := time.Unix(1, 0)
	swap := inventoryHandSwap{
		previous: inventoryHandCodes{17, 30}, target: inventoryHandCodes{18, 30},
		selected: [inventoryHandCount]bool{true, true},
	}
	if op, code, done := swap.next(swap.previous, start); op != netmsg.MSG_TRY_EQUIP || code != 18 || done {
		t.Fatalf("first request = %v %d done=%t, want equip weapon 18", op, code, done)
	}
	if op, code, done := swap.next(swap.target, start); op != 0 || code != 0 || !done {
		t.Fatalf("after weapon report = %v %d done=%t, want no request for the shared shield", op, code, done)
	}
	if !swap.changed(inventoryWeaponHand, swap.target) || swap.changed(inventoryShieldHand, swap.target) {
		t.Fatal("the shared shield should stay assigned to the alternate slot")
	}
}

func TestInventoryAlternateHandsKeepSharedWeaponEquipped(t *testing.T) {
	start := time.Unix(1, 0)
	swap := inventoryHandSwap{
		previous: inventoryHandCodes{17, 30}, target: inventoryHandCodes{17, 31},
		selected: [inventoryHandCount]bool{true, true},
	}
	if op, code, done := swap.next(swap.previous, start); op != netmsg.MSG_TRY_EQUIP || code != 31 || done {
		t.Fatalf("first request = %v %d done=%t, want equip shield 31", op, code, done)
	}
	if op, code, done := swap.next(swap.target, start); op != 0 || code != 0 || !done {
		t.Fatalf("after shield report = %v %d done=%t, want no request for the shared weapon", op, code, done)
	}
	if swap.changed(inventoryWeaponHand, swap.target) || !swap.changed(inventoryShieldHand, swap.target) {
		t.Fatal("the shared weapon should stay assigned to the alternate slot")
	}
}

func TestInventoryAlternateHandsKeepsWeaponUntilShieldIsAccepted(t *testing.T) {
	start := time.Unix(1, 0)
	swap := inventoryHandSwap{
		previous: inventoryHandCodes{17, 0}, target: inventoryHandCodes{0, 30},
		selected: [inventoryHandCount]bool{true, true},
	}
	if op, code, done := swap.next(swap.previous, start); op != netmsg.MSG_TRY_EQUIP || code != 30 || done {
		t.Fatalf("first request = %v %d done=%t, want equip shield 30 without dequipping the weapon", op, code, done)
	}
	if op, code, done := swap.next(swap.previous, start.Add(time.Second)); op != 0 || code != 0 || done {
		t.Fatalf("request while waiting for shield = %v %d done=%t", op, code, done)
	}
	if op, code, done := swap.next(swap.previous, start.Add(4*time.Second)); op != 0 || code != 0 || !done {
		t.Fatalf("rejected shield must leave the weapon in hand: %v %d done=%t", op, code, done)
	}
	if swap.changed(inventoryWeaponHand, swap.previous) || swap.changed(inventoryShieldHand, swap.previous) {
		t.Fatal("a rejected shield should not change either hand or the alternate slot")
	}
}
