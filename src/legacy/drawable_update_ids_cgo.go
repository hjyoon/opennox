package legacy

/*
#include "GAME3_1.h"
#include "GAME3_2.h"
#include "client__drawable__update__dball.h"
#include "client__drawable__update__drainup.h"
#include "client__drawable__update__healup.h"
#include "client__drawable__update__manabomb.h"
#include "client__drawable__update__mmislup.h"
#include "client__drawable__update__mtailup.h"
#include "client__drawable__update__sparklup.h"
#include "client__drawable__update__telwake.h"
#include "client__drawable__update__vortexup.h"
*/
import "C"

var drawableUpdateIDs = drawableUpdateIdentities{
	deathBall:        C.nox_xxx_updDrawDBall_4CDF80,
	deathBallSmall:   C.sub_4CE0A0,
	deathBallCharge:  C.nox_xxx_updDrawDBallCharge_4CE0C0,
	magic:            C.nox_xxx_updDrawMagic_4CDD80,
	vortex:           C.nox_xxx_updDrawVortexSource_4CC950,
	meteor:           C.sub_4CCD00,
	fist:             C.nox_xxx_updDrawFist_4CCDB0,
	colorLight:       C.nox_xxx_updDrawColorlight_4CE390,
	undeadKiller:     C.nox_xxx_updDrawUndeadKiller_4CCCF0,
	monsterGenerator: C.nox_xxx_updDrawMonsterGen_4BC920,
	cloud:            C.nox_xxx_updDrawCloud_4CE1D0,
	cloudRise:        C.sub_4CE340,
	shortCloud:       C.sub_4CE360,
	linearSprite:     C.nox_xxx_sprite_4CA540,
	linearOrb:        C.sub_4CA650,
	heal:             C.sub_4CD450,
	charm:            C.sub_4CD400,
	fireball:         C.sub_4CCE70,
	fireballStrong:   C.sub_4CD090,
	fireballMedium:   C.sub_4CD0C0,
	fireballWeak:     C.sub_4CD0F0,
	fireballSmall:    C.sub_4CD120,
	drainMana:        C.sub_4CD690,
	manaBombCharge:   C.nox_xxx_updDrawManabombCharge_4CCAC0,
	teleportWake:     C.nox_xxx_updDrawTeleportWake_4CD8D0,
	sparkleTrail:     C.nox_xxx_updDrawSparkleTrail_4CDBF0,
	magicMissile:     C.nox_xxx_updDrawMagicMissile_4CD9E0,
	manaBombOrb:      C.sub_4CA720,
}
