package legacy

/*
#include "GAME3_3.h"
#include "GAME4_3.h"
#include "GAME5.h"
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/libs/spell"
)

var objectCollideIDs = objectCollideIdentities{
	Default:           C.nox_xxx_collideDefault_4E87A0,
	Monster:           C.nox_xxx_collideMonsterEventProc_4E83B0,
	Player:            C.nox_xxx_collidePlayer_4E8460,
	Projectile:        C.nox_xxx_collideProjectileGeneric_4E87B0,
	ProjectileSpark:   C.nox_xxx_collideProjectileSpark_4E8880,
	Door:              C.nox_xxx_collideDoor_4E8AC0,
	Pickup:            C.nox_xxx_collidePickup_4E8DF0,
	Exit:              C.nox_xxx_collideExit_4E9090,
	Damage:            C.nox_xxx_collideDamage_4E9430,
	ManaDrain:         C.nox_xxx_collideManadrain_4E9490,
	Bomb:              C.nox_xxx_collideBomb_4E96F0,
	SparkExplosion:    C.nox_xxx_fireballCollide_4E9AC0,
	Chest:             C.nox_xxx_collideChest_4E9C40,
	WallReflect:       C.nox_xxx_collideSulphurShot2_4E9D80,
	WallReflectSpark:  C.nox_xxx_collideWallReflectSpark_4EA200,
	Pixie:             C.nox_xxx_collidePixie_4EA080,
	Own:               C.sub_4EA2C0,
	Spark:             C.nox_xxx_collideSpark_4EA300,
	Barrel:            C.sub_4EAAA0,
	AudioEvent:        C.sub_4EAAD0,
	Trigger:           C.nox_xxx_collideTrigger_54FCD0,
	Teleport:          C.sub_4EACA0,
	AwardSpell:        C.nox_xxx_collideSpellPedestal_4EAD20,
	Die:               C.nox_xxx_collideDie_4E99B0,
	Glyph:             C.nox_xxx_collideGlyph_4E9A00,
	SpellProjectile:   C.nox_xxx_spellFlyCollide_4E9500,
	Boom:              C.nox_xxx_collideBoom_4E9770,
	Sign:              C.nox_xxx_collideSign_4EAB40,
	Pentagram:         C.nox_xxx_collidePentagram_4EAB20,
	SpiderSpit:        C.nox_xxx_collideWebbing_4EA380,
	DeathBall:         C.nox_xxx_collideDeathBall_4E9E90,
	DeathBallFragment: C.nox_xxx_collideDeathBallFragment_4E9FE0,
	Telekinesis:       C.nox_xxx_collideTelekinesis_4EADE0,
	Fist:              C.nox_xxx_collideFist_4EADF0,
	TeleportWake:      C.nox_xxx_collideTeleportWake_4EAE30,
	Flag:              C.sub_4EA400,
	ChakramInMotion:   C.nox_xxx_collideChakram_4EAF00,
	Arrow:             C.nox_xxx_collideArrow_4EB490,
	MonsterArrow:      C.nox_xxx_collideMonsterArrow_4EB800,
	BearTrap:          C.nox_xxx_collideBearTrap_4EB890,
	PoisonGasTrap:     C.nox_xxx_collidePoisonGasTrap_4EB910,
	TrapDoor:          C.nox_xxx_collideTrapDoor_4EAB60,
	Ball:              C.nox_xxx_collideBall_4EBA00,
	HomeBase:          C.nox_xxx_collideHomeBase_4EBB80,
	Crown:             C.sub_4EBB50,
	UndeadKiller:      C.nox_xxx_collideUndeadKiller_4EBD40,
	YellowStarShot:    C.nox_xxx_collideSulphurShot_4E9E50,
	Mimic:             C.nox_xxx_collideMimic_4E83D0,
	Harpoon:           C.nox_xxx_collideHarpoon_4EB6A0,
	MonsterGenerator:  C.nox_xxx_collideMonsterGen_4EBE10,
	SoulGate:          C.sub_4EBE40,
	Ankh:              C.nox_xxx_collideAnkhQuest_4EBF40,
}

//export nox_xxx_collideDefault_4E87A0
func nox_xxx_collideDefault_4E87A0(object, other *nox_object_t, collision *C.float) {}

//export nox_xxx_collideTelekinesis_4EADE0
func nox_xxx_collideTelekinesis_4EADE0(object, other *nox_object_t, collision *C.float) {}

func Nox_call_objectType_parseCollide_go(parse unsafe.Pointer, arguments string, collideData unsafe.Pointer) int {
	text := CString(arguments)
	defer StrFree(text)
	return callObjectTypeParser(parse, text, collideData)
}

//export nox_xxx_castCounterSpell_52BBB0
func nox_xxx_castCounterSpell_52BBB0(spellID int32, source, owner, castingObject *nox_object_t) {
	CastCounterspell_52BBB0(spell.ID(spellID), asObjectS(source), asObjectS(owner), asObjectS(castingObject), nil, 0)
}

//export nox_xxx_changeOwner_52BE40
func nox_xxx_changeOwner_52BE40(missile, reflector *nox_object_t) {
	ReflectSpellMissile_52BE40(asObjectS(missile), asObjectS(reflector))
}
