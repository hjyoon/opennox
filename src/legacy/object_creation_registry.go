package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

type objectCreationIdentities struct {
	createMonster          unsafe.Pointer
	createArmor            unsafe.Pointer
	createWeapon           unsafe.Pointer
	createObelisk          unsafe.Pointer
	createAnim             unsafe.Pointer
	createTrigger          unsafe.Pointer
	createMonsterGenerator unsafe.Pointer
	createRewardMarker     unsafe.Pointer
	initMonster            unsafe.Pointer
	initPlayer             unsafe.Pointer
	initProjectile         unsafe.Pointer
	initGrunt              unsafe.Pointer
	initSkeleton           unsafe.Pointer
	initSpark              unsafe.Pointer
	initFrog               unsafe.Pointer
	initChest              unsafe.Pointer
	initBoulder            unsafe.Pointer
	initTower              unsafe.Pointer
	initBreak              unsafe.Pointer
	initMonsterGenerator   unsafe.Pointer
	initSkull              unsafe.Pointer
	initDirection          unsafe.Pointer
	initGold               unsafe.Pointer
}

var (
	objectHasSyncData = func(worldObject *server.Object, fieldMask uint32) bool {
		return worldObject.NeedsSyncField_4E4C90(fieldMask)
	}
)

func init() {
	server.RegisterObjectCreateGo("MonsterCreate", objectCreationIDs.createMonster, func(obj *server.Object) {
		Nox_xxx_monsterCreateFn_54C480(obj)
	})
	server.RegisterObjectCreateGo("ArmorCreate", objectCreationIDs.createArmor, func(obj *server.Object) {
		armorCreateCall54C950(obj)
	})
	server.RegisterObjectCreateGo("WeaponCreate", objectCreationIDs.createWeapon, func(obj *server.Object) {
		weaponCreateCall54C710(obj)
	})
	server.RegisterObjectCreateGo("ObeliskCreate", objectCreationIDs.createObelisk, server.ObeliskCreateNative54CA10)
	server.RegisterObjectCreateGo("AnimCreate", objectCreationIDs.createAnim, server.AnimCreateNative54CA50)
	server.RegisterObjectCreateGo("TriggerCreate", objectCreationIDs.createTrigger, server.TriggerCreateNative54CA60)
	server.RegisterObjectCreateGo("MonsterGeneratorCreate", objectCreationIDs.createMonsterGenerator, server.MonsterGeneratorCreateNative54CA90)
	server.RegisterObjectCreateGo("RewardMarkerCreate", objectCreationIDs.createRewardMarker, server.RewardMarkerCreateNative54CAC0)

	monsterInit := func(obj *server.Object) { monsterInitCall4F0040(obj) }
	server.RegisterObjectInitGo("MonsterInit", objectCreationIDs.initMonster, monsterInit, 0)
	server.RegisterObjectInitGo("PlayerInit", objectCreationIDs.initPlayer, func(obj *server.Object) {
		_ = playerUnitInitCall4EFE80(obj)
	}, 0)
	server.RegisterObjectInitGo("ProjectileInit", objectCreationIDs.initProjectile, projectileInitCall4F0380, 0)
	server.RegisterObjectInitGo("GruntInit", objectCreationIDs.initGrunt, gruntInitCall4F0360, 0)
	server.RegisterObjectInitGo("SkeletonInit", objectCreationIDs.initSkeleton, skeletonInitCall4F0370, 0)
	server.RegisterObjectInitGo("SparkInit", objectCreationIDs.initSpark, func(obj *server.Object) {
		_ = sparkInitCall4F0390(obj)
	}, 0)
	server.RegisterObjectInitGo("FrogInit", objectCreationIDs.initFrog, func(obj *server.Object) {
		_ = frogInitCall4F03B0(obj)
	}, 0)
	server.RegisterObjectInitGo("ChestInit", objectCreationIDs.initChest, chestInitCall4F0400, 0)
	server.RegisterObjectInitGo("BoulderInit", objectCreationIDs.initBoulder, func(obj *server.Object) {
		_ = boulderInitCall4F0420(obj)
	}, 0)
	server.RegisterObjectInitGo("TowerInit", objectCreationIDs.initTower, towerInitCall4F0440, 0)
	server.RegisterObjectInitGo("BreakInit", objectCreationIDs.initBreak, breakInitCall4F0570, 0)
	server.RegisterObjectInitGo("MonsterGeneratorInit", objectCreationIDs.initMonsterGenerator, func(obj *server.Object) {
		_ = monsterGeneratorInitCall4F0590(obj, questGeneratorGroupWord_51A930)
	}, 0)
	server.RegisterObjectInitGo("ShopkeeperInit", objectCreationIDs.initMonster, monsterInit, unsafe.Sizeof(server.ShopkeeperInitData{}))
	server.RegisterObjectInitGo("SkullInit", objectCreationIDs.initSkull, func(obj *server.Object) {
		_ = skullInitCall4F0450(obj)
	}, unsafe.Sizeof(server.DirectionInitData{}))
	server.RegisterObjectInitGo("DirectionInit", objectCreationIDs.initDirection, func(obj *server.Object) {
		_ = directionInitCall4F0490(obj)
	}, unsafe.Sizeof(server.DirectionInitData{}))
	server.RegisterObjectInitGo("GoldInit", objectCreationIDs.initGold, func(obj *server.Object) {
		_ = goldInitCall4F04B0(obj)
	}, unsafe.Sizeof(server.GoldInitData{}))
}

func Get_nox_xxx_unitInitGold_4F04B0() unsafe.Pointer {
	return objectCreationIDs.initGold
}

func questGeneratorGroupWord_51A930() uint32 {
	return memmap.Uint32(0x5D4594, questGeneratorGroupOffset_81B848)
}

func QuestGeneratorGroup_51A930() int { return int(int32(questGeneratorGroupWord_51A930())) }
