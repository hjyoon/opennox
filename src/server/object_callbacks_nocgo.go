//go:build !cgo

package server

import (
	"unsafe"

	"github.com/opennox/libs/object"
)

func callForeignObjectXfer(unsafe.Pointer, *Object, unsafe.Pointer) int32 {
	panic("unregistered native object transfer callback")
}

var (
	wrapForeignObjectCreate  func(unsafe.Pointer) CreateFunc
	wrapForeignObjectInit    func(unsafe.Pointer) InitFunc
	wrapForeignObjectUpdate  func(unsafe.Pointer) UpdateFunc
	wrapForeignObjectCollide func(unsafe.Pointer) CollideFunc
	wrapForeignObjectUse     func(unsafe.Pointer) UseResultFunc
	wrapForeignObjectDeath   func(unsafe.Pointer) DeathFunc
	wrapForeignObjectDrop    func(unsafe.Pointer) DropFunc
	wrapForeignObjectPickup  func(unsafe.Pointer) PickupFunc
)

func callForeignObjectDamage(unsafe.Pointer, *Object, *Object, *Object, int32, object.DamageType) bool {
	panic("unregistered native object damage callback")
}

func callForeignObjectPickup(unsafe.Pointer, *Object, *Object, uintptr, uintptr) int32 {
	panic("unregistered native object pickup callback")
}

func callForeignRespawnInit(unsafe.Pointer, *Object, uint32) {
	panic("unregistered native object initializer")
}

func callForeignModifierAttackEffect(unsafe.Pointer, *ModifierEff, *Object, *Object, *Object, unsafe.Pointer) {
	panic("unregistered native modifier attack callback")
}

func callForeignModifierUpdateEffect(unsafe.Pointer, *ModifierEff, *Object) {
	panic("unregistered native modifier update callback")
}

func callForeignModifierEngageEffect(unsafe.Pointer, *ModifierEff, *Object, *Object) {
	panic("unregistered native modifier equipment callback")
}
