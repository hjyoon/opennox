package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

type objectCollideIdentities struct {
	Default           unsafe.Pointer
	Monster           unsafe.Pointer
	Player            unsafe.Pointer
	Projectile        unsafe.Pointer
	ProjectileSpark   unsafe.Pointer
	Door              unsafe.Pointer
	Pickup            unsafe.Pointer
	Exit              unsafe.Pointer
	Damage            unsafe.Pointer
	ManaDrain         unsafe.Pointer
	Bomb              unsafe.Pointer
	SparkExplosion    unsafe.Pointer
	Chest             unsafe.Pointer
	WallReflect       unsafe.Pointer
	WallReflectSpark  unsafe.Pointer
	Pixie             unsafe.Pointer
	Own               unsafe.Pointer
	Spark             unsafe.Pointer
	Barrel            unsafe.Pointer
	AudioEvent        unsafe.Pointer
	Trigger           unsafe.Pointer
	Teleport          unsafe.Pointer
	AwardSpell        unsafe.Pointer
	Die               unsafe.Pointer
	Glyph             unsafe.Pointer
	SpellProjectile   unsafe.Pointer
	Boom              unsafe.Pointer
	Sign              unsafe.Pointer
	Pentagram         unsafe.Pointer
	SpiderSpit        unsafe.Pointer
	DeathBall         unsafe.Pointer
	DeathBallFragment unsafe.Pointer
	Telekinesis       unsafe.Pointer
	Fist              unsafe.Pointer
	TeleportWake      unsafe.Pointer
	Flag              unsafe.Pointer
	ChakramInMotion   unsafe.Pointer
	Arrow             unsafe.Pointer
	MonsterArrow      unsafe.Pointer
	BearTrap          unsafe.Pointer
	PoisonGasTrap     unsafe.Pointer
	TrapDoor          unsafe.Pointer
	Ball              unsafe.Pointer
	HomeBase          unsafe.Pointer
	Crown             unsafe.Pointer
	UndeadKiller      unsafe.Pointer
	YellowStarShot    unsafe.Pointer
	Mimic             unsafe.Pointer
	Harpoon           unsafe.Pointer
	MonsterGenerator  unsafe.Pointer
	SoulGate          unsafe.Pointer
	Ankh              unsafe.Pointer
}

