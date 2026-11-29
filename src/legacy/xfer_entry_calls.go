package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

var spellRewardXferCall4F5F30 = func(
	cf *cryptfile.CryptFile,
	object *server.Object,
) int32 {
	return Nox_xxx_XFerSpellRewardNative4F5F30(cf, object)
}

var abilityRewardXferCall4F6240 = func(
	cf *cryptfile.CryptFile,
	object *server.Object,
) int32 {
	return Nox_xxx_XFerAbilityRewardNative4F6240(cf, object)
}

var fieldGuideXferCall4F6390 = func(
	cf *cryptfile.CryptFile,
	object *server.Object,
) int32 {
	return Nox_xxx_XFerFieldGuideNative4F6390(cf, object)
}

var elevatorShaftXferCall4F54A0 = func(
	cf *cryptfile.CryptFile,
	object *server.Object,
	_ unsafe.Pointer,
) int32 {
	return Nox_xxx_XFerElevatorShaftNative4F54A0(cf, object)
}

var moverXferCall4F5730 = func(
	cf *cryptfile.CryptFile,
	object *server.Object,
	_ unsafe.Pointer,
) int32 {
	return Nox_xxx_XFerMoverNative4F5730(cf, object)
}

var glyphXferCall4F5890 = func(
	cf *cryptfile.CryptFile,
	object *server.Object,
	_ unsafe.Pointer,
) int32 {
	return Nox_xxx_XFerGlyphNative4F5890(cf, object)
}

var invLightXferCall4F5AA0 = func(
	cf *cryptfile.CryptFile,
	object *server.Object,
) int32 {
	return Nox_xxx_XFerInvLightNative4F5AA0(cf, object)
}

var sentryXferCall4F5E50 = func(
	cf *cryptfile.CryptFile,
	object *server.Object,
) int32 {
	return Nox_xxx_XFerSentryNative4F5E50(cf, object)
}

var weaponXferCall4F64A0 = func(
	cf *cryptfile.CryptFile,
	object *server.Object,
) int32 {
	return Nox_xxx_XFerWeaponNative4F64A0(cf, object)
}

var armorXferCall4F6860 = func(
	cf *cryptfile.CryptFile,
	object *server.Object,
) int32 {
	return Nox_xxx_XFerArmorNative4F6860(cf, object)
}

var teamXferCall4F6D20 = func(
	cf *cryptfile.CryptFile,
	object *server.Object,
) int32 {
	return Nox_xxx_XFerTeamNative4F6D20(cf, object)
}

var goldXferCall4F6EC0 = func(
	cf *cryptfile.CryptFile,
	object *server.Object,
) int32 {
	return Nox_xxx_XFerGoldNative4F6EC0(cf, object)
}

var ammoXferCall4F6B20 = func(
	cf *cryptfile.CryptFile,
	object *server.Object,
) int32 {
	return Nox_xxx_XFerAmmoNative4F6B20(cf, object)
}

var obeliskXferCall4F6F60 = func(
	cf *cryptfile.CryptFile,
	object *server.Object,
) int32 {
	return Nox_xxx_XFerObeliskNative4F6F60(cf, object)
}

var toxicCloudXferCall4F70A0 = func(
	cf *cryptfile.CryptFile,
	object *server.Object,
) int32 {
	return Nox_xxx_XFerToxicCloudNative4F70A0(cf, object)
}

var monsterGeneratorXferCall4F7130 = func(
	cf *cryptfile.CryptFile,
	object *server.Object,
) int32 {
	return Nox_xxx_XFerMonsterGenNative4F7130(cf, object)
}

var rewardMarkerXferCall4F74D0 = func(
	cf *cryptfile.CryptFile,
	object *server.Object,
) int32 {
	return Nox_xxx_XFerRewardMarkerNative4F74D0(cf, object)
}
