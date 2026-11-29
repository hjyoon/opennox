package legacy

/*
#include "defs.h"
#include "client__draw__animdraw.h"
#include "client__draw__armordraw.h"
#include "client__draw__arrowdraw.h"
#include "client__draw__basedraw.h"
#include "client__draw__boulderdraw.h"
#include "client__draw__bubbledraw.h"
#include "client__draw__canidraw.h"
#include "client__draw__debugdraw.h"
#include "client__draw__doordraw.h"
#include "client__draw__drawrays.h"
#include "client__draw__flagdraw.h"
#include "client__draw__fx.h"
#include "client__draw__glowdraw.h"
#include "client__draw__glyphdraw.h"
#include "client__draw__harpoondraw.h"
#include "client__draw__lightning.h"
#include "client__draw__lvupdraw.h"
#include "client__draw__magicdrw.h"
#include "client__draw__maidendraw.h"
#include "client__draw__mgendraw.h"
#include "client__draw__partrain.h"
#include "client__draw__partscrn.h"
#include "client__draw__plasma.h"
#include "client__draw__playerdraw.h"
#include "client__draw__powderdraw.h"
#include "client__draw__pressureplatedraw.h"
#include "client__draw__slavedraw.h"
#include "client__draw__souldraw.h"
#include "client__draw__spiderspitdraw.h"
#include "client__draw__staticdraw.h"
#include "client__draw__summondraw.h"
#include "client__draw__triggerdraw.h"
#include "client__draw__udeddraw.h"
#include "client__draw__vortexdraw.h"
#include "client__draw__weapondraw.h"
int nox_thing_static_random_draw(uint32_t* a1, nox_drawable* dr);
int nox_thing_monster_draw(nox_draw_viewport_t* a1, nox_drawable* dr);
int nox_thing_player_draw(nox_draw_viewport_t* a1, nox_drawable* dr);
int nox_thing_vector_animate_draw(nox_draw_viewport_t* a1, nox_drawable* dr);
int nox_thing_npc_draw(nox_draw_viewport_t* a1, nox_drawable* dr);
int nox_thing_released_soul_draw(nox_draw_viewport_t* a1, nox_drawable* dr);
int nox_thing_particle_draw_native(nox_draw_viewport_t* a1, nox_drawable* dr);
void nox_xxx_drawObject_4C4770_draw(nox_draw_viewport_t* vp, nox_drawable* dr, void* img);
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/internal/binfile"
)

func init() {
	registerLegacyDraw("StaticDraw", C.nox_thing_static_draw, nox_thing_static_draw, 1, wrapDrawParse(parseStaticDraw))
	registerLegacyDraw("StaticRandomDraw", C.nox_thing_static_random_draw, nox_thing_static_random_draw, 2, wrapDrawParse(parseStaticRandomDraw))
	registerLegacyDraw("DoorDraw", C.nox_thing_door_draw, nox_thing_door_draw, 2, wrapDrawParse(parseDoorDraw))
	registerLegacyDraw("AnimateDraw", C.nox_thing_animate_draw, nox_thing_animate_draw, 3, wrapDrawParse(parseAnimateDraw))
	registerLegacyDraw("ConditionalAnimateDraw", C.nox_thing_cond_animate_draw, nox_thing_cond_animate_draw, 4, wrapDrawParse(parseConditionalAnimateDraw))
	registerLegacyDraw("MonsterGeneratorDraw", C.nox_thing_monster_gen_draw, nox_thing_monster_gen_draw, 4, wrapDrawParse(parseConditionalAnimateDraw))
	registerLegacyDraw("SlaveDraw", C.nox_thing_slave_draw, nox_thing_slave_draw, 2, wrapDrawParse(parseSlaveDraw))
	registerLegacyDraw("TriggerDraw", C.nox_thing_trigger_draw, nox_thing_trigger_draw, 0, nil)
	registerLegacyDraw("PressurePlateDraw", C.nox_thing_pressure_plate_draw, nox_thing_pressure_plate_draw, 0, nil)
	registerLegacyDraw("LightningDraw", C.nox_thing_lightning_draw, nox_thing_lightning_draw, 0, nil)
	registerLegacyDraw("ChainLightningBoltDraw", C.nox_thing_chain_lightning_bolt_draw, nox_thing_chain_lightning_bolt_draw, 0, nil)
	registerLegacyDraw("EnergyBoltDraw", C.nox_thing_energy_bolt_draw, nox_thing_energy_bolt_draw, 0, nil)
	registerLegacyDraw("GreenBoltDraw", C.nox_thing_green_bolt_draw, nox_thing_green_bolt_draw, 0, nil)
	registerLegacyDraw("PlasmaDraw", C.nox_thing_plasma_draw, nox_thing_plasma_draw, 0, nil)
	registerLegacyDraw("YellowSparkDraw", C.nox_thing_yellow_spark_draw, nox_thing_yellow_spark_draw, 0, nil)
	registerLegacyDraw("RedSparkDraw", C.nox_thing_red_spark_draw, nox_thing_red_spark_draw, 0, nil)
	registerLegacyDraw("BlueSparkDraw", C.nox_thing_blue_spark_draw, nox_thing_blue_spark_draw, 0, nil)
	registerLegacyDraw("CyanSparkDraw", C.nox_thing_cyan_spark_draw, nox_thing_cyan_spark_draw, 0, nil)
	registerLegacyDraw("GreenSparkDraw", C.nox_thing_green_spark_draw, nox_thing_green_spark_draw, 0, nil)
	registerLegacyDraw("VioletSparkDraw", C.nox_thing_violet_spark_draw, nox_thing_violet_spark_draw, 0, nil)
	registerLegacyDraw("WhiteSparkDraw", C.nox_thing_white_spark_draw, nox_thing_white_spark_draw, 0, nil)
	registerLegacyDraw("BlueRainSparkDraw", C.nox_thing_blue_rain_spark_draw, nox_thing_blue_rain_spark_draw, 0, nil)
	registerLegacyDraw("DeathBallSparkDraw", C.nox_thing_death_ball_spark_draw, nox_thing_death_ball_spark_draw, 0, nil)
	registerLegacyDraw("PixieDraw", C.nox_thing_pixie_draw, nox_thing_pixie_draw, 0, nil)
	registerLegacyDraw("PixieDustDraw", C.nox_thing_pixie_dust_draw, nox_thing_pixie_dust_draw, 0, nil)
	registerLegacyDraw("ParticleDraw", C.nox_thing_particle_draw_native, nox_thing_particle_draw_native, 0, nil)
	registerLegacyDraw("BubbleDraw", C.nox_thing_bubble_draw, nox_thing_bubble_draw, 0, nil)
	registerLegacyDraw("VortexDraw", C.nox_thing_vortex_draw, nox_thing_vortex_draw, 0, nil)
	registerLegacyDraw("BlackPowderDraw", C.nox_thing_black_powder_draw, nox_thing_black_powder_draw, 0, nil)
	registerLegacyDraw("SpiderSpitDraw", C.nox_thing_spider_spit_draw, nox_thing_spider_spit_draw, 0, nil)
	registerLegacyDraw("GlyphDraw", C.nox_thing_glyph_draw, nox_thing_glyph_draw, 3, wrapDrawParse(parseAnimateDraw))
	registerLegacyDraw("BoulderDraw", C.nox_thing_boulder_draw, nox_thing_boulder_draw, 2, wrapDrawParse(parseSlaveDraw))
	client.RegisterDraw("DrainManaDraw", C.nox_thing_drain_mana_draw, 0, nil)
	client.BindDrawGo(C.nox_thing_drain_mana_draw, func(*noxrender.Viewport, *client.Drawable) int32 {
		return int32(nox_thing_drain_mana_draw())
	})
	registerLegacyDraw("GlowOrbDraw", C.nox_thing_glow_orb_draw, nox_thing_glow_orb_draw, 0, nil)
	registerLegacyDraw("GlowOrbMoveDraw", C.nox_thing_glow_orb_move_draw, nox_thing_glow_orb_move_draw, 0, nil)
	registerLegacyDraw("MagicDraw", C.nox_thing_magic_draw, nox_thing_magic_draw, 0, nil)
	registerLegacyDraw("MagicMissileDraw", C.nox_thing_magic_missle_draw, nox_thing_magic_missle_draw, 0, nil)
	registerLegacyDraw("MagicTailLinkDraw", C.nox_thing_magic_tail_link_draw, nox_thing_magic_tail_link_draw, 0, nil)
	registerLegacyDraw("MagicMissileTailLinkDraw", C.nox_thing_magic_missle_tail_link_draw, nox_thing_magic_missle_tail_link_draw, 0, nil)
	registerLegacyDraw("MagicSparkleDraw", C.nox_thing_magic_sparkle_draw, nox_thing_magic_sparkle_draw, 0, nil)
	registerLegacyDraw("PlayerWaypointDraw", C.nox_thing_player_waypoint_draw, nox_thing_player_waypoint_draw, 0, nil)
	registerLegacyDraw("WeaponDraw", C.nox_thing_weapon_draw, nox_thing_weapon_draw, 1, wrapDrawParse(parseStaticDraw))
	registerLegacyDraw("ArmorDraw", C.nox_thing_armor_draw, nox_thing_armor_draw, 1, wrapDrawParse(parseStaticDraw))
	registerLegacyDraw("WeaponAnimateDraw", C.nox_thing_weapon_animate_draw, nox_thing_weapon_animate_draw, 3, wrapDrawParse(parseAnimateDraw))
	registerLegacyDraw("ArmorAnimateDraw", C.nox_thing_armor_animate_draw, nox_thing_armor_animate_draw, 3, wrapDrawParse(parseAnimateDraw))
	registerLegacyDraw("FlagDraw", C.nox_thing_flag_draw, nox_thing_flag_draw, 3, wrapDrawParse(parseAnimateDraw))
	registerLegacyDraw("BaseDraw", C.nox_thing_base_draw, nox_thing_base_draw, 1, wrapDrawParse(parseStaticDraw))
	registerLegacyDraw("SphericalShieldDraw", C.nox_thing_spherical_shield_draw, nox_thing_spherical_shield_draw, 3, wrapDrawParse(parseAnimateDraw))
	registerLegacyDraw("SummonEffectDraw", C.nox_thing_summon_effect_draw, nox_thing_summon_effect_draw, 3, wrapDrawParse(parseAnimateDraw))
	registerLegacyDraw("UndeadKillerDraw", C.nox_thing_undead_killer_draw, nox_thing_undead_killer_draw, 0, nil)
	registerLegacyDraw("ArrowDraw", C.nox_thing_arrow_draw, nox_thing_arrow_draw, 2, wrapDrawParse(parseSlaveDraw))
	registerLegacyDraw("WeakArrowDraw", C.nox_thing_weak_arrow_draw, nox_thing_weak_arrow_draw, 2, wrapDrawParse(parseSlaveDraw))
	registerLegacyDraw("ArrowTailLinkDraw", C.nox_thing_arrow_tail_link_draw, nox_thing_arrow_tail_link_draw, 0, nil)
	registerLegacyDraw("WeakArrowTailLinkDraw", C.nox_thing_weak_arrow_tail_link_draw, nox_thing_weak_arrow_tail_link_draw, 0, nil)
	registerLegacyDraw("BlueRainDraw", C.nox_thing_blue_rain_draw, nox_thing_blue_rain_draw, 0, nil)
	registerLegacyDraw("LevelUpDraw", C.nox_thing_levelup_draw, nox_thing_levelup_draw, 0, nil)
	registerLegacyDraw("OblivionUpDraw", C.nox_thing_oblivion_up_draw, nox_thing_oblivion_up_draw, 0, nil)
	registerLegacyDraw("RainOrbDraw", C.nox_thing_rain_orb_draw, nox_thing_rain_orb_draw, 0, nil)
	registerLegacyDraw("HarpoonDraw", C.nox_thing_harpoon_draw, nox_thing_harpoon_draw, 2, wrapDrawParse(parseSlaveDraw))
	registerLegacyDraw("HarpoonRopeDraw", C.nox_thing_harpoon_rope_draw, nox_thing_harpoon_rope_draw, 0, nil)

	// The engine registers these DRAW names and parsers in package opennox.
	bindLegacyDraw(C.nox_thing_animate_state_draw, nox_thing_animate_state_draw)
	bindLegacyDraw(C.nox_thing_debug_draw, nox_thing_debug_draw)
	bindLegacyDraw(C.nox_thing_maiden_draw, nox_thing_maiden_draw)
	bindLegacyDraw(C.nox_thing_monster_draw, nox_thing_monster_draw)
	bindLegacyDraw(C.nox_thing_npc_draw, nox_thing_npc_draw)
	bindLegacyDraw(C.nox_thing_player_draw, nox_thing_player_draw)
	bindLegacyDraw(C.nox_thing_released_soul_draw, nox_thing_released_soul_draw)
	bindLegacyDraw(C.nox_thing_vector_animate_draw, nox_thing_vector_animate_draw)
}

func registerLegacyDraw[V any, R ~int32](name string, addr unsafe.Pointer, fn func(*V, *nox_drawable) R, kind int, parse client.ThingFieldFunc) {
	client.RegisterDraw(name, addr, kind, parse)
	bindLegacyDraw(addr, fn)
}

func bindLegacyDraw[V any, R ~int32](addr unsafe.Pointer, fn func(*V, *nox_drawable) R) {
	client.BindDrawGo(addr, func(vp *noxrender.Viewport, dr *client.Drawable) int32 {
		return int32(fn((*V)(vp.C()), (*nox_drawable)(dr.C())))
	})
}

var (
	Nox_thing_magic_draw                  func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_magic_missle_draw           func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_magic_missle_tail_link_draw func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_magic_tail_link_draw        func(vp *noxrender.Viewport, dr *client.Drawable) int
)

var (
	Nox_thing_blue_rain_draw   func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_levelup_draw     func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_oblivion_up_draw func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_rain_orb_draw    func(vp *noxrender.Viewport, dr *client.Drawable) int
)

var (
	Nox_thing_glow_orb_draw      func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_glow_orb_move_draw func(vp *noxrender.Viewport, dr *client.Drawable) int
)

var (
	Nox_thing_magic_sparkle_draw func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_pixie_dust_draw    func(vp *noxrender.Viewport, dr *client.Drawable) int
)

var Nox_thing_pixie_draw func(vp *noxrender.Viewport, dr *client.Drawable) int

var Nox_thing_blue_rain_spark_draw func(vp *noxrender.Viewport, dr *client.Drawable) int

var Nox_thing_spherical_shield_draw func(vp *noxrender.Viewport, dr *client.Drawable) int

var Nox_thing_summon_effect_draw func(vp *noxrender.Viewport, dr *client.Drawable) int

var Nox_thing_player_waypoint_draw func(vp *noxrender.Viewport, dr *client.Drawable) int

var Nox_thing_pressure_plate_draw func(vp *noxrender.Viewport, dr *client.Drawable) int

var (
	Nox_thing_spider_spit_draw  func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_black_powder_draw func(vp *noxrender.Viewport, dr *client.Drawable) int
)

var (
	Nox_thing_arrow_draw                func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_weak_arrow_draw           func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_arrow_tail_link_draw      func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_weak_arrow_tail_link_draw func(vp *noxrender.Viewport, dr *client.Drawable) int
)

var (
	Nox_thing_debug_draw          func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_monster_draw        func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_vector_animate_draw func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_animate_state_draw  func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_player_draw         func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_npc_draw            func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_particle_draw       func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_boulder_draw        func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_undead_killer_draw  func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_bubble_draw         func(vp *noxrender.Viewport, dr *client.Drawable) int
	Nox_thing_vortex_draw         func(vp *noxrender.Viewport, dr *client.Drawable) int
)

func wrapDrawParse(parse func(*C.nox_thing, *C.nox_memfile, *C.char, bool) C.bool) client.ThingFieldFunc {
	return func(typ *client.ObjectType, f *binfile.MemFile, str string, buf []byte) error {
		StrNCopyBytes(buf, str)
		parse((*C.nox_thing)(typ.C()), (*C.nox_memfile)(f.C()), (*C.char)(unsafe.Pointer(&buf[0])), typ.UsesHighNativeMemory())
		return nil
	}
}

//export nox_thing_debug_draw
func nox_thing_debug_draw(cvp *nox_draw_viewport_t, cdr *nox_drawable) int32 {
	return int32(Nox_thing_debug_draw(asViewport(cvp), asDrawable(cdr)))
}

//export nox_thing_monster_draw
func nox_thing_monster_draw(vp *nox_draw_viewport_t, dr *nox_drawable) int32 {
	return int32(Nox_thing_monster_draw(asViewport(vp), asDrawable(dr)))
}

//export nox_thing_vector_animate_draw
func nox_thing_vector_animate_draw(vp *nox_draw_viewport_t, dr *nox_drawable) int32 {
	return int32(Nox_thing_vector_animate_draw(asViewport(vp), asDrawable(dr)))
}

//export nox_thing_released_soul_draw
func nox_thing_released_soul_draw(vp *nox_draw_viewport_t, dr *nox_drawable) int32 {
	return int32(Nox_thing_vector_animate_draw(asViewport(vp), asDrawable(dr)))
}

//export nox_thing_animate_state_draw
func nox_thing_animate_state_draw(vp *nox_draw_viewport_t, dr *nox_drawable) int32 {
	return int32(Nox_thing_animate_state_draw(asViewport(vp), asDrawable(dr)))
}

//export nox_thing_player_draw
func nox_thing_player_draw(vp *nox_draw_viewport_t, dr *nox_drawable) int32 {
	return int32(Nox_thing_player_draw(asViewport(vp), asDrawable(dr)))
}

//export nox_thing_npc_draw
func nox_thing_npc_draw(vp *nox_draw_viewport_t, dr *nox_drawable) int32 {
	return int32(Nox_thing_npc_draw(asViewport(vp), asDrawable(dr)))
}

//export nox_thing_particle_draw_native
func nox_thing_particle_draw_native(vp *nox_draw_viewport_t, dr *nox_drawable) int32 {
	if Nox_thing_particle_draw == nil {
		return 1
	}
	return int32(Nox_thing_particle_draw(asViewport(vp), asDrawable(dr)))
}

//export nox_thing_boulder_draw
func nox_thing_boulder_draw(vp *nox_draw_viewport_t, dr *nox_drawable) int32 {
	if Nox_thing_boulder_draw == nil {
		return 1
	}
	return int32(Nox_thing_boulder_draw(asViewport(vp), asDrawable(dr)))
}

//export nox_thing_undead_killer_draw
func nox_thing_undead_killer_draw(vp *nox_draw_viewport_t, dr *nox_drawable) int32 {
	if Nox_thing_undead_killer_draw == nil {
		return 1
	}
	return int32(Nox_thing_undead_killer_draw(asViewport(vp), asDrawable(dr)))
}

//export nox_thing_bubble_draw
func nox_thing_bubble_draw(vp *nox_draw_viewport_t, dr *nox_drawable) int32 {
	return int32(Nox_thing_bubble_draw(asViewport(vp), asDrawable(dr)))
}

//export nox_thing_vortex_draw
func nox_thing_vortex_draw(vp *nox_draw_viewport_t, dr *nox_drawable) int32 {
	return int32(Nox_thing_vortex_draw(asViewport(vp), asDrawable(dr)))
}

//export nox_thing_magic_draw
func nox_thing_magic_draw(vp *nox_draw_viewport_t, dr *nox_drawable) int32 {
	return int32(Nox_thing_magic_draw(asViewport(vp), asDrawable(dr)))
}

//export nox_thing_magic_missle_draw
func nox_thing_magic_missle_draw(vp *nox_draw_viewport_t, dr *nox_drawable) int32 {
	return int32(Nox_thing_magic_missle_draw(asViewport(vp), asDrawable(dr)))
}

//export nox_thing_magic_missle_tail_link_draw
func nox_thing_magic_missle_tail_link_draw(vp *nox_draw_viewport_t, dr *nox_drawable) int32 {
	return int32(Nox_thing_magic_missle_tail_link_draw(asViewport(vp), asDrawable(dr)))
}

//export nox_thing_magic_tail_link_draw
func nox_thing_magic_tail_link_draw(vp *nox_draw_viewport_t, dr *nox_drawable) int32 {
	return int32(Nox_thing_magic_tail_link_draw(asViewport(vp), asDrawable(dr)))
}

//export nox_thing_blue_rain_draw
func nox_thing_blue_rain_draw(vp *nox_draw_viewport_t, dr *nox_drawable) int32 {
	return int32(Nox_thing_blue_rain_draw(asViewport(vp), asDrawable(dr)))
}

//export nox_thing_levelup_draw
func nox_thing_levelup_draw(vp *nox_draw_viewport_t, dr *nox_drawable) int32 {
	return int32(Nox_thing_levelup_draw(asViewport(vp), asDrawable(dr)))
}

//export nox_thing_oblivion_up_draw
func nox_thing_oblivion_up_draw(vp *nox_draw_viewport_t, dr *nox_drawable) int32 {
	return int32(Nox_thing_oblivion_up_draw(asViewport(vp), asDrawable(dr)))
}

//export nox_thing_rain_orb_draw
func nox_thing_rain_orb_draw(vp *nox_draw_viewport_t, dr *nox_drawable) int32 {
	return int32(Nox_thing_rain_orb_draw(asViewport(vp), asDrawable(dr)))
}

//export nox_thing_spider_spit_draw
func nox_thing_spider_spit_draw(vp *nox_draw_viewport_t, dr *nox_drawable) int32 {
	return int32(Nox_thing_spider_spit_draw(asViewport(vp), asDrawable(dr)))
}

//export nox_thing_black_powder_draw
func nox_thing_black_powder_draw(vp *nox_draw_viewport_t, dr *nox_drawable) int32 {
	return int32(Nox_thing_black_powder_draw(asViewport(vp), asDrawable(dr)))
}

//export nox_thing_blue_rain_spark_draw
func nox_thing_blue_rain_spark_draw(vp *nox_draw_viewport_t, dr *nox_drawable) int32 {
	return int32(Nox_thing_blue_rain_spark_draw(asViewport(vp), asDrawable(dr)))
}

//export nox_thing_spherical_shield_draw
func nox_thing_spherical_shield_draw(vp *nox_draw_viewport_t, dr *nox_drawable) int32 {
	return int32(Nox_thing_spherical_shield_draw(asViewport(vp), asDrawable(dr)))
}

//export nox_thing_summon_effect_draw
func nox_thing_summon_effect_draw(vp *nox_draw_viewport_t, dr *nox_drawable) int32 {
	return int32(Nox_thing_summon_effect_draw(asViewport(vp), asDrawable(dr)))
}

//export nox_thing_player_waypoint_draw
func nox_thing_player_waypoint_draw(vp *nox_draw_viewport_t, dr *nox_drawable) int32 {
	return int32(Nox_thing_player_waypoint_draw(asViewport(vp), asDrawable(dr)))
}

//export nox_thing_pressure_plate_draw
func nox_thing_pressure_plate_draw(vp *nox_draw_viewport_t, dr *nox_drawable) int32 {
	return int32(Nox_thing_pressure_plate_draw(asViewport(vp), asDrawable(dr)))
}

//export nox_thing_arrow_draw
func nox_thing_arrow_draw(vp *nox_draw_viewport_t, dr *nox_drawable) int32 {
	return int32(Nox_thing_arrow_draw(asViewport(vp), asDrawable(dr)))
}

//export nox_thing_weak_arrow_draw
func nox_thing_weak_arrow_draw(vp *nox_draw_viewport_t, dr *nox_drawable) int32 {
	return int32(Nox_thing_weak_arrow_draw(asViewport(vp), asDrawable(dr)))
}

//export nox_thing_arrow_tail_link_draw
func nox_thing_arrow_tail_link_draw(vp *nox_draw_viewport_t, dr *nox_drawable) int32 {
	return int32(Nox_thing_arrow_tail_link_draw(asViewport(vp), asDrawable(dr)))
}

//export nox_thing_weak_arrow_tail_link_draw
func nox_thing_weak_arrow_tail_link_draw(vp *nox_draw_viewport_t, dr *nox_drawable) int32 {
	return int32(Nox_thing_weak_arrow_tail_link_draw(asViewport(vp), asDrawable(dr)))
}

//export nox_thing_pixie_draw
func nox_thing_pixie_draw(vp *nox_draw_viewport_t, dr *nox_drawable) int32 {
	return int32(Nox_thing_pixie_draw(asViewport(vp), asDrawable(dr)))
}

//export nox_thing_magic_sparkle_draw
func nox_thing_magic_sparkle_draw(vp *nox_draw_viewport_t, dr *nox_drawable) int32 {
	return int32(Nox_thing_magic_sparkle_draw(asViewport(vp), asDrawable(dr)))
}

//export nox_thing_pixie_dust_draw
func nox_thing_pixie_dust_draw(vp *nox_draw_viewport_t, dr *nox_drawable) int32 {
	return int32(Nox_thing_pixie_dust_draw(asViewport(vp), asDrawable(dr)))
}

//export nox_thing_glow_orb_draw
func nox_thing_glow_orb_draw(vp *nox_draw_viewport_t, dr *nox_drawable) int32 {
	return int32(Nox_thing_glow_orb_draw(asViewport(vp), asDrawable(dr)))
}

//export nox_thing_glow_orb_move_draw
func nox_thing_glow_orb_move_draw(vp *nox_draw_viewport_t, dr *nox_drawable) int32 {
	return int32(Nox_thing_glow_orb_move_draw(asViewport(vp), asDrawable(dr)))
}

func Nox_xxx_drawObject_4C4770_draw(vp *noxrender.Viewport, dr *client.Drawable, img noxrender.ImageHandle) {
	drawObject4C4770(vp, dr, img)
}
func Sub_495180(id int) (cur, max int, alt, ok bool) {
	var (
		curV, maxV C.uint16_t
		altV       C.uint8_t
	)
	ok = sub_495180(C.int(id), &curV, &maxV, &altV) != 0
	return int(curV), int(maxV), altV != 0, ok
}

func Get_nox_thing_static_random_draw() unsafe.Pointer {
	return C.nox_thing_static_random_draw
}
func Get_nox_thing_static_draw() unsafe.Pointer {
	return C.nox_thing_static_draw
}
func Get_nox_thing_boulder_draw() unsafe.Pointer {
	return C.nox_thing_boulder_draw
}
func Get_nox_thing_monster_gen_draw() unsafe.Pointer {
	return C.nox_thing_monster_gen_draw
}
func Get_nox_thing_undead_killer_draw() unsafe.Pointer {
	return C.nox_thing_undead_killer_draw
}
func Get_nox_thing_red_spark_draw() unsafe.Pointer {
	return C.nox_thing_red_spark_draw
}
func Get_nox_thing_blue_spark_draw() unsafe.Pointer {
	return C.nox_thing_blue_spark_draw
}
func Get_nox_thing_yellow_spark_draw() unsafe.Pointer {
	return C.nox_thing_yellow_spark_draw
}
func Get_nox_thing_green_spark_draw() unsafe.Pointer {
	return C.nox_thing_green_spark_draw
}
func Get_nox_thing_cyan_spark_draw() unsafe.Pointer {
	return C.nox_thing_cyan_spark_draw
}
func Get_nox_thing_violet_spark_draw() unsafe.Pointer {
	return C.nox_thing_violet_spark_draw
}
func Get_nox_thing_white_spark_draw() unsafe.Pointer {
	return C.nox_thing_white_spark_draw
}
func Get_nox_thing_death_ball_spark_draw() unsafe.Pointer {
	return C.nox_thing_death_ball_spark_draw
}
func Get_nox_thing_blue_rain_spark_draw() unsafe.Pointer {
	return C.nox_thing_blue_rain_spark_draw
}
func Get_nox_thing_blue_rain_draw() unsafe.Pointer {
	return C.nox_thing_blue_rain_draw
}
func Get_nox_thing_levelup_draw() unsafe.Pointer {
	return C.nox_thing_levelup_draw
}
func Get_nox_thing_oblivion_up_draw() unsafe.Pointer {
	return C.nox_thing_oblivion_up_draw
}
func Get_nox_thing_rain_orb_draw() unsafe.Pointer {
	return C.nox_thing_rain_orb_draw
}
func Get_nox_thing_pixie_draw() unsafe.Pointer {
	return C.nox_thing_pixie_draw
}
func Get_nox_thing_pixie_dust_draw() unsafe.Pointer {
	return C.nox_thing_pixie_dust_draw
}
func Get_nox_thing_magic_sparkle_draw() unsafe.Pointer {
	return C.nox_thing_magic_sparkle_draw
}
func Get_nox_thing_black_powder_draw() unsafe.Pointer {
	return C.nox_thing_black_powder_draw
}
func Get_nox_thing_spider_spit_draw() unsafe.Pointer {
	return C.nox_thing_spider_spit_draw
}
func Get_nox_thing_bubble_draw() unsafe.Pointer {
	return C.nox_thing_bubble_draw
}
func Get_nox_thing_vortex_draw() unsafe.Pointer {
	return C.nox_thing_vortex_draw
}
func Get_nox_thing_magic_draw() unsafe.Pointer {
	return C.nox_thing_magic_draw
}
func Get_nox_thing_magic_missle_draw() unsafe.Pointer {
	return C.nox_thing_magic_missle_draw
}
func Get_nox_thing_magic_tail_link_draw() unsafe.Pointer {
	return C.nox_thing_magic_tail_link_draw
}
func Get_nox_thing_magic_missle_tail_link_draw() unsafe.Pointer {
	return C.nox_thing_magic_missle_tail_link_draw
}
func Get_nox_thing_player_waypoint_draw() unsafe.Pointer {
	return C.nox_thing_player_waypoint_draw
}
func Get_nox_thing_pressure_plate_draw() unsafe.Pointer {
	return C.nox_thing_pressure_plate_draw
}
func Get_nox_thing_trigger_draw() unsafe.Pointer {
	return C.nox_thing_trigger_draw
}
func Get_nox_thing_arrow_draw() unsafe.Pointer {
	return C.nox_thing_arrow_draw
}
func Get_nox_thing_weak_arrow_draw() unsafe.Pointer {
	return C.nox_thing_weak_arrow_draw
}
func Get_nox_thing_arrow_tail_link_draw() unsafe.Pointer {
	return C.nox_thing_arrow_tail_link_draw
}
func Get_nox_thing_weak_arrow_tail_link_draw() unsafe.Pointer {
	return C.nox_thing_weak_arrow_tail_link_draw
}
func Get_nox_thing_monster_draw() unsafe.Pointer {
	return C.nox_thing_monster_draw
}
func Get_nox_thing_maiden_draw() unsafe.Pointer {
	return C.nox_thing_maiden_draw
}
func Get_nox_thing_player_draw() unsafe.Pointer {
	return C.nox_thing_player_draw
}
func Get_nox_thing_animate_draw() unsafe.Pointer {
	return C.nox_thing_animate_draw
}
func Get_nox_thing_glyph_draw() unsafe.Pointer {
	return C.nox_thing_glyph_draw
}
func Get_nox_thing_spherical_shield_draw() unsafe.Pointer {
	return C.nox_thing_spherical_shield_draw
}
func Get_nox_thing_summon_effect_draw() unsafe.Pointer {
	return C.nox_thing_summon_effect_draw
}
func Get_nox_thing_animate_state_draw() unsafe.Pointer {
	return C.nox_thing_animate_state_draw
}
func Get_nox_thing_vector_animate_draw() unsafe.Pointer {
	return C.nox_thing_vector_animate_draw
}
func Get_nox_thing_released_soul_draw() unsafe.Pointer {
	return C.nox_thing_released_soul_draw
}
func Get_nox_thing_debug_draw() unsafe.Pointer {
	return C.nox_thing_debug_draw
}
func Get_nox_thing_npc_draw() unsafe.Pointer {
	return C.nox_thing_npc_draw
}

func Nox_thing_slave_draw(vp *noxrender.Viewport, dr *client.Drawable) int {
	return int(nox_thing_slave_draw((*C.uint32_t)(vp.C()), (*C.nox_drawable)(dr.C())))
}

func Nox_thing_animate_draw(vp *noxrender.Viewport, dr *client.Drawable) int {
	return int(nox_thing_animate_draw((*C.uint32_t)(vp.C()), (*C.nox_drawable)(dr.C())))
}
