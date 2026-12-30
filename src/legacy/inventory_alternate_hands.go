package legacy

import (
	"time"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/opennox/v1/client"
	noxflags "github.com/opennox/opennox/v1/common/flags"
)

const (
	inventoryWeaponHand = iota
	inventoryShieldHand
	inventoryHandCount
)

type inventoryHandCodes [inventoryHandCount]uint32

type inventoryHandSwap struct {
	previous, target inventoryHandCodes
	selected         [inventoryHandCount]bool
	step             int
	waiting          bool
	deadline         time.Time
}

type inventoryAlternateSelection struct {
	shield         uint32
	shieldSelected bool // An empty shield hand can be the return side of a swap.
	emptyWeapon    bool // The return side of a paired swap can also be unarmed.
	returnWeapon   uint32
}

// The server still owns the original secondary weapon entry. The client keeps
// the alternate shield and applies it with ordinary inventory equip requests.
var inventoryAlternateHands struct {
	inventoryAlternateSelection
	previousSelection inventoryAlternateSelection
	pending           *inventoryHandSwap
}

func inventoryAlternateWeaponDrawable() *client.Drawable {
	if cell := savedAlternateWeaponCell(); cell != nil && cell.count != 0 {
		return cell.drawable
	}
	return nil
}

func InventoryAlternateShieldDrawable() *client.Drawable {
	if code := inventoryAlternateHands.shield; code != 0 {
		return findClientInventoryDrawable_4676D0(code)
	}
	return nil
}

func inventoryShieldDrawable(item *client.Drawable) bool {
	return item != nil && item.Class().Has(object.ClassArmor) && item.SubClass().AsArmor().Has(object.ArmorShield)
}

func inventoryWeaponBlocksShield(weapon *client.Drawable) bool {
	return weapon != nil && clientInventoryAmmo(weapon.TypeIDVal)&shieldConflictingWeaponMask != 0
}

func inventoryAlternateWeaponBlocksShield(weapon *client.Drawable) bool {
	// A quiver in the legacy secondary entry reloads a bow. It cannot be
	// combined with the shield entry as a weapon.
	return weapon != nil && clientInventoryAmmo(weapon.TypeIDVal)&(shieldConflictingWeaponMask|2) != 0
}

func clearInventoryAlternateShield() {
	inventoryAlternateHands.inventoryAlternateSelection = inventoryAlternateSelection{}
	inventoryAlternateHands.previousSelection = inventoryAlternateSelection{}
}

func selectInventoryAlternateWeapon(cell *inventoryCell, index uint32) {
	if inventoryAlternateHands.pending != nil || weaponAwaitingDequip_6D7BF0 != nil {
		return
	}
	if cell != nil && cell == savedAlternateWeaponCell() && cell.codes[0] == cell.codes[index] {
		return
	}
	clearsShield := inventoryAlternateHands.shield != 0 && inventoryAlternateWeaponBlocksShield(cell.drawable)
	if clearsShield && inventoryAlternateWeaponLacksStrength(cell.drawable.TypeIDVal, cell.codes[index]) {
		printInventoryMessage("Weapon2CantUse")
		return
	}
	previous := inventoryAlternateHands.inventoryAlternateSelection
	if inventoryAlternateHands.shield == 0 || clearsShield {
		clearInventoryAlternateShield()
	}
	inventoryAlternateHands.emptyWeapon = false
	setInventoryAlternateItem(cell, index)
	// The original server reports only a rejection. Keep the off-hand state
	// for the same selection as the previous weapon code until it is replaced.
	inventoryAlternateHands.previousSelection = previous
}

func inventoryAlternateWeaponLacksStrength(typeIndex, code uint32) bool {
	world := GetServer().S()
	if noxflags.HasGame(noxflags.GameHost) {
		// The listen server can check the live item using GAME.EXE 004F3180.
		if owner := world.Players.HostUnit(); owner != nil {
			item := playerInventoryFindNetCode41AC30(owner, code)
			return item != nil && world.PlayerCheckStrength4F3180(owner, item) == 0
		}
		return false
	}
	player := LocalClientPlayer_853BB0()
	if player == nil {
		return false
	}
	strength := player.Info().Strength()
	// Allow host validation while waiting for the first MSG_REPORT_STATS.
	if strength == 0 {
		return false
	}
	weapon := world.Modif.WeaponDefinitionByType_413250(int(typeIndex))
	return weapon != nil && strength < uint32(weapon.RequiredStrength)
}

func selectInventoryAlternateShield(code uint32) {
	if inventoryAlternateHands.pending != nil || weaponAwaitingDequip_6D7BF0 != nil {
		return
	}
	if inventoryAlternateWeaponBlocksShield(inventoryAlternateWeaponDrawable()) {
		setInventoryAlternate(nil)
	}
	inventoryAlternateHands.previousSelection = inventoryAlternateSelection{}
	// The same shield may be selected by both loadouts.
	inventoryAlternateHands.shield = code
	inventoryAlternateHands.shieldSelected = true
	inventoryAlternateHands.emptyWeapon = false
}

