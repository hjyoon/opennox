package legacy

/*
#include "GAME5.h"
*/
import "C"

var monsterCallbackIDs = monsterCallbackIdentities{
	strikeOgre:           C.nox_xxx_strikeOgre_549220,
	strikeScorpion:       C.nox_xxx_strikeScorpion_5495B0,
	strikeVileZombie:     C.nox_xxx_strikeVileZombie_549700,
	strikeStoneGolem:     C.nox_xxx_strikeStoneGolem_5497E0,
	strikeMechGolem:      C.nox_xxx_strikeMechGolem_549960,
	strikeWasp:           C.nox_xxx_strikeWasp_549980,
	strikeSpider:         C.nox_xxx_strikeSpider_549BC0,
	strikeSpittingSpider: C.nox_xxx_strikeSpittingSpider_549CA0,
	strikeGhost:          C.nox_xxx_strikeGhost_549A60,
	strikeBomber:         C.nox_xxx_strikeBomber_549BB0,
	strikeDefault:        C.nox_xxx_strikeMonsterDefault_549380,
	deadEmberDemon:       C.sub_549D80,
	deadDemon:            C.sub_549E00,
	deadImp:              C.sub_549E70,
	deadMechGolem:        C.sub_549E90,
	deadGolem:            C.sub_549FA0,
	deadBomber:           C.nox_bomberDead_54A150,
	deadSpider:           C.sub_54A250,
	deadSkeleton:         C.sub_54A310,
	deadSkeletonLord:     C.sub_54A750,
	deadTroll:            C.nox_xxx_monsterDeadTroll_54A270,
	dieArcher:            C.sub_54A890,
	dieOgre:              C.sub_54A900,
	dieSwordsman:         C.sub_54A7D0,
	dieUrchinShaman:      C.sub_54A850,
	dieOgreWarlord:       C.sub_54A950,
}
