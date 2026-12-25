package legacy

import (
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

func armorXferRuntimeDeps4F6860(object *server.Object) mapEquipmentNativeDeps {
	srv := mapObjectTransferServer(object)
	return mapEquipmentRuntimeDeps(srv, srv.Modif.ArmorDefinitionByType_413270)
}

func armorXferNative4F6860(
	cf *cryptfile.CryptFile,
	object *server.Object,
	deps mapEquipmentNativeDeps,
) int32 {
	return armorXfer4F6860(
		object,
		armorXferDeps4F6860[
			*server.Object,
			*server.ModifierInitData,
			*server.ModifierEff,
			*server.ModifierEff,
			*server.HealthData,
			*server.Modifier,
			*server.WeaponArmorUpdateData,
		]{
			mapObjectTransferDeps:      mapObjectTransferRuntimeDeps(cf, deps.transferInventory),
			mapEquipmentDurabilityDeps: deps.durabilityDeps(cf),
			applyLegacyEmptyModifiers: func(object *server.Object) {
				// Armor modifier application observes the four slots only. The PE32
				// routine left TrailingWord uninitialized in this legacy branch.
				deps.applyModifiers(object, &server.ModifierInitData{})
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
			rwDummyByte: func() {
				// GAME.EXE used an uninitialized stack byte here. Preserve the one-byte
				// stream event with a deterministic write value on native platforms.
				_ = transferMapByte_426AC0(cf, 0)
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

func Nox_xxx_XFerArmorNative4F6860(
	cf *cryptfile.CryptFile,
	object *server.Object,
) int32 {
	return armorXferNative4F6860(cf, object, armorXferRuntimeDeps4F6860(object))
}