func inventoryCurrentHandCodes() inventoryHandCodes {
	var current inventoryHandCodes
	if weapon := inventoryCurrentWeapon_4615C0(); weapon != nil && weapon.Class().HasAny(equipmentWeaponClasses) {
		current[inventoryWeaponHand] = weapon.NetCode32
	}
	if shield := inventoryEquippedShieldDrawable(); shield != nil {
		current[inventoryShieldHand] = shield.NetCode32
	}
	return current
}

func switchInventoryAlternateHands(current inventoryHandCodes, cell *inventoryCell) bool {
	if inventoryAlternateHands.pending != nil || weaponAwaitingDequip_6D7BF0 != nil {
		return false
	}
	target := current
	target[inventoryShieldHand] = inventoryAlternateHands.shield
	switchWeapon := inventoryAlternateHands.emptyWeapon || !inventoryAlternateHands.shieldSelected
	if cell != nil && cell.count != 0 && cell.drawable != nil {
		target[inventoryWeaponHand] = cell.codes[0]
		switchWeapon = true
	} else if switchWeapon || target[inventoryShieldHand] != 0 && inventoryWeaponBlocksShield(inventoryCurrentWeapon_4615C0()) {
		target[inventoryWeaponHand] = 0
		switchWeapon = true
	}
	return startInventoryHandSwap(current, target, [inventoryHandCount]bool{switchWeapon, true})
}

func startInventoryHandSwap(current, target inventoryHandCodes, selected [inventoryHandCount]bool) bool {
	if current == target {
		return false
	}
	inventoryAlternateHands.pending = &inventoryHandSwap{previous: current, target: target, selected: selected}
	UpdateInventoryAlternateHands()
	return true
}

// next waits for each hand's report before asking the host to change the next
// one. Equip a requested shield before clearing the weapon hand so a rejected
// shield never disarms the player. Stock hosts remove conflicting weapons
// themselves once the shield is accepted.
func (s *inventoryHandSwap) next(current inventoryHandCodes, now time.Time) (netmsg.Op, uint32, bool) {
	order := [inventoryHandCount]int{inventoryWeaponHand, inventoryShieldHand}
	if s.selected[inventoryShieldHand] && s.target[inventoryWeaponHand] == 0 && s.target[inventoryShieldHand] != 0 {
		order = [inventoryHandCount]int{inventoryShieldHand, inventoryWeaponHand}
	}
	for s.step < inventoryHandCount {
		hand := order[s.step]
		if !s.selected[hand] || current[hand] == s.target[hand] {
			s.step++
			s.waiting = false
			continue
		}
		if s.waiting {
			return 0, 0, !now.Before(s.deadline)
		}
		s.waiting = true
		s.deadline = now.Add(3 * time.Second)
		if target := s.target[hand]; target != 0 {
			return netmsg.MSG_TRY_EQUIP, target, false
		}
		return netmsg.MSG_TRY_DEQUIP, current[hand], false
	}
	return 0, 0, true
}

func (s *inventoryHandSwap) changed(hand int, current inventoryHandCodes) bool {
	return s.selected[hand] && s.previous[hand] != s.target[hand] && current[hand] == s.target[hand]
}

func UpdateInventoryAlternateHands() {
	swap := inventoryAlternateHands.pending
	if swap == nil {
		return
	}
	current := inventoryCurrentHandCodes()
	op, code, done := swap.next(current, time.Now())
	if code != 0 {
		if sendInventoryHandSwapRequest(op, code) {
			return
		}
	} else if !done {
		return
	}
	commitInventoryHandSwap(swap, current)
}

func sendInventoryHandSwapRequest(op netmsg.Op, code uint32) bool {
	item := findClientInventoryDrawable_4676D0(code)
	if item == nil {
		return false
	}
	originalCode := item.NetCode32
	item.NetCode32 = code
	sent := sendInventoryItem(op, item) != 0
	item.NetCode32 = originalCode
	return sent
}

func commitInventoryHandSwap(swap *inventoryHandSwap, current inventoryHandCodes) {
	inventoryAlternateHands.pending = nil
	lostReturnWeapon := false
	if swap.changed(inventoryWeaponHand, current) {
		var cell *inventoryCell
		code := swap.previous[inventoryWeaponHand]
		if code != 0 {
			cell, _ = findInventoryCode(code)
		}
		setInventoryAlternate(cell)
		if cell != nil {
			inventoryAlternateHands.returnWeapon = cell.codes[0]
		}
		inventoryAlternateHands.emptyWeapon = code == 0
		lostReturnWeapon = code != 0 && cell == nil
	}
	if swap.changed(inventoryShieldHand, current) {
		inventoryAlternateHands.previousSelection = inventoryAlternateSelection{}
		code := swap.previous[inventoryShieldHand]
		if findClientInventoryDrawable_4676D0(code) == nil {
			code = 0
		}
		inventoryAlternateHands.shield = code
		inventoryAlternateHands.shieldSelected = code != 0 || swap.previous[inventoryShieldHand] == 0
	}
	if lostReturnWeapon && inventoryAlternateHands.shield == 0 {
		clearInventoryAlternateShield()
	}
}
