package server

import "github.com/opennox/libs/object"

// The low-byte mask at GAME.EXE 004EC65A (PE32 0x0EC65A) selects Quiver
// and FanChakram, both backed by AmmoUse. WeaponShuriken is the FanChakram bit.
const respawnAmmoWeaponMask = uint8(object.WeaponQuiver | object.WeaponShuriken)

// RespawnAddHooks4EC5E0 separates the pointer-width-independent GAME.EXE
// contract from the legacy allocator, object, record, and list storage.
type RespawnAddHooks4EC5E0[O any, R comparable, A any, U any] struct {
	LoadRegistrationEnabled        func() uint32
	LoadAllocator                  func() A
	AllocZero                      func(A) R
	LoadTypeInd                    func(O) uint16
	StoreObject                    func(R, O)
	StoreTypeInd                   func(R, uint32)
	LoadPositionXBits              func(O) uint32
	StorePositionXBits             func(R, uint32)
	LoadPositionYBits              func(O) uint32
	StorePositionYBits             func(R, uint32)
	LoadDirection                  func(O) uint16
	StoreDirection                 func(R, uint16)
	LoadClass                      func(O) uint32
	CopyModifierAttrs              func(R, O)
	WeaponEquipFlags               func(O) uint32
	LoadAmmoData                   func(O) U
	LoadAmmoRemainingCharges       func(U) uint8
	LoadAmmoCapacityOrReloadCount  func(U) uint8
	StoreRemainingAmmoCharges      func(R, uint8)
	StoreAmmoCapacityOrReloadCount func(R, uint8)
	LoadHead                       func() R
	StoreNext                      func(R, R)
	StorePrev                      func(R, R)
	StoreHead                      func(R)
}

// RespawnAdd4EC5E0 preserves GAME.EXE 004EC5E0. In particular, the list head
// is not cached at entry: it is loaded once for the new record's next link and
// then loaded again for the old head's prev link and the function result.
func RespawnAdd4EC5E0[O any, R comparable, A any, U any](obj O, hooks RespawnAddHooks4EC5E0[O, R, A, U]) R {
	var zero R
	if hooks.LoadRegistrationEnabled() == 0 {
		return zero
	}
	allocator := hooks.LoadAllocator()
	rec := hooks.AllocZero(allocator)
	if rec == zero {
		return zero
	}

	typeInd := hooks.LoadTypeInd(obj)
	hooks.StoreObject(rec, obj)
	hooks.StoreTypeInd(rec, uint32(typeInd))
	x := hooks.LoadPositionXBits(obj)
	hooks.StorePositionXBits(rec, x)
	y := hooks.LoadPositionYBits(obj)
	hooks.StorePositionYBits(rec, y)
	direction := hooks.LoadDirection(obj)
	hooks.StoreDirection(rec, direction)

	if hooks.LoadClass(obj)&0x13001000 != 0 {
		hooks.CopyModifierAttrs(rec, obj)
	}
	if hooks.LoadClass(obj)&0x01000000 != 0 {
		flags := hooks.WeaponEquipFlags(obj)
		if uint8(flags)&respawnAmmoWeaponMask != 0 {
			ammo := hooks.LoadAmmoData(obj)
			remainingAmmoCharges := hooks.LoadAmmoRemainingCharges(ammo)
			hooks.StoreRemainingAmmoCharges(rec, remainingAmmoCharges)
			ammoCapacityOrReloadCount := hooks.LoadAmmoCapacityOrReloadCount(ammo)
			hooks.StoreAmmoCapacityOrReloadCount(rec, ammoCapacityOrReloadCount)
		}
	}

	hooks.StorePrev(rec, zero)
	firstHead := hooks.LoadHead()
	hooks.StoreNext(rec, firstHead)
	secondHead := hooks.LoadHead()
	if secondHead != zero {
		hooks.StorePrev(secondHead, rec)
	}
	hooks.StoreHead(rec)
	return secondHead
}
