package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

type objectUpdateIdentities struct {
	Player              unsafe.Pointer
	Projectile          unsafe.Pointer
	SpellProjectile     unsafe.Pointer
	AntiSpellProjectile unsafe.Pointer
	Door                unsafe.Pointer
	Spark               unsafe.Pointer
	ProjectileTrail     unsafe.Pointer
	Push                unsafe.Pointer
	Trigger             unsafe.Pointer
	Toggle              unsafe.Pointer
	Monster             unsafe.Pointer
	LoopAndDamage       unsafe.Pointer
	Elevator            unsafe.Pointer
	ElevatorShaft       unsafe.Pointer
	PhantomPlayer       unsafe.Pointer
	Obelisk             unsafe.Pointer
	Lifetime            unsafe.Pointer
	MagicMissile        unsafe.Pointer
	Pixie               unsafe.Pointer
	Skull               unsafe.Pointer
	Pentagram           unsafe.Pointer
	InvisiblePentagram  unsafe.Pointer
	Switch              unsafe.Pointer
	Blow                unsafe.Pointer
	Mover               unsafe.Pointer
	BlackPowderBarrel   unsafe.Pointer
	OneSecondDie        unsafe.Pointer
	WaterBarrel         unsafe.Pointer
	SelfDestruct        unsafe.Pointer
	BlackPowderBurn     unsafe.Pointer
	DeathBall           unsafe.Pointer
	DeathBallFragment   unsafe.Pointer
	Moonglow            unsafe.Pointer
	SentryGlobe         unsafe.Pointer
	Telekinesis         unsafe.Pointer
	Fist                unsafe.Pointer
	MeteorShower        unsafe.Pointer
	Meteor              unsafe.Pointer
	ToxicCloud          unsafe.Pointer
	SmallToxicCloud     unsafe.Pointer
	Arachnaphobia       unsafe.Pointer
	Expire              unsafe.Pointer
	Break               unsafe.Pointer
	Open                unsafe.Pointer
	BreakAndRemove      unsafe.Pointer
	ChakramInMotion     unsafe.Pointer
	Flag                unsafe.Pointer
	TrapDoor            unsafe.Pointer
	Ball                unsafe.Pointer
	Crown               unsafe.Pointer
	UndeadKiller        unsafe.Pointer
	Harpoon             unsafe.Pointer
	MonsterGenerator    unsafe.Pointer
	GlyphDetonate       unsafe.Pointer
}

func Get_nox_xxx_updateTrigger_53B1B0() unsafe.Pointer {
	return objectUpdateIDs.Trigger
}

func Get_nox_xxx_updateElevator_53B5D0() unsafe.Pointer {
	return objectUpdateIDs.Elevator
}

func Get_nox_xxx_updateElevatorShaft_53B380() unsafe.Pointer {
	return objectUpdateIDs.ElevatorShaft
}

func Get_nox_xxx_updateTrapDoor_53DE80() unsafe.Pointer {
	return objectUpdateIDs.TrapDoor
}

func Get_nox_xxx_updateSwitch_53B320() unsafe.Pointer {
	return objectUpdateIDs.Switch
}

func Get_nox_xxx_updateToggle_53B060() unsafe.Pointer {
	return objectUpdateIDs.Toggle
}

func Get_nox_xxx_updateHarpoon_54F380() unsafe.Pointer { return objectUpdateIDs.Harpoon }

func Get_nox_xxx_updatePixie_53CD20() unsafe.Pointer { return objectUpdateIDs.Pixie }

func Get_nox_xxx_updateLifetime_53B8F0() unsafe.Pointer {
	return objectUpdateIDs.Lifetime
}

func GlyphDetonateUpdatePointer_538280() unsafe.Pointer {
	return objectUpdateIDs.GlyphDetonate
}

