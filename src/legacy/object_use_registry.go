package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

type objectUseIdentities struct {
	Consume        unsafe.Pointer
	ConsumeConfuse unsafe.Pointer
	Cast           unsafe.Pointer
	Enchant        unsafe.Pointer
	Mushroom       unsafe.Pointer
	Potion         unsafe.Pointer
	FireWand       unsafe.Pointer
	Read           unsafe.Pointer
	WarpRead       unsafe.Pointer
	Wand           unsafe.Pointer
	WandCast       unsafe.Pointer
	SpellReward    unsafe.Pointer
	AbilityReward  unsafe.Pointer
	FieldGuide     unsafe.Pointer
}

var (
	Nox_xxx_useConsume_53EE10      server.UseFunc
	Nox_xxx_useMushroom_53ECE0     server.UseFunc
	Nox_xxx_useCiderConfuse_53EF00 server.UseFunc
	Nox_xxx_useEnchant_53ED60      server.UseFunc
	Nox_xxx_useCast_53ED90         server.UseFunc
	Nox_xxx_usePotion_53EF70       server.UseFunc
	Nox_xxx_useWand_53F290         server.UseFunc
	Nox_xxx_useWandCast_53F4F0     server.UseFunc
	Nox_xxx_useFireWand_53F670     server.UseFunc
)

func init() {
	server.RegisterObjectUse("ConsumeUse", objectUseIDs.Consume, func(obj, obj2 *server.Object) bool {
		return Nox_xxx_useConsume_53EE10(obj, obj2)
	}, unsafe.Sizeof(server.ConsumeUseData{}))
	server.RegisterObjectUse("ConsumeConfuseUse", objectUseIDs.ConsumeConfuse, func(obj, obj2 *server.Object) bool {
		return Nox_xxx_useCiderConfuse_53EF00(obj, obj2)
	}, unsafe.Sizeof(server.ConsumeUseData{}))
	server.RegisterObjectUse("CastUse", objectUseIDs.Cast, func(obj, obj2 *server.Object) bool {
		return Nox_xxx_useCast_53ED90(obj, obj2)
	}, unsafe.Sizeof(server.CastUseData{}))
	server.RegisterObjectUse("EnchantUse", objectUseIDs.Enchant, func(obj, obj2 *server.Object) bool {
		return Nox_xxx_useEnchant_53ED60(obj, obj2)
	}, unsafe.Sizeof(server.EnchantUseData{}))
	server.RegisterObjectUse("MushroomUse", objectUseIDs.Mushroom, func(obj, obj2 *server.Object) bool {
		return Nox_xxx_useMushroom_53ECE0(obj, obj2)
	}, 0)
	server.RegisterObjectUse("PotionUse", objectUseIDs.Potion, func(obj, obj2 *server.Object) bool {
		return Nox_xxx_usePotion_53EF70(obj, obj2)
	}, unsafe.Sizeof(server.PotionUseData{}))

	server.RegisterObjectUse("FireWandUse", objectUseIDs.FireWand, func(owner, wand *server.Object) bool {
		return Nox_xxx_useFireWand_53F670(owner, wand)
	}, 0)
	server.RegisterObjectUse("ReadUse", objectUseIDs.Read, func(owner, readable *server.Object) bool {
		return useReadLegacy53F7C0(owner, readable) != 0
	}, unsafe.Sizeof(server.ReadableUseData{}))
	server.RegisterObjectUse("WarpReadUse", objectUseIDs.WarpRead, func(owner, readable *server.Object) bool {
		return useWarpReadLegacy53F830(owner, readable) != 0
	}, unsafe.Sizeof(server.ReadableUseData{}))
	server.RegisterObjectUse("WandUse", objectUseIDs.Wand, func(owner, wand *server.Object) bool {
		return Nox_xxx_useWand_53F290(owner, wand)
	}, unsafe.Sizeof(server.WandUseData{}))
	server.RegisterObjectUse("WandCastUse", objectUseIDs.WandCast, func(owner, wand *server.Object) bool {
		return Nox_xxx_useWandCast_53F4F0(owner, wand)
	}, unsafe.Sizeof(server.WandUseData{}))
	server.RegisterObjectUse("SpellRewardUse", objectUseIDs.SpellReward, func(owner, item *server.Object) bool {
		return useSpellRewardLegacy53F9E0(owner, item) != 0
	}, unsafe.Sizeof(server.SpellRewardUseData{}))
	server.RegisterObjectUse("AbilityRewardUse", objectUseIDs.AbilityReward, func(owner, item *server.Object) bool {
		return useAbilityRewardLegacy53FAE0(owner, item) != 0
	}, unsafe.Sizeof(server.AbilityRewardUseData{}))
	server.RegisterObjectUse("FieldGuideUse", objectUseIDs.FieldGuide, func(owner, item *server.Object) bool {
		return useFieldGuideLegacy53F930(owner, item) != 0
	}, unsafe.Sizeof(server.FieldGuideUseData{}))

	server.RegisterObjectUseParse("WandUse", objectUseWandParser(parseWandUse536260))
	server.RegisterObjectUseParse("WandCastUse", objectUseWandParser(parseWandCast5361B0))
}

