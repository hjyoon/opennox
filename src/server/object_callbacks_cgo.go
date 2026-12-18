//go:build cgo

package server

import (
	"os"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/legacy/common/ccall"
)

func callForeignObjectXfer(addr unsafe.Pointer, obj *Object, context unsafe.Pointer) int32 {
	return int32(ccall.CallIntPtr2(addr, obj.CObj(), context))
}

func wrapForeignObjectCreate(cfnc unsafe.Pointer) CreateFunc {
	return func(obj *Object) {
		ccall.CallVoidPtr(cfnc, obj.CObj())
	}
}

func wrapForeignObjectInit(cfnc unsafe.Pointer) InitFunc {
	return func(obj *Object) {
		ccall.CallVoidPtr(cfnc, obj.CObj())
	}
}

func wrapForeignObjectUpdate(cfnc unsafe.Pointer) UpdateFunc {
	return func(obj *Object) {
		if traceCObjectUpdates != "" {
			name := objectUpdateName(cfnc)
			if traceCObjectUpdates == "1" || traceCObjectUpdates == name {
				writeCObjectUpdateTrace(os.Stderr, name, cfnc, obj)
			}
		}
		ccall.CallVoidPtr(cfnc, obj.CObj())
	}
}

func wrapForeignObjectCollide(cfnc unsafe.Pointer) CollideFunc {
	return func(obj, other *Object, collision unsafe.Pointer) {
		ccall.CallVoidUPtr3(
			cfnc,
			uintptr(obj.CObj()),
			uintptr(toObjectC(other)),
			uintptr(collision),
		)
	}
}

func wrapForeignObjectUse(cfnc unsafe.Pointer) UseResultFunc {
	return func(owner, item *Object) int32 {
		return int32(ccall.CallIntPtr2(cfnc, owner.CObj(), item.CObj()))
	}
}

func wrapForeignObjectDeath(cfnc unsafe.Pointer) DeathFunc {
	return func(obj *Object) {
		ccall.CallVoidPtr(cfnc, obj.CObj())
	}
}

func wrapForeignObjectDrop(cfnc unsafe.Pointer) DropFunc {
	return func(obj, obj2 *Object, pos *types.Pointf) int32 {
		return int32(ccall.CallIntPtr3(cfnc, obj.CObj(), obj2.CObj(), unsafe.Pointer(pos)))
	}
}

func wrapForeignObjectPickup(cfnc unsafe.Pointer) PickupFunc {
	return func(owner, item *Object, reportPickup, reportEquip int) bool {
		return callForeignObjectPickup(cfnc, owner, item, uintptr(reportPickup), uintptr(reportEquip)) != 0
	}
}

func callForeignObjectDamage(addr unsafe.Pointer, target, source, weapon *Object, damage int32, typ object.DamageType) bool {
	return ccall.CallIntUPtr5(addr, uintptr(target.CObj()), uintptr(source.CObj()), uintptr(weapon.CObj()),
		uintptr(uint32(damage)), uintptr(uint32(typ))) != 0
}

func callForeignObjectPickup(addr unsafe.Pointer, owner, item *Object, reportPickup, reportEquip uintptr) int32 {
	return int32(ccall.CallIntUPtr4(addr, uintptr(owner.CObj()), uintptr(item.CObj()), reportPickup, reportEquip))
}

func callForeignRespawnInit(addr unsafe.Pointer, item *Object, value uint32) {
	ccall.CallVoidUPtr2(addr, uintptr(item.CObj()), uintptr(value))
}

func callForeignModifierAttackEffect(addr unsafe.Pointer, effect *ModifierEff, item, owner, target *Object, context unsafe.Pointer) {
	ccall.CallVoidPtr5(addr, effect.C(), item.CObj(), owner.CObj(), target.CObj(), context)
}

func callForeignModifierUpdateEffect(addr unsafe.Pointer, effect *ModifierEff, item *Object) {
	ccall.CallVoidPtr3(addr, effect.C(), item.CObj(), nil)
}

func callForeignModifierEngageEffect(addr unsafe.Pointer, effect *ModifierEff, owner, item *Object) {
	ccall.CallVoidPtr3(addr, effect.C(), owner.CObj(), item.CObj())
}
