package legacy

import "unsafe"

type drawableUpdateIdentities struct {
	deathBall        unsafe.Pointer
	deathBallSmall   unsafe.Pointer
	deathBallCharge  unsafe.Pointer
	magic            unsafe.Pointer
	vortex           unsafe.Pointer
	meteor           unsafe.Pointer
	fist             unsafe.Pointer
	colorLight       unsafe.Pointer
	undeadKiller     unsafe.Pointer
	monsterGenerator unsafe.Pointer
	cloud            unsafe.Pointer
	cloudRise        unsafe.Pointer
	shortCloud       unsafe.Pointer
	linearSprite     unsafe.Pointer
	linearOrb        unsafe.Pointer
	heal             unsafe.Pointer
	charm            unsafe.Pointer
	fireball         unsafe.Pointer
	fireballStrong   unsafe.Pointer
	fireballMedium   unsafe.Pointer
	fireballWeak     unsafe.Pointer
	fireballSmall    unsafe.Pointer
	drainMana        unsafe.Pointer
	manaBombCharge   unsafe.Pointer
	teleportWake     unsafe.Pointer
	sparkleTrail     unsafe.Pointer
	magicMissile     unsafe.Pointer
	manaBombOrb      unsafe.Pointer
}

func Get_nox_xxx_updDrawDBall_4CDF80() unsafe.Pointer {
	return drawableUpdateIDs.deathBall
}

func DeathBallFragmentUpdateCallback_4CE0A0() unsafe.Pointer {
	return drawableUpdateIDs.deathBallSmall
}

func Get_nox_xxx_updDrawDBallCharge_4CE0C0() unsafe.Pointer {
	return drawableUpdateIDs.deathBallCharge
}

func Get_nox_xxx_updDrawMagic_4CDD80() unsafe.Pointer {
	return drawableUpdateIDs.magic
}

func Get_nox_xxx_updDrawVortexSource_4CC950() unsafe.Pointer {
	return drawableUpdateIDs.vortex
}

func MeteorUpdateCallback_4CCD00() unsafe.Pointer {
	return drawableUpdateIDs.meteor
}

func Get_nox_xxx_updDrawFist_4CCDB0() unsafe.Pointer {
	return drawableUpdateIDs.fist
}

func Get_nox_xxx_updDrawColorlight_4CE390() unsafe.Pointer {
	return drawableUpdateIDs.colorLight
}

func Get_nox_xxx_updDrawUndeadKiller_4CCCF0() unsafe.Pointer {
	return drawableUpdateIDs.undeadKiller
}

func Get_nox_xxx_updDrawMonsterGen_4BC920() unsafe.Pointer {
	return drawableUpdateIDs.monsterGenerator
}

func Get_nox_xxx_updDrawCloud_4CE1D0() unsafe.Pointer {
	return drawableUpdateIDs.cloud
}

func CloudParticleRiseCallback_4CE340() unsafe.Pointer {
	return drawableUpdateIDs.cloudRise
}

func ShortCloudUpdateCallback_4CE360() unsafe.Pointer {
	return drawableUpdateIDs.shortCloud
}

func Get_nox_xxx_sprite_4CA540() unsafe.Pointer {
	return drawableUpdateIDs.linearSprite
}

func LinearOrbUpdateCallback_4CA650() unsafe.Pointer {
	return drawableUpdateIDs.linearOrb
}

func HealRayUpdateCallback_4CD450() unsafe.Pointer {
	return drawableUpdateIDs.heal
}

func CharmRayUpdateCallback_4CD400() unsafe.Pointer {
	return drawableUpdateIDs.charm
}

func FireballUpdateCallback_4CCE70() unsafe.Pointer {
	return drawableUpdateIDs.fireball
}

func StrongFireballUpdateCallback_4CD090() unsafe.Pointer {
	return drawableUpdateIDs.fireballStrong
}

func MediumFireballUpdateCallback_4CD0C0() unsafe.Pointer {
	return drawableUpdateIDs.fireballMedium
}