func init() {
	server.RegisterObjectCollideGo("DefaultCollide", objectCollideIDs.Default, collideNoop, 0)
	server.RegisterObjectCollideGo(
		"MonsterCollide",
		objectCollideIDs.Monster,
		func(monster, other *server.Object, collision unsafe.Pointer) {
			monsterCollideCall4E83B0(monster, other, collision)
		},
		0,
	)
	server.RegisterObjectCollideGo(
		"PlayerCollide",
		objectCollideIDs.Player,
		func(player, other *server.Object, collision unsafe.Pointer) {
			playerCollideCall4E8460(player, other, collision)
		},
		0,
	)
	registerParsedObjectCollide(
		"ProjectileCollide",
		objectCollideIDs.Projectile,
		func(projectile, other *server.Object, collision unsafe.Pointer) {
			projectileCollideCall4E87B0(projectile, other, collision)
		},
		parseProjectileCollideRecord,
	)
	registerParsedObjectCollide(
		"ProjectileSparkCollide",
		objectCollideIDs.ProjectileSpark,
		func(projectile, other *server.Object, collision unsafe.Pointer) {
			projectileSparkCollideCall4E8880(projectile, other, collision)
		},
		parseProjectileCollideRecord,
	)
	server.RegisterObjectCollideGo(
		"DoorCollide",
		objectCollideIDs.Door,
		func(door, unit *server.Object, collision unsafe.Pointer) {
			doorCollideCall4E8AC0(door, unit, collision)
		},
		0,
	)
	server.RegisterObjectCollideGo(
		"PickupCollide",
		objectCollideIDs.Pickup,
		func(item, unit *server.Object, collision unsafe.Pointer) {
			pickupCollideCall4E8DF0(item, unit, collision)
		},
		0,
	)
	server.RegisterObjectCollideGo(
		"ExitCollide",
		objectCollideIDs.Exit,
		func(source, target *server.Object, collision unsafe.Pointer) {
			exitCollideCall4E9090(source, target, collision)
		},
		unsafe.Sizeof(server.ExitCollideData{}),
	)
	registerParsedObjectCollide(
		"DamageCollide",
		objectCollideIDs.Damage,
		func(source, target *server.Object, collision unsafe.Pointer) {
			damageCollideCall4E9430(source, target, collision)
		},
		parseCollideDamage,
	)
	registerParsedObjectCollide(
		"ManaDrainCollide",
		objectCollideIDs.ManaDrain,
		func(source, target *server.Object, collision unsafe.Pointer) {
			manaDrainCollideCall4E9490(source, target, collision)
		},
		parseCollideManaDrain,
	)
	server.RegisterObjectCollideGo(
		"BombCollide",
		objectCollideIDs.Bomb,
		func(source, target *server.Object, collision unsafe.Pointer) {
			bombCollideCall4E96F0(source, target, collision)
		},
		unsafe.Sizeof(server.BombCollideData{}),
	)
	registerParsedObjectCollide(
		"SparkExplosionCollide",
		objectCollideIDs.SparkExplosion,
		func(source, target *server.Object, collision unsafe.Pointer) {
			sparkExplosionCollideCall4E9AC0(source, target, collision)
		},
		parseCollideSpark,
	)
	server.RegisterObjectCollideGo(
		"ChestCollide",
		objectCollideIDs.Chest,
		func(source, target *server.Object, collision unsafe.Pointer) {
			chestCollideCall4E9C40(source, target, collision)
		},
		0,
	)
	registerParsedObjectCollide(
		"WallReflectCollide",
		objectCollideIDs.WallReflect,
		func(source, target *server.Object, collision unsafe.Pointer) {
			wallReflectCollideCall4E9D80(source, target, collision)
		},
		parseProjectileCollideRecord,
	)
	registerParsedObjectCollide(
		"WallReflectSparkCollide",
		objectCollideIDs.WallReflectSpark,
		func(source, target *server.Object, collision unsafe.Pointer) {
			wallReflectSparkCollideCall4EA200(source, target, collision)
		},
		parseProjectileCollideRecord,
	)
	registerParsedObjectCollide(
		"PixieCollide",
		objectCollideIDs.Pixie,
		func(source, target *server.Object, collision unsafe.Pointer) {
			pixieCollideCall4EA080(source, target, collision)
		},
		parseProjectileCollideRecord,
	)
	server.RegisterObjectCollideGo(
		"OwnCollide",
		objectCollideIDs.Own,
		func(source, target *server.Object, collision unsafe.Pointer) {
			ownCollideCall4EA2C0(source, target, collision)
		},
		0,
	)
	server.RegisterObjectCollideGo(
		"SparkCollide",
		objectCollideIDs.Spark,
		func(source, target *server.Object, collision unsafe.Pointer) {
			sparkCollideCall4EA300(source, target, collision)
		},
		8,
	)
	server.RegisterObjectCollideGo(
		"BarrelCollide",
		objectCollideIDs.Barrel,
		func(source, target *server.Object, collision unsafe.Pointer) {
			barrelCollideCall4EAAA0(source, target, collision)
		},
		0,
	)
	registerParsedObjectCollide(
		"AudioEventCollide",
		objectCollideIDs.AudioEvent,
		func(source, target *server.Object, collision unsafe.Pointer) {
			audioEventCollideCall4EAAD0(source, target, collision)
		},
		readAudioCollisionSound_536DA0,
	)
	server.RegisterObjectCollideGo(
		"TriggerCollide",
		objectCollideIDs.Trigger,
		func(source, target *server.Object, collision unsafe.Pointer) {
			triggerCollideCall54FCD0(source, target, collision)
		},
		0,
	)
	server.RegisterObjectCollideGo(
		"TeleportCollide",
		objectCollideIDs.Teleport,
		func(source, target *server.Object, collision unsafe.Pointer) {
			teleportCollideCall4EACA0(source, target, collision)
		},
		unsafe.Sizeof(server.TeleportCollideData{}),
	)
	server.RegisterObjectCollideGo("ElevatorCollide", objectCollideIDs.Default, collideNoop, 8)
	server.RegisterObjectCollideGo(
		"AwardSpellCollide",
		objectCollideIDs.AwardSpell,
		func(source, target *server.Object, collision unsafe.Pointer) {
			awardSpellCollideCall4EAD20(source, target, collision)
		},
		unsafe.Sizeof(server.AwardSpellCollideData{}),
	)
	server.RegisterObjectCollideGo(
		"DieCollide",
		objectCollideIDs.Die,
		func(source, target *server.Object, collision unsafe.Pointer) {
			dieCollideCall4E99B0(source, target, collision)
		},
		0,
	)
	server.RegisterObjectCollideGo(
		"GlyphCollide",
		objectCollideIDs.Glyph,
		func(source, target *server.Object, collision unsafe.Pointer) {
			glyphCollideCall4E9A00(source, target, collision)
		},
		0,
	)
	server.RegisterObjectCollideGo(
		"SpellProjectileCollide",
		objectCollideIDs.SpellProjectile,
		func(source, target *server.Object, collision unsafe.Pointer) {
			spellProjectileCollideCall4E9500(source, target, collision)
		},
		0,
	)
	server.RegisterObjectCollideGo(
		"BoomCollide",
		objectCollideIDs.Boom,
		func(source, target *server.Object, collision unsafe.Pointer) {
			boomCollideCall4E9770(source, target, collision)
		},
		0,
	)
	server.RegisterObjectCollideGo(
		"SignCollide",
		objectCollideIDs.Sign,
		func(source, target *server.Object, collision unsafe.Pointer) {
			signCollideCall4EAB40(source, target, collision)
		},
		0,
	)
	server.RegisterObjectCollideGo(
		"PentagramCollide",
		objectCollideIDs.Pentagram,
		func(source, target *server.Object, collision unsafe.Pointer) {
			pentagramCollideCall4EAB20(source, target, collision)
		},
		0,
	)
	server.RegisterObjectCollideGo(
		"SpiderSpitCollide",
		objectCollideIDs.SpiderSpit,
		func(source, target *server.Object, collision unsafe.Pointer) {
			webbingCollideCall4EA380(source, target, collision)
		},
		0,
	)
	server.RegisterObjectCollideGo(
		"DeathBallCollide",
		objectCollideIDs.DeathBall,
		func(source, target *server.Object, collision unsafe.Pointer) {
			deathBallCollideCall4E9E90(source, target, collision)
		},
		0,
	)
	server.RegisterObjectCollideGo(
		"DeathBallFragmentCollide",
		objectCollideIDs.DeathBallFragment,
		func(source, target *server.Object, collision unsafe.Pointer) {
			deathBallFragmentCollideCall4E9FE0(source, target, collision)
		},
		0,
	)
	server.RegisterObjectCollideGo("TelekinesisCollide", objectCollideIDs.Telekinesis, collideNoop, 0)
	server.RegisterObjectCollideGo(
		"FistCollide",
		objectCollideIDs.Fist,
		func(source, target *server.Object, collision unsafe.Pointer) {
			fistCollideCall4EADF0(source, target, collision)
		},
		0,
	)
	server.RegisterObjectCollideGo(
		"TeleportWakeCollide",
		objectCollideIDs.TeleportWake,
		func(source, target *server.Object, collision unsafe.Pointer) {
			teleportWakeCollideCall4EAE30(source, target, collision)
		},
		unsafe.Sizeof(server.TeleportWakeCollideData{}),
	)
	server.RegisterObjectCollideGo(
		"FlagCollide",
		objectCollideIDs.Flag,
		func(source, target *server.Object, collision unsafe.Pointer) {
			flagCollideCall4EA400(source, target, collision)
		},
		0,
	)
	server.RegisterObjectCollideGo(
		"ChakramInMotionCollide",
		objectCollideIDs.ChakramInMotion,
		func(source, target *server.Object, collision unsafe.Pointer) {
			chakramCollideCall4EAF00(source, target, collision)
		},
		0,
	)
	server.RegisterObjectCollideGo(
		"ArrowCollide",
		objectCollideIDs.Arrow,
		func(source, target *server.Object, collision unsafe.Pointer) {
			arrowCollideCall4EB490(source, target, collision)
		},
		unsafe.Sizeof(server.ArrowCollideData{}),
	)
	registerParsedObjectCollide(
		"MonsterArrowCollide",
		objectCollideIDs.MonsterArrow,
		func(source, target *server.Object, collision unsafe.Pointer) {
			monsterArrowCollideCall4EB800(source, target, collision)
		},
		readMonsterArrowCollisionDamage_536E80,
	)
	server.RegisterObjectCollideGo(
		"BearTrapCollide",
		objectCollideIDs.BearTrap,
		func(source, target *server.Object, collision unsafe.Pointer) {
			bearTrapCollideCall4EB890(source, target, collision)
		},
		0,
	)
	server.RegisterObjectCollideGo(
		"PoisonGasTrapCollide",
		objectCollideIDs.PoisonGasTrap,
		func(source, target *server.Object, collision unsafe.Pointer) {
			poisonGasTrapCollideCall4EB910(source, target, collision)
		},
		0,
	)
	server.RegisterObjectCollideGo(
		"TrapDoorCollide",
		objectCollideIDs.TrapDoor,
		func(source, target *server.Object, collision unsafe.Pointer) {
			trapDoorCollideCall4EAB60(source, target, collision)
		},
		unsafe.Sizeof(server.TrapDoorCollideData{}),
	)
	server.RegisterObjectCollideGo(
		"BallCollide",
		objectCollideIDs.Ball,
		func(source, target *server.Object, collision unsafe.Pointer) {
			ballCollideCall4EBA00(source, target, collision)
		},
		0,
	)
	server.RegisterObjectCollideGo(
		"HomeBaseCollide",
		objectCollideIDs.HomeBase,
		func(source, target *server.Object, collision unsafe.Pointer) {
			homeBaseCollideCall4EBB80(source, target, collision)
		},
		0,
	)
	server.RegisterObjectCollideGo(
		"CrownCollide",
		objectCollideIDs.Crown,
		func(source, target *server.Object, collision unsafe.Pointer) {
			crownCollideCall4EBB50(source, target, collision)
		},
		0,
	)
	server.RegisterObjectCollideGo(
		"UndeadKillerCollide",
		objectCollideIDs.UndeadKiller,
		func(source, target *server.Object, collision unsafe.Pointer) {
			undeadKillerCollideCall4EBD40(source, target, collision)
		},
		unsafe.Sizeof(server.UndeadKillerCollideData{}),
	)
	registerParsedObjectCollide(
		"YellowStarShotCollide",
		objectCollideIDs.YellowStarShot,
		func(source, target *server.Object, collision unsafe.Pointer) {
			yellowStarShotCollideCall4E9E50(source, target, collision)
		},
		parseProjectileCollideRecord,
	)
	server.RegisterObjectCollideGo(
		"MimicCollide",
		objectCollideIDs.Mimic,
		func(mimic, other *server.Object, collision unsafe.Pointer) {
			mimicCollideCall4E83D0(mimic, other, collision)
		},
		0,
	)
	server.RegisterObjectCollideGo(
		"HarpoonCollide",
		objectCollideIDs.Harpoon,
		func(source, target *server.Object, collision unsafe.Pointer) {
			harpoonCollideCall4EB6A0(source, target, collision)
		},
		unsafe.Sizeof(server.HarpoonCollideData{}),
	)
	server.RegisterObjectCollideGo(
		"MonsterGeneratorCollide",
		objectCollideIDs.MonsterGenerator,
		func(source, target *server.Object, collision unsafe.Pointer) {
			monsterGeneratorCollideCall4EBE10(source, target, collision)
		},
		0,
	)
	server.RegisterObjectCollideGo(
		"SoulGateCollide",
		objectCollideIDs.SoulGate,
		func(source, target *server.Object, collision unsafe.Pointer) {
			soulGateCollideCall4EBE40(source, target, collision)
		},
		unsafe.Sizeof(server.SoulGateCollideData{}),
	)
	server.RegisterObjectCollideGo(
		"AnkhCollide",
		objectCollideIDs.Ankh,
		func(source, target *server.Object, collision unsafe.Pointer) {
			ankhCollideCall4EBF40(source, target, collision)
		},
		0,
	)
}

func collideNoop(*server.Object, *server.Object, unsafe.Pointer) {}
