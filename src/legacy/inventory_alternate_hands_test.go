package legacy

import (
	"testing"
	"time"

	"github.com/opennox/libs/noxnet/netmsg"
)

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
