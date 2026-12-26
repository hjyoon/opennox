package legacy

import (
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func loadItemRespawnRegistration_4EC5E0() uint32 {
	return activeItemRespawns().registrationEnabled_5B9190
}

func storeItemRespawnRegistration_4EC5E0(value uint32) {
	activeItemRespawns().registrationEnabled_5B9190 = value
}

// Nox_xxx_respawnAdd_4EC5E0 restores GAME.EXE 004EC5E0 while retaining the
// native list representation consumed by the adjacent legacy routines.
func Nox_xxx_respawnAdd_4EC5E0(obj *server.Object) {
	activeItemRespawns().add_4EC5E0(obj, objectNPCWeaponEquipFlags)
}

// RegisterItemRespawnInServer_4EC5E0 uses the map's allocation pool and weapon definitions.
func RegisterItemRespawnInServer_4EC5E0(s Server, obj *server.Object) {
	itemRespawnsForServer(s).add_4EC5E0(obj, respawnWeaponEquipFlagsForWorld(s.S()))
}

func respawnWeaponEquipFlagsForWorld(world *server.Server) func(*server.Object) uint32 {
	if usesSharedMapState(world) {
		return objectNPCWeaponEquipFlags
	}
	return world.Weapons.Nox_xxx_weaponInventoryEquipFlags_415820
}

func (registry *ItemRespawnRegistry) add_4EC5E0(obj *server.Object, weaponEquipFlags func(*server.Object) uint32) {
	server.RespawnAdd4EC5E0(obj, server.RespawnAddHooks4EC5E0[
		*server.Object, *respawnRecord4EC5E0, unsafe.Pointer, *server.AmmoUseData,
	]{
		LoadRegistrationEnabled: func() uint32 { return registry.registrationEnabled_5B9190 },
		LoadAllocator:           func() unsafe.Pointer { return registry.allocator_7532A8 },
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
		WeaponEquipFlags: weaponEquipFlags,
		LoadAmmoData: func(obj *server.Object) *server.AmmoUseData {
			return obj.UseData.AsAmmo()
		},
		LoadAmmoRemainingCharges: func(ammo *server.AmmoUseData) uint8 {
			return ammo.RemainingCharges
		},
		LoadAmmoCapacityOrReloadCount: func(ammo *server.AmmoUseData) uint8 {
			return ammo.CapacityOrReloadCount
		},
		StoreRemainingAmmoCharges: func(rec *respawnRecord4EC5E0, value uint8) {
			rec.RemainingAmmoCharges = value
		},
		StoreAmmoCapacityOrReloadCount: func(rec *respawnRecord4EC5E0, value uint8) {
			rec.AmmoCapacityOrReloadCount = value
		},
		LoadHead: func() *respawnRecord4EC5E0 { return registry.head_7532AC },
		StoreNext: func(rec *respawnRecord4EC5E0, next *respawnRecord4EC5E0) {
			rec.Next = next
		},
		StorePrev: func(rec *respawnRecord4EC5E0, prev *respawnRecord4EC5E0) {
			rec.Prev = prev
		},
		StoreHead: func(rec *respawnRecord4EC5E0) { registry.head_7532AC = rec },
	})
}