func init() {
	server.RegisterObjectUpdateGo("PlayerUpdate", objectUpdateIDs.Player, func(obj *server.Object) {
		UpdatePlayer_4F8100(obj)
	}, unsafe.Sizeof(server.PlayerUpdateData{}))
	server.RegisterObjectUpdateGo("ProjectileUpdate", objectUpdateIDs.Projectile, func(obj *server.Object) {
		UpdateProjectileLifetime_53AC10(obj)
	}, 0)
	server.RegisterObjectUpdateGo("SpellProjectileUpdate", objectUpdateIDs.SpellProjectile, spellProjectileUpdateCall53B940, unsafe.Sizeof(server.SpellProjectileUpdateData{}))
	server.RegisterObjectUpdateGo("AntiSpellProjectileUpdate", objectUpdateIDs.AntiSpellProjectile, antiSpellProjectileUpdateCall53BB00, unsafe.Sizeof(server.MissileUpdateData{}))
	server.RegisterObjectUpdateGo("DoorUpdate", objectUpdateIDs.Door, doorUpdateCall53AC50, unsafe.Sizeof(server.DoorUpdateData{}))
	server.RegisterObjectUpdateGo("SparkUpdate", objectUpdateIDs.Spark, sparkUpdateCall53ADC0, unsafe.Sizeof(server.SparkUpdateData{}))
	server.RegisterObjectUpdateGo("ProjectileTrailUpdate", objectUpdateIDs.ProjectileTrail, projectileTrailUpdateCall53AEC0, 0)
	server.RegisterObjectUpdateGo("PushUpdate", objectUpdateIDs.Push, func(obj *server.Object) {
		pushUpdateCall53B030(obj)
	}, unsafe.Sizeof(server.PushUpdateData53B030{}))
	server.RegisterObjectUpdateGo("TriggerUpdate", objectUpdateIDs.Trigger, func(obj *server.Object) { updateTrigger53B1B0(obj) }, unsafe.Sizeof(server.TriggerUpdateData{}))
	server.RegisterObjectUpdateGo("ToggleUpdate", objectUpdateIDs.Toggle, func(obj *server.Object) { updateToggle53B060(obj) }, 60)
	server.RegisterObjectUpdateGo("MonsterUpdate", objectUpdateIDs.Monster, func(obj *server.Object) {
		Nox_xxx_unitUpdateMonster_50A5C0(obj)
	}, unsafe.Sizeof(server.MonsterUpdateData{}))
	server.RegisterObjectUpdateGo("LoopAndDamageUpdate", objectUpdateIDs.LoopAndDamage, server.LoopAndDamageUpdate53B300, 16)
	server.RegisterObjectUpdateGo("ElevatorUpdate", objectUpdateIDs.Elevator, updateElevator53B5D0, unsafe.Sizeof(server.ElevatorUpdateData{}))
	server.RegisterObjectUpdateGo("ElevatorShaftUpdate", objectUpdateIDs.ElevatorShaft, func(obj *server.Object) { updateElevatorShaft53B380(obj) }, unsafe.Sizeof(server.ElevatorShaftUpdateData{}))
	server.RegisterObjectUpdateGo(
		"PhantomPlayerUpdate",
		objectUpdateIDs.PhantomPlayer,
		func(obj *server.Object) { phantomPlayerUpdateCall53B860(obj) },
		0, // GAME.EXE registration at 005C90F8 declares zero template bytes.
	)
	server.RegisterObjectUpdateGo("ObeliskUpdate", objectUpdateIDs.Obelisk, obeliskUpdateCall53C580, unsafe.Sizeof(server.ObeliskUpdateData{}))
	server.RegisterObjectUpdateGo(
		"LifetimeUpdate",
		objectUpdateIDs.Lifetime,
		func(obj *server.Object) { lifetimeUpdateCall53B8F0(obj) },
		unsafe.Sizeof(server.LifetimeUpdateData53B8F0{}),
	)
	server.RegisterObjectUpdateGo("MagicMissileUpdate", objectUpdateIDs.MagicMissile, magicMissileUpdateCall53BDA0, unsafe.Sizeof(server.MissileUpdateData{}))
	server.RegisterObjectUpdateGo("PixieUpdate", objectUpdateIDs.Pixie, func(obj *server.Object) {
		Nox_xxx_updatePixie_53CD20(obj)
	}, unsafe.Sizeof(server.PixieUpdateData{}))
	server.RegisterObjectUpdateGo(
		"SkullUpdate",
		objectUpdateIDs.Skull,
		func(obj *server.Object) { skullUpdateCall54F9A0(obj) },
		unsafe.Sizeof(server.SkullUpdateData{}),
	)
	server.RegisterObjectUpdateGo("PentagramUpdate", objectUpdateIDs.Pentagram, func(obj *server.Object) {
		teleportPentagramUpdateCall53BEF0(obj)
	}, unsafe.Sizeof(server.PentagramUpdateData{}))
	server.RegisterObjectUpdateGo("InvisiblePentagramUpdate", objectUpdateIDs.InvisiblePentagram, func(obj *server.Object) {
		invisiblePentagramUpdateCall53C0C0(obj)
	}, unsafe.Sizeof(server.PentagramUpdateData{}))
	server.RegisterObjectUpdateGo("SwitchUpdate", objectUpdateIDs.Switch, func(obj *server.Object) { updateSwitch53B320(obj) }, 0)
	server.RegisterObjectUpdateGo("BlowUpdate", objectUpdateIDs.Blow, func(obj *server.Object) {
		blowUpdateCall53C160(obj)
	}, 0)
	server.RegisterObjectUpdateGo(
		"MoverUpdate",
		objectUpdateIDs.Mover,
		func(obj *server.Object) { moverUpdateCall54F740(obj) },
		unsafe.Sizeof(server.MoverUpdateData{}),
	)
	server.RegisterObjectUpdateGo("BlackPowderBarrelUpdate", objectUpdateIDs.BlackPowderBarrel, func(obj *server.Object) {
		blackPowderBarrelUpdateCall53C9A0(obj)
	}, 0)
	server.RegisterObjectUpdateGo("OneSecondDieUpdate", objectUpdateIDs.OneSecondDie, func(obj *server.Object) {
		oneSecondDieUpdateCall53CB60(obj)
	}, 0)
	server.RegisterObjectUpdateGo("WaterBarrelUpdate", objectUpdateIDs.WaterBarrel, func(obj *server.Object) {
		waterBarrelUpdateCall53CB90(obj)
	}, 0)
	server.RegisterObjectUpdateGo("SelfDestructUpdate", objectUpdateIDs.SelfDestruct, func(obj *server.Object) {
		selfDestructUpdateCall53CC90(obj)
	}, 0)
	server.RegisterObjectUpdateGo("BlackPowderBurnUpdate", objectUpdateIDs.BlackPowderBurn, func(obj *server.Object) {
		blackPowderBurnUpdateCall53CCB0(obj)
	}, 0)
	server.RegisterObjectUpdateGo("DeathBallUpdate", objectUpdateIDs.DeathBall, func(obj *server.Object) {
		Nox_xxx_updateDeathBall_53D080(obj)
	}, 0)
	server.RegisterObjectUpdateGo("DeathBallFragmentUpdate", objectUpdateIDs.DeathBallFragment, func(obj *server.Object) {
		deathBallFragmentUpdateCall53D220(obj)
	}, 0)
	server.RegisterObjectUpdateGo("MoonglowUpdate", objectUpdateIDs.Moonglow, func(obj *server.Object) {
		moonglowUpdateCall53D270(obj)
	}, 0)
	server.RegisterObjectUpdateGo("SentryGlobeUpdate", objectUpdateIDs.SentryGlobe, func(obj *server.Object) {
		sentryGlobeUpdateCall510E60(obj)
	}, unsafe.Sizeof(server.SentryUpdateData{}))
	server.RegisterObjectUpdateGo("TelekinesisUpdate", objectUpdateIDs.Telekinesis, func(obj *server.Object) {
		telekinesisUpdateCall53D330(obj)
	}, 0)
	server.RegisterObjectUpdateGo("FistUpdate", objectUpdateIDs.Fist, func(obj *server.Object) {
		fistUpdateCall53D400(obj)
	}, unsafe.Sizeof(server.FistUpdateData{}))
	server.RegisterObjectUpdateGo("MeteorShowerUpdate", objectUpdateIDs.MeteorShower, func(obj *server.Object) {
		meteorShowerUpdateCall53D5A0(obj)
	}, unsafe.Sizeof(server.MeteorUpdateData{}))
	server.RegisterObjectUpdateGo("MeteorUpdate", objectUpdateIDs.Meteor, func(obj *server.Object) {
		meteorUpdateCall53D6E0(obj)
	}, unsafe.Sizeof(server.MeteorUpdateData{}))
	server.RegisterObjectUpdateGo(
		"ToxicCloudUpdate",
		objectUpdateIDs.ToxicCloud,
		func(obj *server.Object) { toxicCloudUpdateCall53D850(obj) },
		unsafe.Sizeof(server.ToxicCloudUpdateData{}),
	)
	server.RegisterObjectUpdateGo(
		"SmallToxicCloudUpdate",
		objectUpdateIDs.SmallToxicCloud,
		func(obj *server.Object) { smallToxicCloudUpdateCall53D960(obj) },
		unsafe.Sizeof(server.ToxicCloudUpdateData{}),
	)
	server.RegisterObjectUpdateGo("ArachnaphobiaUpdate", objectUpdateIDs.Arachnaphobia, func(obj *server.Object) {
		arachnaphobiaUpdateCall53DA60(obj)
	}, 0)
	server.RegisterObjectUpdateGo("ExpireUpdate", objectUpdateIDs.Expire, func(obj *server.Object) {
		expireUpdateCall53DB00(obj)
	}, 0)
	server.RegisterObjectUpdateGo("BreakUpdate", objectUpdateIDs.Break, func(obj *server.Object) {
		breakUpdateCall53DB30(obj)
	}, 0)
	server.RegisterObjectUpdateGo("OpenUpdate", objectUpdateIDs.Open, func(obj *server.Object) {
		GetServer().S().OpenUpdate53DBB0(obj)
	}, 0)
	server.RegisterObjectUpdateGo("BreakAndRemoveUpdate", objectUpdateIDs.BreakAndRemove, func(obj *server.Object) {
		breakAndRemoveUpdateCall53DC30(obj)
	}, 0)
	server.RegisterObjectUpdateGo(
		"ChakramInMotionUpdate",
		objectUpdateIDs.ChakramInMotion,
		func(obj *server.Object) { chakramInMotionUpdateCall53DCC0(obj) },
		unsafe.Sizeof(server.ChakramUpdateData{}),
	)
	server.RegisterObjectUpdateGo(
		"FlagUpdate",
		objectUpdateIDs.Flag,
		func(obj *server.Object) { _ = flagUpdateCall53DDF0(obj) },
		unsafe.Sizeof(server.FlagUpdateData4EA490{}),
	)
	server.RegisterObjectUpdateGo("TrapDoorUpdate", objectUpdateIDs.TrapDoor, updateTrapDoor53DE80, 0)
	server.RegisterObjectUpdateGo(
		"BallUpdate",
		objectUpdateIDs.Ball,
		func(obj *server.Object) { gameBallUpdateCall53DF40(obj) },
		unsafe.Sizeof(server.GameBallUpdateData4EA800{}),
	)
	server.RegisterObjectUpdateGo(
		"CrownUpdate",
		objectUpdateIDs.Crown,
		func(obj *server.Object) { crownUpdateCall53E1D0(obj) },
		unsafe.Sizeof(server.CrownUpdateData{}),
	)
	server.RegisterObjectUpdateGo("UndeadKillerUpdate", objectUpdateIDs.UndeadKiller, func(obj *server.Object) {
		undeadKillerUpdateCall53E190(obj)
	}, 0)
	server.RegisterObjectUpdateGo("HarpoonUpdate", objectUpdateIDs.Harpoon, func(obj *server.Object) {
		Nox_xxx_updateHarpoon_54F380(obj)
	}, unsafe.Sizeof(server.HarpoonBoltUpdateData{}))
	server.RegisterObjectUpdateGo(
		"MonsterGeneratorUpdate",
		objectUpdateIDs.MonsterGenerator,
		func(obj *server.Object) { monsterGeneratorUpdateCall54E930(obj) },
		unsafe.Sizeof(server.MonsterGenUpdateData{}),
	)

	// Chain reactions assign this callback directly to nearby glyphs.
	server.BindObjectUpdateAddressGo(objectUpdateIDs.GlyphDetonate, func(obj *server.Object) {
		DetonateGlyphOnUpdate_538280(obj)
	})

	server.RegisterObjectUpdateParse("PushUpdate", objectUpdateParser(parseUpdatePush))
	server.RegisterObjectUpdateParse("TriggerUpdate", objectUpdateParser(parseUpdateTrigger))
	server.RegisterObjectUpdateParse("ToggleUpdate", objectUpdateParser(parseUpdateTrigger))
	server.RegisterObjectUpdateParse("LoopAndDamageUpdate", objectUpdateParser(parseUpdateLoopDamage))
	server.RegisterObjectUpdateParse("LifetimeUpdate", objectUpdateParser(parseUpdateLifetime))
	server.RegisterObjectUpdateParse("SkullUpdate", objectUpdateParser(parseUpdateSkull))
}
