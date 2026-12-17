package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
)

type clientDrawHookIdentities struct {
	pressurePlate       unsafe.Pointer
	blueRainSpark       unsafe.Pointer
	pixie               unsafe.Pointer
	pixieDust           unsafe.Pointer
	particleDrawNative  unsafe.Pointer
	bubble              unsafe.Pointer
	vortex              unsafe.Pointer
	blackPowder         unsafe.Pointer
	spiderSpit          unsafe.Pointer
	boulder             unsafe.Pointer
	glowOrb             unsafe.Pointer
	glowOrbMove         unsafe.Pointer
	magic               unsafe.Pointer
	magicMissle         unsafe.Pointer
	magicTailLink       unsafe.Pointer
	magicMissleTailLink unsafe.Pointer
	magicSparkle        unsafe.Pointer
	playerWaypoint      unsafe.Pointer
	sphericalShield     unsafe.Pointer
	summonEffect        unsafe.Pointer
	undeadKiller        unsafe.Pointer
	arrow               unsafe.Pointer
	weakArrow           unsafe.Pointer
	arrowTailLink       unsafe.Pointer
	weakArrowTailLink   unsafe.Pointer
	blueRain            unsafe.Pointer
	levelup             unsafe.Pointer
	oblivionUp          unsafe.Pointer
	rainOrb             unsafe.Pointer
	animateState        unsafe.Pointer
	monster             unsafe.Pointer
	npc                 unsafe.Pointer
	player              unsafe.Pointer
	releasedSoul        unsafe.Pointer
	vectorAnimate       unsafe.Pointer
}

var (
	Nox_thing_pixie_draw                  func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_blue_rain_spark_draw        func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_spherical_shield_draw       func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_summon_effect_draw          func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_player_waypoint_draw        func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_pressure_plate_draw         func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_pixie_dust_draw             func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_bubble_draw                 func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_vortex_draw                 func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_black_powder_draw           func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_spider_spit_draw            func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_boulder_draw                func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_glow_orb_draw               func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_glow_orb_move_draw          func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_magic_draw                  func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_magic_missle_draw           func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_magic_tail_link_draw        func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_magic_missle_tail_link_draw func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_magic_sparkle_draw          func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_undead_killer_draw          func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_arrow_draw                  func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_weak_arrow_draw             func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_arrow_tail_link_draw        func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_weak_arrow_tail_link_draw   func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_blue_rain_draw              func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_levelup_draw                func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_oblivion_up_draw            func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_rain_orb_draw               func(vp *noxrender.Viewport, dr *client.Drawable) int
)

