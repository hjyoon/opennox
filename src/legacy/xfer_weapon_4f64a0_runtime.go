package legacy

import (
	objectlib "github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

func weaponXferRuntimeDeps4F64A0(object *server.Object) mapEquipmentNativeDeps {
	srv := mapObjectTransferServer(object)
	return mapEquipmentRuntimeDeps(srv, srv.Modif.WeaponDefinitionByType_413250)
}

func weaponXferNative4F64A0(
	cf *cryptfile.CryptFile,
	object *server.Object,
	deps mapEquipmentNativeDeps,
) int32 {
	return weaponXfer4F64A0(
		object,
		weaponXferDeps4F64A0[
			*server.Object,
			*server.ModifierInitData,
			*server.ModifierEff,
			*server.ModifierEff,
			*server.WandUseData,
			*server.HealthData,
			*server.Modifier,
			*server.WeaponArmorUpdateData,
		]{
			mapObjectTransferDeps:      mapObjectTransferRuntimeDeps(cf, deps.transferInventory),
			mapEquipmentDurabilityDeps: deps.durabilityDeps(cf),
			applyLegacyEmptyModifiers: func(object *server.Object) {
				attrs := server.ModifierInitData{}
				forced := object.Class().Has(objectlib.ClassWand) &&
					uint32(object.SubClass())&weaponXferSubclassMask4F64A0 != 0
				if forced {
					// GAME.EXE initializes only the four pointer slots in this
					// legacy branch. Preserve the live native trailing value rather
					// than manufacturing architecture-dependent stack garbage.
					attrs.TrailingWord = object.InitDataModifier().TrailingWord
				}
				deps.applyModifiers(object, &attrs)
			},
			loadModifierData: func(object *server.Object) *server.ModifierInitData {
				return object.InitDataModifier()
			},
			loadModifierSlot: func(data *server.ModifierInitData, index int) *server.ModifierEff {
				return data.Modifiers[index]
			},
			modifierNameLength: func(modifier *server.ModifierEff) uint32 {
				return uint32(len(modifier.Name()))
			},
			rwByte: func(value uint8) uint8 {
				return transferMapByte_426AC0(cf, value)
			},
			rwModifierName: func(modifier *server.ModifierEff, size uint8) {
				writeMapModifierName_426AC0(cf, modifier, size)
			},
			readModifierName: func(size uint8) string {
				return readMapModifierName_426AC0(cf, size)
			},
			modifierIDByName: deps.modifierIDByName,
			modifierByID:     deps.modifierByID,
			applyModifiers: func(object *server.Object, modifiers [4]*server.ModifierEff, tail uint32) {
				deps.applyModifiers(object, &server.ModifierInitData{
					Modifiers:    modifiers,
					TrailingWord: tail,
				})
			},
			loadClass: func(object *server.Object) uint32 {
				return uint32(object.ObjClass)
			},
			loadSubclass: func(object *server.Object) uint32 {
				return uint32(object.ObjSubClass)
			},
			loadUseData: func(object *server.Object) *server.WandUseData {
				return object.UseData.AsWand()
			},
			loadChargeCurrent: func(data *server.WandUseData) uint8 {
				return data.Charge
			},
			loadChargeMaximum: func(data *server.WandUseData) uint8 {
				return data.MaxCharge
			},
			loadChargeValue: func(data *server.WandUseData) int32 {
				return int32(data.Progress)
			},
			rwDword: func(value int32) int32 {
				return transferMapInt32_426AC0(cf, value)
			},
			storeChargeCurrent: func(data *server.WandUseData, value uint8) {
				data.Charge = value
			},
			storeChargeMaximum: func(data *server.WandUseData, value uint8) {
				data.MaxCharge = value
			},
			storeChargeValue: func(data *server.WandUseData, value int32) {
				data.Progress = uint32(value)
			},
			loadUpdateData: func(object *server.Object) *server.WeaponArmorUpdateData {
				return object.UpdateDataWeaponArmor()
			},
			rwResaleFlags: func(data *server.WeaponArmorUpdateData) {
				data.ResaleFlags = transferMapUint32_426AC0(cf, data.ResaleFlags)
			},
		},
	)
}

func Nox_xxx_XFerWeaponNative4F64A0(
	cf *cryptfile.CryptFile,
	object *server.Object,
) int32 {
	return weaponXferNative4F64A0(cf, object, weaponXferRuntimeDeps4F64A0(object))
}
