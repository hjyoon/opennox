package legacy

import (
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func loadItemRespawnRegistration_4EC5E0() uint32 {
	return itemRespawnRegistrationEnabled_5B9190
}

func storeItemRespawnRegistration_4EC5E0(value uint32) {
	itemRespawnRegistrationEnabled_5B9190 = value
}

func respawnAddLoadHead4EC5E0() *respawnRecord4EC5E0 {
	return itemRespawnStorage.head
}

func respawnAddStoreHead4EC5E0(value *respawnRecord4EC5E0) {
	storeForeignPointer(unsafe.Pointer(&itemRespawnStorage.head), unsafe.Pointer(value))
}

// Nox_xxx_respawnAdd_4EC5E0 restores GAME.EXE 004EC5E0 while retaining the
// native list representation consumed by the adjacent legacy routines.
func Nox_xxx_respawnAdd_4EC5E0(obj *server.Object) {
	server.RespawnAdd4EC5E0(obj, server.RespawnAddHooks4EC5E0[
		*server.Object, *respawnRecord4EC5E0, unsafe.Pointer, unsafe.Pointer,
	]{
		LoadRegistrationEnabled: loadItemRespawnRegistration_4EC5E0,
		LoadAllocator:           respawnAllocatorLoad4ECA60,
		AllocZero: func(allocator unsafe.Pointer) *respawnRecord4EC5E0 {
			return (*respawnRecord4EC5E0)(alloc.AsClass(allocator).NewObject())
		},
		LoadTypeInd: func(obj *server.Object) uint16 {
			return obj.TypeInd
		},
		StoreObject: func(rec *respawnRecord4EC5E0, obj *server.Object) {
			rec.Object = obj
		},
		StoreTypeInd: func(rec *respawnRecord4EC5E0, value uint32) {
			rec.TypeInd = value
		},
		LoadPositionXBits: func(obj *server.Object) uint32 {
			return math.Float32bits(obj.WorldPosition.X)
		},
		StorePositionXBits: func(rec *respawnRecord4EC5E0, value uint32) {
			rec.X = math.Float32frombits(value)
		},
		LoadPositionYBits: func(obj *server.Object) uint32 {
			return math.Float32bits(obj.WorldPosition.Y)
		},
		StorePositionYBits: func(rec *respawnRecord4EC5E0, value uint32) {
			rec.Y = math.Float32frombits(value)
		},
		LoadDirection: func(obj *server.Object) uint16 {
			return uint16(obj.FacingDirection)
		},
		StoreDirection: func(rec *respawnRecord4EC5E0, value uint16) {
			rec.Direction = value
		},
		LoadClass: func(obj *server.Object) uint32 {
			return uint32(obj.ObjClass)
		},
		CopyModifierAttrs: func(rec *respawnRecord4EC5E0, obj *server.Object) {
			src := (*server.ModifierInitData)(obj.InitData)
			for i := range src.Modifiers {
				rec.Attrs.Modifiers[i] = src.Modifiers[i]
			}
			rec.Attrs.TrailingWord = src.TrailingWord
		},
		WeaponEquipFlags: objectNPCWeaponEquipFlags,
		LoadUseData: func(obj *server.Object) unsafe.Pointer {
			return obj.UseData.Ptr
		},
		LoadUseByte: func(data unsafe.Pointer, index uint32) uint8 {
			return *(*uint8)(unsafe.Add(data, uintptr(index)))
		},
		StoreRemainingAmmoCharges: func(rec *respawnRecord4EC5E0, value uint8) {
			rec.RemainingAmmoCharges = value
		},
		StoreAmmoCapacityOrReloadCount: func(rec *respawnRecord4EC5E0, value uint8) {
			rec.AmmoCapacityOrReloadCount = value
		},
		LoadHead: respawnAddLoadHead4EC5E0,
		StoreNext: func(rec *respawnRecord4EC5E0, next *respawnRecord4EC5E0) {
			rec.Next = next
		},
		StorePrev: func(rec *respawnRecord4EC5E0, prev *respawnRecord4EC5E0) {
			rec.Prev = prev
		},
		StoreHead: respawnAddStoreHead4EC5E0,
	})
}
