package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

type objectXferIdentities struct {
	Default           unsafe.Pointer
	SpellPagePedestal unsafe.Pointer
	SpellReward       unsafe.Pointer
	AbilityReward     unsafe.Pointer
	FieldGuide        unsafe.Pointer
	Readable          unsafe.Pointer
	Exit              unsafe.Pointer
	Door              unsafe.Pointer
	Trigger           unsafe.Pointer
	Monster           unsafe.Pointer
	Hole              unsafe.Pointer
	Transporter       unsafe.Pointer
	Elevator          unsafe.Pointer
	ElevatorShaft     unsafe.Pointer
	Mover             unsafe.Pointer
	Glyph             unsafe.Pointer
	InvisibleLight    unsafe.Pointer
	Sentry            unsafe.Pointer
	Weapon            unsafe.Pointer
	Armor             unsafe.Pointer
	Team              unsafe.Pointer
	Gold              unsafe.Pointer
	Ammo              unsafe.Pointer
	NPC               unsafe.Pointer
	Obelisk           unsafe.Pointer
	ToxicCloud        unsafe.Pointer
	MonsterGenerator  unsafe.Pointer
	RewardMarker      unsafe.Pointer
}

func Get_nox_xxx_XFerDefault_4F49A0() unsafe.Pointer { return objectXferIDs.Default }

func init() {
	server.DefaultXfer = objectXferIDs.Default

	registerObjectXfer("DefaultXfer", objectXferIDs.Default, Nox_xxx_XFerDefaultNative4F49A0)
	registerObjectXfer("SpellPagePedestalXfer", objectXferIDs.SpellPagePedestal, Nox_xxx_XFerSpellPagePedestalNative4F4A20)
	registerObjectXferHook("SpellRewardXfer", objectXferIDs.SpellReward, &spellRewardXferCall4F5F30)
	registerObjectXferHook("AbilityRewardXfer", objectXferIDs.AbilityReward, &abilityRewardXferCall4F6240)
	registerObjectXferHook("FieldGuideXfer", objectXferIDs.FieldGuide, &fieldGuideXferCall4F6390)
	registerObjectXfer("ReadableXfer", objectXferIDs.Readable, Nox_xxx_XFerReadableNative4F4AB0)
	registerObjectXfer("ExitXfer", objectXferIDs.Exit, Nox_xxx_XFerExitNative4F4B90)
	registerObjectXfer("DoorXfer", objectXferIDs.Door, Nox_xxx_XFerDoorNative4F4CB0)
	registerObjectXfer("TriggerXfer", objectXferIDs.Trigger, Nox_xxx_UnitTriggerXferNative4F4E50)
	registerObjectXfer("MonsterXfer", objectXferIDs.Monster, monsterXferCall528DB0)
	registerObjectXfer("HoleXfer", objectXferIDs.Hole, Nox_xxx_XFerHoleNative4F51D0)
	registerObjectXfer("TransporterXfer", objectXferIDs.Transporter, Nox_xxx_XFerTransporterNative4F5300)
	registerObjectXfer("ElevatorXfer", objectXferIDs.Elevator, Nox_xxx_XFerElevatorNative4F53D0)
	registerObjectXferWithContextHook("ElevatorShaftXfer", objectXferIDs.ElevatorShaft, &elevatorShaftXferCall4F54A0)
	registerObjectXferWithContextHook("MoverXfer", objectXferIDs.Mover, &moverXferCall4F5730)
	registerObjectXferWithContextHook("GlyphXfer", objectXferIDs.Glyph, &glyphXferCall4F5890)
	registerObjectXferHook("InvisibleLightXfer", objectXferIDs.InvisibleLight, &invLightXferCall4F5AA0)
	registerObjectXferHook("SentryXfer", objectXferIDs.Sentry, &sentryXferCall4F5E50)
	registerObjectXferHook("WeaponXfer", objectXferIDs.Weapon, &weaponXferCall4F64A0)
	registerObjectXferHook("ArmorXfer", objectXferIDs.Armor, &armorXferCall4F6860)
	registerObjectXferHook("TeamXfer", objectXferIDs.Team, &teamXferCall4F6D20)
	registerObjectXferHook("GoldXfer", objectXferIDs.Gold, &goldXferCall4F6EC0)
	registerObjectXferHook("AmmoXfer", objectXferIDs.Ammo, &ammoXferCall4F6B20)
	registerObjectXfer("NPCXfer", objectXferIDs.NPC, npcXferCall52ADE0)
	registerObjectXferHook("ObeliskXfer", objectXferIDs.Obelisk, &obeliskXferCall4F6F60)
	registerObjectXferHook("ToxicCloudXfer", objectXferIDs.ToxicCloud, &toxicCloudXferCall4F70A0)
	registerObjectXferHook("MonsterGeneratorXfer", objectXferIDs.MonsterGenerator, &monsterGeneratorXferCall4F7130)
	registerObjectXferHook("RewardMarkerXfer", objectXferIDs.RewardMarker, &rewardMarkerXferCall4F74D0)
}