func init() {
	client.RegisterDraw("PressurePlateDraw", clientDrawHookIDs.pressurePlate, client.DrawDataNone, nil)
	bindClientDrawHook(clientDrawHookIDs.pressurePlate, &Nox_thing_pressure_plate_draw, false)
	client.RegisterDraw("BlueRainSparkDraw", clientDrawHookIDs.blueRainSpark, client.DrawDataNone, nil)
	bindClientDrawHook(clientDrawHookIDs.blueRainSpark, &Nox_thing_blue_rain_spark_draw, false)
	client.RegisterDraw("PixieDraw", clientDrawHookIDs.pixie, client.DrawDataNone, nil)
	bindClientDrawHook(clientDrawHookIDs.pixie, &Nox_thing_pixie_draw, false)
	client.RegisterDraw("PixieDustDraw", clientDrawHookIDs.pixieDust, client.DrawDataNone, nil)
	bindClientDrawHook(clientDrawHookIDs.pixieDust, &Nox_thing_pixie_dust_draw, false)
	client.RegisterDraw("ParticleDraw", clientDrawHookIDs.particleDrawNative, client.DrawDataNone, nil)
	bindClientDrawHook(clientDrawHookIDs.particleDrawNative, &Nox_thing_particle_draw, true)
	client.RegisterDraw("BubbleDraw", clientDrawHookIDs.bubble, client.DrawDataNone, nil)
	bindClientDrawHook(clientDrawHookIDs.bubble, &Nox_thing_bubble_draw, false)
	client.RegisterDraw("VortexDraw", clientDrawHookIDs.vortex, client.DrawDataNone, nil)
	bindClientDrawHook(clientDrawHookIDs.vortex, &Nox_thing_vortex_draw, false)
	client.RegisterDraw("BlackPowderDraw", clientDrawHookIDs.blackPowder, client.DrawDataNone, nil)
	bindClientDrawHook(clientDrawHookIDs.blackPowder, &Nox_thing_black_powder_draw, false)
	client.RegisterDraw("SpiderSpitDraw", clientDrawHookIDs.spiderSpit, client.DrawDataNone, nil)
	bindClientDrawHook(clientDrawHookIDs.spiderSpit, &Nox_thing_spider_spit_draw, false)
	client.RegisterDraw("BoulderDraw", clientDrawHookIDs.boulder, client.DrawDataImageList, wrapDrawParse(parseSlaveDraw_44C120))
	bindClientDrawHook(clientDrawHookIDs.boulder, &Nox_thing_boulder_draw, true)
	client.RegisterDraw("GlowOrbDraw", clientDrawHookIDs.glowOrb, client.DrawDataNone, nil)
	bindClientDrawHook(clientDrawHookIDs.glowOrb, &Nox_thing_glow_orb_draw, false)
	client.RegisterDraw("GlowOrbMoveDraw", clientDrawHookIDs.glowOrbMove, client.DrawDataNone, nil)
	bindClientDrawHook(clientDrawHookIDs.glowOrbMove, &Nox_thing_glow_orb_move_draw, false)
	client.RegisterDraw("MagicDraw", clientDrawHookIDs.magic, client.DrawDataNone, nil)
	bindClientDrawHook(clientDrawHookIDs.magic, &Nox_thing_magic_draw, false)
	client.RegisterDraw("MagicMissileDraw", clientDrawHookIDs.magicMissle, client.DrawDataNone, nil)
	bindClientDrawHook(clientDrawHookIDs.magicMissle, &Nox_thing_magic_missle_draw, false)
	client.RegisterDraw("MagicTailLinkDraw", clientDrawHookIDs.magicTailLink, client.DrawDataNone, nil)
	bindClientDrawHook(clientDrawHookIDs.magicTailLink, &Nox_thing_magic_tail_link_draw, false)
	client.RegisterDraw("MagicMissileTailLinkDraw", clientDrawHookIDs.magicMissleTailLink, client.DrawDataNone, nil)
	bindClientDrawHook(clientDrawHookIDs.magicMissleTailLink, &Nox_thing_magic_missle_tail_link_draw, false)
	client.RegisterDraw("MagicSparkleDraw", clientDrawHookIDs.magicSparkle, client.DrawDataNone, nil)
	bindClientDrawHook(clientDrawHookIDs.magicSparkle, &Nox_thing_magic_sparkle_draw, false)
	client.RegisterDraw("PlayerWaypointDraw", clientDrawHookIDs.playerWaypoint, client.DrawDataNone, nil)
	bindClientDrawHook(clientDrawHookIDs.playerWaypoint, &Nox_thing_player_waypoint_draw, false)
	client.RegisterDraw("SphericalShieldDraw", clientDrawHookIDs.sphericalShield, client.DrawDataAnimated, wrapDrawParse(parseAnimatedDraw_44B390))
	bindClientDrawHook(clientDrawHookIDs.sphericalShield, &Nox_thing_spherical_shield_draw, false)
	client.RegisterDraw("SummonEffectDraw", clientDrawHookIDs.summonEffect, client.DrawDataAnimated, wrapDrawParse(parseAnimatedDraw_44B390))
	bindClientDrawHook(clientDrawHookIDs.summonEffect, &Nox_thing_summon_effect_draw, false)
	client.RegisterDraw("UndeadKillerDraw", clientDrawHookIDs.undeadKiller, client.DrawDataNone, nil)
	bindClientDrawHook(clientDrawHookIDs.undeadKiller, &Nox_thing_undead_killer_draw, true)
	client.RegisterDraw("ArrowDraw", clientDrawHookIDs.arrow, client.DrawDataImageList, wrapDrawParse(parseSlaveDraw_44C120))
	bindClientDrawHook(clientDrawHookIDs.arrow, &Nox_thing_arrow_draw, false)
	client.RegisterDraw("WeakArrowDraw", clientDrawHookIDs.weakArrow, client.DrawDataImageList, wrapDrawParse(parseSlaveDraw_44C120))
	bindClientDrawHook(clientDrawHookIDs.weakArrow, &Nox_thing_weak_arrow_draw, false)
	client.RegisterDraw("ArrowTailLinkDraw", clientDrawHookIDs.arrowTailLink, client.DrawDataNone, nil)
	bindClientDrawHook(clientDrawHookIDs.arrowTailLink, &Nox_thing_arrow_tail_link_draw, false)
	client.RegisterDraw("WeakArrowTailLinkDraw", clientDrawHookIDs.weakArrowTailLink, client.DrawDataNone, nil)
	bindClientDrawHook(clientDrawHookIDs.weakArrowTailLink, &Nox_thing_weak_arrow_tail_link_draw, false)
	client.RegisterDraw("BlueRainDraw", clientDrawHookIDs.blueRain, client.DrawDataNone, nil)
	bindClientDrawHook(clientDrawHookIDs.blueRain, &Nox_thing_blue_rain_draw, false)
	client.RegisterDraw("LevelUpDraw", clientDrawHookIDs.levelup, client.DrawDataNone, nil)
	bindClientDrawHook(clientDrawHookIDs.levelup, &Nox_thing_levelup_draw, false)
	client.RegisterDraw("OblivionUpDraw", clientDrawHookIDs.oblivionUp, client.DrawDataNone, nil)
	bindClientDrawHook(clientDrawHookIDs.oblivionUp, &Nox_thing_oblivion_up_draw, false)
	client.RegisterDraw("RainOrbDraw", clientDrawHookIDs.rainOrb, client.DrawDataNone, nil)
	bindClientDrawHook(clientDrawHookIDs.rainOrb, &Nox_thing_rain_orb_draw, false)
	bindClientDrawHook(clientDrawHookIDs.animateState, &Nox_thing_animate_state_draw, false)
	bindClientDrawHook(clientDrawHookIDs.monster, &Nox_thing_monster_draw, false)
	bindClientDrawHook(clientDrawHookIDs.npc, &Nox_thing_npc_draw, false)
	bindClientDrawHook(clientDrawHookIDs.player, &Nox_thing_player_draw, false)
	bindClientDrawHook(clientDrawHookIDs.releasedSoul, &Nox_thing_vector_animate_draw, false)
	bindClientDrawHook(clientDrawHookIDs.vectorAnimate, &Nox_thing_vector_animate_draw, false)
}