func WeakFireballUpdateCallback_4CD0F0() unsafe.Pointer {
	return drawableUpdateIDs.fireballWeak
}

func SmallFireballUpdateCallback_4CD120() unsafe.Pointer {
	return drawableUpdateIDs.fireballSmall
}

func DrainManaRayUpdateCallback_4CD690() unsafe.Pointer {
	return drawableUpdateIDs.drainMana
}

func Get_nox_xxx_updDrawManabombCharge_4CCAC0() unsafe.Pointer {
	return drawableUpdateIDs.manaBombCharge
}

func Get_nox_xxx_updDrawTeleportWake_4CD8D0() unsafe.Pointer {
	return drawableUpdateIDs.teleportWake
}

func Get_nox_xxx_updDrawSparkleTrail_4CDBF0() unsafe.Pointer {
	return drawableUpdateIDs.sparkleTrail
}

func Get_nox_xxx_updDrawMagicMissile_4CD9E0() unsafe.Pointer {
	return drawableUpdateIDs.magicMissile
}

func ManaBombOrbUpdateCallback_4CA720() unsafe.Pointer {
	return drawableUpdateIDs.manaBombOrb
}

// Deprecated: Use DeathBallFragmentUpdateCallback_4CE0A0.
func Get_sub_4CE0A0() unsafe.Pointer {
	return DeathBallFragmentUpdateCallback_4CE0A0()
}

// Deprecated: Use MeteorUpdateCallback_4CCD00.
func Get_sub_4CCD00() unsafe.Pointer {
	return MeteorUpdateCallback_4CCD00()
}

// Deprecated: Use CloudParticleRiseCallback_4CE340.
func Get_sub_4CE340() unsafe.Pointer {
	return CloudParticleRiseCallback_4CE340()
}

// Deprecated: Use ShortCloudUpdateCallback_4CE360.
func Get_sub_4CE360() unsafe.Pointer {
	return ShortCloudUpdateCallback_4CE360()
}

// Deprecated: Use LinearOrbUpdateCallback_4CA650.
func Get_sub_4CA650() unsafe.Pointer {
	return LinearOrbUpdateCallback_4CA650()
}

// Deprecated: Use HealRayUpdateCallback_4CD450.
func Get_sub_4CD450() unsafe.Pointer {
	return HealRayUpdateCallback_4CD450()
}

// Deprecated: Use CharmRayUpdateCallback_4CD400.
func Get_sub_4CD400() unsafe.Pointer {
	return CharmRayUpdateCallback_4CD400()
}

// Deprecated: Use FireballUpdateCallback_4CCE70.
func Get_sub_4CCE70() unsafe.Pointer {
	return FireballUpdateCallback_4CCE70()
}

// Deprecated: Use StrongFireballUpdateCallback_4CD090.
func Get_sub_4CD090() unsafe.Pointer {
	return StrongFireballUpdateCallback_4CD090()
}

// Deprecated: Use MediumFireballUpdateCallback_4CD0C0.
func Get_sub_4CD0C0() unsafe.Pointer {
	return MediumFireballUpdateCallback_4CD0C0()
}

// Deprecated: Use WeakFireballUpdateCallback_4CD0F0.
func Get_sub_4CD0F0() unsafe.Pointer {
	return WeakFireballUpdateCallback_4CD0F0()
}

// Deprecated: Use SmallFireballUpdateCallback_4CD120.
func Get_sub_4CD120() unsafe.Pointer {
	return SmallFireballUpdateCallback_4CD120()
}

// Deprecated: Use DrainManaRayUpdateCallback_4CD690.
func Get_sub_4CD690() unsafe.Pointer {
	return DrainManaRayUpdateCallback_4CD690()
}

// Deprecated: Use ManaBombOrbUpdateCallback_4CA720.
func Get_sub_4CA720() unsafe.Pointer {
	return ManaBombOrbUpdateCallback_4CA720()
}