func Get_nox_xxx_useCast_53ED90() unsafe.Pointer {
	return objectUseIDs.Cast
}

func Get_nox_xxx_useEnchant_53ED60() unsafe.Pointer {
	return objectUseIDs.Enchant
}

func Get_nox_xxx_usePotion_53EF70() unsafe.Pointer {
	return objectUseIDs.Potion
}

func Get_nox_xxx_useFireWand_53F670() unsafe.Pointer {
	return objectUseIDs.FireWand
}

func Get_nox_xxx_useRead_53F7C0() unsafe.Pointer {
	return objectUseIDs.Read
}

func Get_sub_53F830() unsafe.Pointer {
	return objectUseIDs.WarpRead
}

func Get_nox_xxx_useLesserFireballStaff_53F290() unsafe.Pointer {
	return objectUseIDs.Wand
}

func Get_nox_xxx_useWandCastSpell_53F4F0() unsafe.Pointer {
	return objectUseIDs.WandCast
}

func Get_nox_xxx_useSpellReward_53F9E0() unsafe.Pointer {
	return objectUseIDs.SpellReward
}

func Get_nox_xxx_useAbilityReward_53FAE0() unsafe.Pointer {
	return objectUseIDs.AbilityReward
}

func Get_sub_53F930() unsafe.Pointer {
	return objectUseIDs.FieldGuide
}

func useReadLegacy53F7C0(owner, readable *server.Object) int32 {
	return GetServer().S().ReadUse53F7C0(owner, readable)
}

func warpReadUseRuntime53F830() server.WarpReadUseRuntime53F830 {
	return server.WarpReadUseRuntime53F830{
		WarpEnabled:       questWarpEnabled4D75E0,
		CurrentQuestStage: questStageNative4E3CC0,
		NextStageThreshold: func(stage int32) int32 {
			return Nox_server_questNextStageThreshold_4D74F0(stage)
		},
	}
}

func useWarpReadLegacy53F830(owner, readable *server.Object) int32 {
	return GetServer().S().WarpReadUse53F830(
		owner,
		readable,
		warpReadUseRuntime53F830(),
	)
}

func useSpellRewardLegacy53F9E0(owner, item *server.Object) int32 {
	return GetServer().UseSpellReward53F9E0(owner, item)
}

func useAbilityRewardLegacy53FAE0(owner, item *server.Object) int32 {
	return GetServer().UseAbilityReward53FAE0(owner, item)
}

func useFieldGuideLegacy53F930(owner, item *server.Object) int32 {
	return GetServer().UseFieldGuide53F930(owner, item)
}

const questStateBase4D71F0 = uintptr(0x5D4594)
const questWarpOnOffset4D7520 = uintptr(1556120)

func questWarpEnabled4D75E0() int32 {
	return memmap.Int32(questStateBase4D71F0, questWarpOnOffset4D7520)
}