func bindClientDrawHook(addr unsafe.Pointer, hook *func(*noxrender.Viewport, *client.Drawable) int, optional bool) {
	client.BindDrawGo(addr, func(viewport *noxrender.Viewport, drawable *client.Drawable) int32 {
		draw := *hook
		if optional && draw == nil {
			return 1
		}
		return int32(draw(viewport, drawable))
	})
}

func Get_nox_thing_pressure_plate_draw() unsafe.Pointer {
	return clientDrawHookIDs.pressurePlate
}

func Get_nox_thing_blue_rain_spark_draw() unsafe.Pointer {
	return clientDrawHookIDs.blueRainSpark
}

func Get_nox_thing_pixie_draw() unsafe.Pointer {
	return clientDrawHookIDs.pixie
}

func Get_nox_thing_pixie_dust_draw() unsafe.Pointer {
	return clientDrawHookIDs.pixieDust
}

func Get_nox_thing_bubble_draw() unsafe.Pointer {
	return clientDrawHookIDs.bubble
}

func Get_nox_thing_vortex_draw() unsafe.Pointer {
	return clientDrawHookIDs.vortex
}

func Get_nox_thing_black_powder_draw() unsafe.Pointer {
	return clientDrawHookIDs.blackPowder
}

func Get_nox_thing_spider_spit_draw() unsafe.Pointer {
	return clientDrawHookIDs.spiderSpit
}

func Get_nox_thing_boulder_draw() unsafe.Pointer {
	return clientDrawHookIDs.boulder
}

func Get_nox_thing_magic_draw() unsafe.Pointer {
	return clientDrawHookIDs.magic
}

func Get_nox_thing_magic_missle_draw() unsafe.Pointer {
	return clientDrawHookIDs.magicMissle
}

func Get_nox_thing_magic_tail_link_draw() unsafe.Pointer {
	return clientDrawHookIDs.magicTailLink
}

func Get_nox_thing_magic_missle_tail_link_draw() unsafe.Pointer {
	return clientDrawHookIDs.magicMissleTailLink
}

func Get_nox_thing_magic_sparkle_draw() unsafe.Pointer {
	return clientDrawHookIDs.magicSparkle
}

func Get_nox_thing_player_waypoint_draw() unsafe.Pointer {
	return clientDrawHookIDs.playerWaypoint
}

func Get_nox_thing_spherical_shield_draw() unsafe.Pointer {
	return clientDrawHookIDs.sphericalShield
}

func Get_nox_thing_summon_effect_draw() unsafe.Pointer {
	return clientDrawHookIDs.summonEffect
}

func Get_nox_thing_undead_killer_draw() unsafe.Pointer {
	return clientDrawHookIDs.undeadKiller
}

func Get_nox_thing_arrow_draw() unsafe.Pointer {
	return clientDrawHookIDs.arrow
}

func Get_nox_thing_weak_arrow_draw() unsafe.Pointer {
	return clientDrawHookIDs.weakArrow
}

func Get_nox_thing_arrow_tail_link_draw() unsafe.Pointer {
	return clientDrawHookIDs.arrowTailLink
}

func Get_nox_thing_weak_arrow_tail_link_draw() unsafe.Pointer {
	return clientDrawHookIDs.weakArrowTailLink
}

func Get_nox_thing_blue_rain_draw() unsafe.Pointer {
	return clientDrawHookIDs.blueRain
}

func Get_nox_thing_levelup_draw() unsafe.Pointer {
	return clientDrawHookIDs.levelup
}

func Get_nox_thing_oblivion_up_draw() unsafe.Pointer {
	return clientDrawHookIDs.oblivionUp
}

func Get_nox_thing_rain_orb_draw() unsafe.Pointer {
	return clientDrawHookIDs.rainOrb
}

func Get_nox_thing_animate_state_draw() unsafe.Pointer {
	return clientDrawHookIDs.animateState
}

func Get_nox_thing_monster_draw() unsafe.Pointer {
	return clientDrawHookIDs.monster
}

func Get_nox_thing_npc_draw() unsafe.Pointer {
	return clientDrawHookIDs.npc
}

func Get_nox_thing_player_draw() unsafe.Pointer {
	return clientDrawHookIDs.player
}

func Get_nox_thing_released_soul_draw() unsafe.Pointer {
	return clientDrawHookIDs.releasedSoul
}

func Get_nox_thing_vector_animate_draw() unsafe.Pointer {
	return clientDrawHookIDs.vectorAnimate
}