func registerObjectXfer(name string, addr unsafe.Pointer, xfer func(*cryptfile.CryptFile, *server.Object) int32) {
	server.RegisterObjectXferGo(name, addr, func(obj *server.Object, _ unsafe.Pointer) int32 {
		return xfer(cryptfile.Global(), obj)
	})
}

func registerObjectXferWithContext(name string, addr unsafe.Pointer, xfer func(*cryptfile.CryptFile, *server.Object, unsafe.Pointer) int32) {
	server.RegisterObjectXferGo(name, addr, func(obj *server.Object, context unsafe.Pointer) int32 {
		return xfer(cryptfile.Global(), obj, context)
	})
}

func registerObjectXferHook(name string, addr unsafe.Pointer, xfer *func(*cryptfile.CryptFile, *server.Object) int32) {
	registerObjectXfer(name, addr, func(cf *cryptfile.CryptFile, obj *server.Object) int32 {
		return (*xfer)(cf, obj)
	})
}

func registerObjectXferWithContextHook(name string, addr unsafe.Pointer, xfer *func(*cryptfile.CryptFile, *server.Object, unsafe.Pointer) int32) {
	registerObjectXferWithContext(name, addr, func(cf *cryptfile.CryptFile, obj *server.Object, context unsafe.Pointer) int32 {
		return (*xfer)(cf, obj, context)
	})
}

func Get_nox_xxx_XFerFieldGuide_4F6390() unsafe.Pointer {
	return objectXferIDs.FieldGuide
}

func Get_nox_xxx_XFerSpellReward_4F5F30() unsafe.Pointer {
	return objectXferIDs.SpellReward
}

func Get_nox_xxx_XFerWeapon_4F64A0() unsafe.Pointer {
	return objectXferIDs.Weapon
}

func Get_nox_xxx_XFerArmor_4F6860() unsafe.Pointer {
	return objectXferIDs.Armor
}

func Get_nox_xxx_XFerAmmo_4F6B20() unsafe.Pointer {
	return objectXferIDs.Ammo
}

func Get_nox_xxx_XFerTeam_4F6D20() unsafe.Pointer {
	return objectXferIDs.Team
}

func Get_nox_xxx_XFerGold_4F6EC0() unsafe.Pointer {
	return objectXferIDs.Gold
}

func Get_nox_xxx_XFerObelisk_4F6F60() unsafe.Pointer {
	return objectXferIDs.Obelisk
}

func Get_nox_xxx_XFerToxicCloud_4F70A0() unsafe.Pointer {
	return objectXferIDs.ToxicCloud
}

func Get_nox_xxx_XFerMonsterGen_4F7130() unsafe.Pointer {
	return objectXferIDs.MonsterGenerator
}

func Get_nox_xxx_XFerRewardMarker_4F74D0() unsafe.Pointer {
	return objectXferIDs.RewardMarker
}

func Get_nox_xxx_XFerAbilityReward_4F6240() unsafe.Pointer {
	return objectXferIDs.AbilityReward
}

func Get_nox_xxx_XFerDoor_4F4CB0() unsafe.Pointer {
	return objectXferIDs.Door
}

func Get_nox_xxx_UnitTriggerXfer_4F4E50() unsafe.Pointer {
	return objectXferIDs.Trigger
}

func Get_nox_xxx_XFerExit_4F4B90() unsafe.Pointer {
	return objectXferIDs.Exit
}

func Get_nox_xxx_XFerHole_4F51D0() unsafe.Pointer {
	return objectXferIDs.Hole
}

func Get_nox_xxx_XFerTransporter_4F5300() unsafe.Pointer {
	return objectXferIDs.Transporter
}

func Get_nox_xxx_XFerElevator_4F53D0() unsafe.Pointer {
	return objectXferIDs.Elevator
}

func Get_nox_xxx_XFerElevatorShaft_4F54A0() unsafe.Pointer {
	return objectXferIDs.ElevatorShaft
}

func Get_nox_xxx_XFerMover_4F5730() unsafe.Pointer {
	return objectXferIDs.Mover
}

func Get_nox_xxx_XFerGlyph_4F5890() unsafe.Pointer {
	return objectXferIDs.Glyph
}

func Nox_xxx_mapReadWriteObjData_4F4530(obj *server.Object, mapVersion int) int {
	return int(transferMapObjectRecordRuntime_4F4530(cryptfile.Global(), obj, int32(mapVersion)))
}

func Get_nox_xxx_XFerInvLight_4F5AA0() unsafe.Pointer {
	return objectXferIDs.InvisibleLight
}
