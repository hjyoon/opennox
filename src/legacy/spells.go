package legacy

/*
#include "defs.h"
#include "server__magic__plyrspel.h"
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4.h"
#include "GAME4_2.h"
#include "GAME4_3.h"
#include "GAME5_2.h"
#include "server__magic__spell__execdur.h"
#include "spell_accept_4fd400.h"
#include "spell_cast_by_user_4fdd20.h"
#include "spell_projectile_create_4fdda0.h"
#include "collision_enchant_4fdf90.h"
#include "random_spell_selection_4fe060.h"


int nox_xxx_spellCastCleansingFlame_52D5C0(int a1, nox_object_t* a2p, nox_object_t* a3p, nox_object_t* a4p, void* a5p, int a6);
int nox_xxx_spellWallCreate_4FFA90(void* a1);
int nox_xxx_spellWallUpdate_500070(void* a1);
void nox_xxx_spellWallDestroy_500080(void* a1);
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/server"
)

//export nox_xxx_spellGetDefArrayPtr_424820
func nox_xxx_spellGetDefArrayPtr_424820() unsafe.Pointer {
	return GetServer().S().Spells.PhonemeTree().C()
}

//export nox_xxx_getEnchantSpell_424920
func nox_xxx_getEnchantSpell_424920(enchantID32 int32) int32 {
	enchantID := int(enchantID32)
	return int32(int(server.EnchantID(enchantID).Spell()))
}

//export nox_xxx_getEnchantName_4248F0
func nox_xxx_getEnchantName_4248F0(enchantID32 int32) *C.char {
	enchantID := int(enchantID32)
	return internCStr(server.EnchantID(enchantID).String())
}

//export nox_xxx_enchantByName_424880
func nox_xxx_enchantByName_424880(name *C.char) int32 {
	enchantID, ok := server.ParseEnchant(GoString(name))
	if !ok {
		return int32(-1)
	}
	return int32(int(enchantID))
}

//export nox_xxx_spellNameByN_424870
func nox_xxx_spellNameByN_424870(spellID32 int32) *C.char {
	spellID := int(spellID32)
	name := spell.ID(spellID).String()
	if name == "" {
		return nil
	}
	return internCStr(name)
}

//export nox_xxx_spellNameToN_4243F0
func nox_xxx_spellNameToN_4243F0(name *C.char) int32 {
	spellName := GoString(name)
	spellID := spell.ParseID(spellName)
	if spellID <= 0 {
		return int32(0)
	}
	return int32(int(spellID))
}

//export nox_xxx_spellFlySearchTarget_540610
func nox_xxx_spellFlySearchTarget_540610(aimPoint *C.float2, source *nox_object_t, spellFlags C.int, radius C.float, includeSource C.int, cursorOwner *nox_object_t) *nox_object_t {
	var aimPos *types.Pointf
	if aimPoint != nil {
		aimPos = &types.Pointf{X: float32(aimPoint.field_0), Y: float32(aimPoint.field_4)}
	}
	return asObjectC(GetServer().S().FindSpellProjectileTarget_540610(aimPos, ToObjS(source), things.SpellFlags(spellFlags), float32(radius), int(includeSource), asObjectS(cursorOwner)))
}

//export nox_xxx_spellGetAud44_424800
func nox_xxx_spellGetAud44_424800(spellID, kind int32) int32 {
	return spellAudio424800(spellID, kind)
}

//export nox_xxx_spellTitle_424930
func nox_xxx_spellTitle_424930(spellID int32) *wchar2_t {
	return (*wchar2_t)(unsafe.Pointer(spellTitleWide(int(spellID))))
}

//export nox_xxx_spellDescription_424A30
func nox_xxx_spellDescription_424A30(spellID32 int32) *wchar2_t {
	spellID := int(spellID32)
	description, ok := Nox_xxx_spellDescription_424A30(spellID)
	if !ok {
		return nil
	}
	return internWStr(description)
}

//export nox_xxx_spellByTitle_424960
func nox_xxx_spellByTitle_424960(title *wchar2_t) int32 {
	return int32(int(GetServer().S().Spells.ByTitle((GoWString(title)))))
}

//export nox_xxx_spellManaCost_4249A0
func nox_xxx_spellManaCost_4249A0(spellID, level int32) int32 {
	return spellManaCost4249A0(spellID, level)
}

//export nox_xxx_spellPhonemes_424A20
func nox_xxx_spellPhonemes_424A20(spellID32, phonemeIndex32 int32) C.char {
	spellID := int(spellID32)
	phonemeIndex := int(phonemeIndex32)
	return C.char(GetServer().S().Spells.Phoneme(spell.ID(spellID), phonemeIndex))
}

//export nox_xxx_spellHasFlags_424A50
func nox_xxx_spellHasFlags_424A50(spellID32, flags32 int32) C.bool {
	spellID := int(spellID32)
	flags := int(flags32)
	return C.bool(GetServer().S().Spells.HasFlags(spell.ID(spellID), things.SpellFlags(flags)))
}

//export nox_xxx_spellFlags_424A70
func nox_xxx_spellFlags_424A70(spellID32 int32) C.uint {
	spellID := int(spellID32)
	return C.uint(GetServer().S().Spells.Flags(spell.ID(spellID)))
}

//export nox_xxx_playerCheckSpellClass_57AEA0
func nox_xxx_playerCheckSpellClass_57AEA0(class, spellID C.int) C.int {
	return C.int(playerCheckSpellClass57AEA0(int32(class), int32(spellID)))
}

//export nox_xxx_spellIcon_424A90
func nox_xxx_spellIcon_424A90(spellID32 int32) unsafe.Pointer {
	spellID := int(spellID32)
	return Nox_xxx_spellIcon_424A90(spellID)
}

//export nox_xxx_spellIconHighlight_424AB0
func nox_xxx_spellIconHighlight_424AB0(spellID32 int32) unsafe.Pointer {
	spellID := int(spellID32)
	return Nox_xxx_spellIconHighlight_424AB0(spellID)
}

//export nox_xxx_spellFirstValid_424AD0
func nox_xxx_spellFirstValid_424AD0() int32 { return int32(int(GetServer().S().Spells.FirstValid())) }

//export nox_xxx_spellNextValid_424AF0
func nox_xxx_spellNextValid_424AF0(spellID32 int32) int32 {
	spellID := int(spellID32)
	return int32(int(GetServer().S().Spells.NextValid(spell.ID(spellID))))
}

//export nox_xxx_spellIsValid_424B50
func nox_xxx_spellIsValid_424B50(spellID32 int32) C.bool {
	spellID := int(spellID32)
	return C.bool(GetServer().S().Spells.DefByInd(spell.ID(spellID)).IsValid())
}

//export nox_xxx_spellIsEnabled_424B70
func nox_xxx_spellIsEnabled_424B70(spellID32 int32) C.bool {
	spellID := int(spellID32)
	return C.bool(GetServer().S().Spells.DefByInd(spell.ID(spellID)).IsEnabled())
}

//export nox_xxx_spellEnable_424B90
func nox_xxx_spellEnable_424B90(spellID32 int32) C.bool {
	spellID := int(spellID32)
	return C.bool(GetServer().S().Spells.Enable(spell.ID(spellID), true))
}

//export nox_xxx_spellDisable_424BB0
func nox_xxx_spellDisable_424BB0(spellID32 int32) C.bool {
	spellID := int(spellID32)
	return C.bool(GetServer().S().Spells.Enable(spell.ID(spellID), false))
}

//export nox_xxx_spellCanUseInTrap_424BF0
func nox_xxx_spellCanUseInTrap_424BF0(spellID32 int32) C.bool {
	spellID := int(spellID32)
	return C.bool(GetServer().S().Spells.CanUseInTraps(spell.ID(spellID)))
}

//export nox_xxx_spellPrice_424C40
func nox_xxx_spellPrice_424C40(spellID32 int32) int32 {
	spellID := int(spellID32)
	return int32(GetServer().S().Spells.Price(spell.ID(spellID)))
}

//export nox_xxx_spellEnableAll_424BD0
func nox_xxx_spellEnableAll_424BD0() { GetServer().S().Spells.EnableAll() }

//export nox_xxx_spellAccept_4FD400
func nox_xxx_spellAccept_4FD400(
	spellID C.int32_t,
	source, owner, castingObject *C.nox_object_t,
	arg *C.nox_spell_accept_arg_t,
	level C.int32_t,
) C.int32_t {
	return C.int32_t(GetServer().SpellAccept4FD400(
		spell.ID(int32(spellID)),
		asObjectS((*nox_object_t)(source)),
		asObjectS((*nox_object_t)(owner)),
		asObjectS((*nox_object_t)(castingObject)),
		(*server.SpellAcceptArg)(unsafe.Pointer(arg)),
		int32(level),
	))
}

func spellAcceptExportCall4FD400(
	spellID int32,
	source, owner, castingObject *server.Object,
	arg *server.SpellAcceptArg,
	level int32,
) int32 {
	return int32(C.nox_xxx_spellAccept_4FD400(
		C.int32_t(spellID),
		(*C.nox_object_t)(unsafe.Pointer(source)),
		(*C.nox_object_t)(unsafe.Pointer(owner)),
		(*C.nox_object_t)(unsafe.Pointer(castingObject)),
		(*C.nox_spell_accept_arg_t)(unsafe.Pointer(arg)),
		C.int32_t(level),
	))
}

func spellAcceptArgCSize4FD400() uintptr {
	return uintptr(C.sizeof_nox_spell_accept_arg_t)
}

//export nox_xxx_castSpellByUser_4FDD20
func nox_xxx_castSpellByUser_4FDD20(
	spellID C.int32_t,
	caster *C.nox_object_t,
	arg *C.nox_spell_accept_arg_t,
) C.int32_t {
	return C.int32_t(Nox_xxx_castSpellByUser_4FDD20(
		int32(spellID),
		asObjectS((*nox_object_t)(caster)),
		(*server.SpellAcceptArg)(unsafe.Pointer(arg)),
	))
}

func castSpellByUserExportCall4FDD20(
	spellID int32,
	caster *server.Object,
	arg *server.SpellAcceptArg,
) int32 {
	return int32(C.nox_xxx_castSpellByUser_4FDD20(
		C.int32_t(spellID),
		(*C.nox_object_t)(unsafe.Pointer(caster)),
		(*C.nox_spell_accept_arg_t)(unsafe.Pointer(arg)),
	))
}

//export nox_xxx_createSpellFly_4FDDA0
func nox_xxx_createSpellFly_4FDDA0(
	source, target *C.nox_object_t,
	spellID C.int32_t,
) *C.nox_object_t {
	projectile := Nox_xxx_createSpellFly_4FDDA0(
		asObjectS((*nox_object_t)(source)),
		asObjectS((*nox_object_t)(target)),
		spell.ID(int32(spellID)),
	)
	return (*C.nox_object_t)(asObjectC(projectile))
}

func createSpellProjectileExportCall4FDDA0(
	source, target *server.Object,
	spellID int32,
) *server.Object {
	return asObjectS((*nox_object_t)(C.nox_xxx_createSpellFly_4FDDA0(
		(*C.nox_object_t)(asObjectC(source)),
		(*C.nox_object_t)(asObjectC(target)),
		C.int32_t(spellID),
	)))
}

//export nox_xxx_collide_4FDF90
func nox_xxx_collide_4FDF90(source, target *C.nox_object_t) {
	Nox_xxx_collide_4FDF90(
		asObjectS((*nox_object_t)(source)),
		asObjectS((*nox_object_t)(target)),
	)
}

func collisionEnchantExportCall4FDF90(source, target *server.Object) {
	C.nox_xxx_collide_4FDF90(
		(*C.nox_object_t)(asObjectC(source)),
		(*C.nox_object_t)(asObjectC(target)),
	)
}

//export nox_xxx_unused_4FE060
func nox_xxx_unused_4FE060(firstMask, secondMask C.uint32_t) C.int32_t {
	return C.int32_t(Nox_xxx_unused_4FE060(uint32(firstMask), uint32(secondMask)))
}

func randomSpellSelectionExportCall4FE060(firstMask, secondMask uint32) int32 {
	return int32(C.nox_xxx_unused_4FE060(C.uint32_t(firstMask), C.uint32_t(secondMask)))
}

//export sub_4FE100
func sub_4FE100(spellID C.int32_t) C.int32_t {
	return C.int32_t(server.RandomSpellExcluded4FE100(int32(spellID)))
}

func randomSpellExcludedExportCall4FE100(spellID int32) int32 {
	return int32(C.sub_4FE100(C.int32_t(spellID)))
}

//export nox_xxx_spellWallCreate_4FFA90
func nox_xxx_spellWallCreate_4FFA90(durationSpell unsafe.Pointer) int32 {
	return int32(Nox_xxx_spellWallCreate_4FFA90((*server.DurSpell)(durationSpell)))
}

//export nox_xxx_spellWallUpdate_500070
func nox_xxx_spellWallUpdate_500070(durationSpell unsafe.Pointer) int32 {
	return int32(Nox_xxx_spellWallUpdate_500070((*server.DurSpell)(durationSpell)))
}

//export nox_xxx_spellWallDestroy_500080
func nox_xxx_spellWallDestroy_500080(durationSpell unsafe.Pointer) {
	Nox_xxx_spellWallDestroy_500080((*server.DurSpell)(durationSpell))
}

//export nox_xxx_netStopRaySpell_4FEF90
func nox_xxx_netStopRaySpell_4FEF90(durationSpell unsafe.Pointer, obj *nox_object_t) {
	GetServer().S().DurationRayStop4FEF90((*server.DurSpell)(durationSpell), asObjectS(obj))
}

func CallInstantSpellNative(callback unsafe.Pointer, spellID spell.ID, source, owner, castingObject *server.Object, arg *server.SpellAcceptArg, level int) int {
	return callSpellC(callback, C.int(spellID), asObjectC(source), asObjectC(owner), asObjectC(castingObject), unsafe.Pointer(arg), C.int(level))
}
func Nox_xxx_spellGetPower_4FE7B0(spellID spell.ID, caster *server.Object) int {
	return int(spellPowerLegacy4FE7B0(spellID, caster))
}

//export nox_xxx_castShield1_52F5A0
func nox_xxx_castShield1_52F5A0(durationSpell unsafe.Pointer) C.int {
	return C.int(SpellShieldCreateNative52F5A0((*server.DurSpell)(durationSpell)))
}

//export sub_52F650
func sub_52F650(durationSpell unsafe.Pointer) C.int {
	return C.int(SpellShieldUpdateNative52F650((*server.DurSpell)(durationSpell)))
}

//export sub_52F670
func sub_52F670(durationSpell unsafe.Pointer) C.int {
	return C.int(SpellShieldDestroyNative52F670((*server.DurSpell)(durationSpell)))
}

func Nox_xxx_castCurePoison_52CDB0(spellID spell.ID, source, owner, castingObject *server.Object, arg *server.SpellAcceptArg, level int) int {
	return curePoisonCastCall52CDB0(spellID, source, owner, castingObject, arg, level)
}

func Nox_xxx_castFireball_52C790(spellID spell.ID, source, owner, castingObject *server.Object, arg *server.SpellAcceptArg, level int) int {
	return int(fireballCall52C790(int32(spellID), castingObject, int32(level)))
}

func CastLesserHeal_52DD50(spellID spell.ID, source, owner, castingObject *server.Object, arg *server.SpellAcceptArg, level int) int {
	return int(resourceLesserHeal52DD50(int32(spellID), source, owner, arg, resourceSpellDepsForCall52BF20()))
}

func Nox_xxx_castPixies_540440(spellID spell.ID, _ *server.Object, owner, caster *server.Object, _ *server.SpellAcceptArg, level int) int {
	return CastPixies540440(GetServer(), spellID, owner, caster, level)
}

func CastRestoreHealth_52BF20(spellID spell.ID, source, owner, castingObject *server.Object, arg *server.SpellAcceptArg, level int) int {
	return int(resourceRestoreHealth52BF20(arg, resourceSpellDepsForCall52BF20()))
}

func CastRestoreMana_52BF50(spellID spell.ID, source, owner, castingObject *server.Object, arg *server.SpellAcceptArg, level int) int {
	return int(resourceRestoreMana52BF50(arg, resourceSpellDepsForCall52BF20()))
}

func SpellBlinkCreatePointer_530310() unsafe.Pointer {
	return C.nox_xxx_spellBlink2_530310
}

func SpellBlinkUpdatePointer_530380() unsafe.Pointer {
	return C.nox_xxx_spellBlink1_530380
}

func SpellChannelLifeUpdatePointer_52F460() unsafe.Pointer {
	return C.sub_52F460
}

func SpellCharmCreatePointer_5011F0() unsafe.Pointer {
	return C.nox_xxx_charmCreature1_5011F0
}

func SpellCharmUpdatePointer_5013E0() unsafe.Pointer {
	return C.nox_xxx_charmCreatureFinish_5013E0
}

func SpellCharmDestroyPointer_501690() unsafe.Pointer {
	return C.nox_xxx_charmCreature2_501690
}

func SpellTurnUndeadCreatePointer_531310() unsafe.Pointer {
	return C.nox_xxx_spellTurnUndeadCreate_531310
}

func SpellTurnUndeadUpdatePointer_531410() unsafe.Pointer {
	return C.nox_xxx_spellTurnUndeadUpdate_531410
}

func SpellTurnUndeadDestroyPointer_531420() unsafe.Pointer {
	return C.nox_xxx_spellTurnUndeadDelete_531420
}

func SpellDrainManaUpdatePointer_52E210() unsafe.Pointer {
	return C.nox_xxx_spellDrainMana_52E210
}

func SpellLightningCreatePointer_52E820() unsafe.Pointer {
	return C.nox_xxx_spellEnergyBoltStop_52E820
}

func SpellLightningUpdatePointer_52E850() unsafe.Pointer {
	return C.nox_xxx_spellEnergyBoltTick_52E850
}

// SpellLightningDestroyPointer_52ED30 identifies the no-op destroy callback.
func SpellLightningDestroyPointer_52ED30() unsafe.Pointer {
	return C.nullsub_29
}

func SpellFirewalkUpdatePointer_52ED40() unsafe.Pointer {
	return C.nox_xxx_firewalkTick_52ED40
}

func SpellForceOfNatureCreatePointer_52EF30() unsafe.Pointer {
	return C.sub_52EF30
}

func SpellForceOfNatureUpdatePointer_52EFD0() unsafe.Pointer {
	return C.sub_52EFD0
}

func SpellForceOfNatureDestroyPointer_52F1D0() unsafe.Pointer {
	return C.sub_52F1D0
}

func SpellGreaterHealCreatePointer_52F220() unsafe.Pointer {
	return C.sub_52F220
}

func SpellGreaterHealUpdatePointer_52F2E0() unsafe.Pointer {
	return C.sub_52F2E0
}

func SpellChainLightningCreatePointer_52F820() unsafe.Pointer {
	return C.nox_xxx_onStartLightning_52F820
}

func SpellChainLightningUpdatePointer_52F8A0() unsafe.Pointer {
	return C.nox_xxx_onFrameLightning_52F8A0
}

func SpellChainLightningDestroyPointer_530100() unsafe.Pointer {
	return C.sub_530100
}

func SpellShieldCreatePointer_52F5A0() unsafe.Pointer {
	return C.nox_xxx_castShield1_52F5A0
}

func SpellShieldUpdatePointer_52F650() unsafe.Pointer {
	return C.sub_52F650
}

func SpellShieldDestroyPointer_52F670() unsafe.Pointer {
	return C.sub_52F670
}

func SpellMoonglowCreatePointer_531A00() unsafe.Pointer {
	return C.nox_xxx_spellCreateMoonglow_531A00
}

func SpellMoonglowDestroyPointer_531AF0() unsafe.Pointer {
	return C.sub_531AF0
}

func SpellManaBombCreatePointer_530F90() unsafe.Pointer {
	return C.nox_xxx_manaBomb_530F90
}

func SpellManaBombUpdatePointer_5310C0() unsafe.Pointer {
	return C.nox_xxx_manaBombBoom_5310C0
}

func SpellManaBombDestroyPointer_531290() unsafe.Pointer {
	return C.sub_531290
}

func SpellPlasmaCreatePointer_531580() unsafe.Pointer {
	return C.nox_xxx_plasmaSmth_531580
}

func SpellPlasmaUpdatePointer_531600() unsafe.Pointer {
	return C.nox_xxx_plasmaShot_531600
}

func SpellPlasmaDestroyPointer_5319E0() unsafe.Pointer {
	return C.sub_5319E0
}

func SpellOvalShieldCreatePointer_531490() unsafe.Pointer {
	return C.sub_531490
}

func SpellOvalShieldUpdatePointer_5314F0() unsafe.Pointer {
	return C.sub_5314F0
}

func SpellOvalShieldDestroyPointer_531560() unsafe.Pointer {
	return C.sub_531560
}

func SpellSummonCreatePointer_500DA0() unsafe.Pointer {
	return C.nox_xxx_summonStart_500DA0
}

func SpellSummonUpdatePointer_5010D0() unsafe.Pointer {
	return C.nox_xxx_summonFinish_5010D0
}

func SpellSummonDestroyPointer_5011C0() unsafe.Pointer {
	return C.nox_xxx_summonCancel_5011C0
}

func SpellSwapCreatePointer_530CA0() unsafe.Pointer {
	return C.sub_530CA0
}

func SpellSwapUpdatePointer_530D30() unsafe.Pointer {
	return C.sub_530D30
}

func SpellTagCreatePointer_530160() unsafe.Pointer {
	return C.nox_xxx_spellTagCreature_530160
}

func SpellTagUpdatePointer_530250() unsafe.Pointer {
	return C.sub_530250
}

func SpellTagDestroyPointer_530270() unsafe.Pointer {
	return C.sub_530270
}

func SpellTeleportToMarkCreatePointer_5305D0() unsafe.Pointer {
	return C.sub_5305D0
}

func SpellTeleportToMarkUpdatePointer_530650() unsafe.Pointer {
	return C.sub_530650
}

func SpellTeleportPopCreatePointer_530820() unsafe.Pointer {
	return C.nox_xxx_castTele_530820
}

func SpellTeleportPopUpdatePointer_530880() unsafe.Pointer {
	return C.sub_530880
}

func SpellTeleportToTargetCreatePointer_530A30() unsafe.Pointer {
	return C.sub_530A30_spell_execdur
}

func SpellTeleportToTargetUpdatePointer_530B70() unsafe.Pointer {
	return C.nox_xxx_castTTT_530B70
}

func SpellWallCreatePointer_4FFA90() unsafe.Pointer {
	return C.nox_xxx_spellWallCreate_4FFA90
}

func SpellWallUpdatePointer_500070() unsafe.Pointer {
	return C.nox_xxx_spellWallUpdate_500070
}

func SpellWallDestroyPointer_500080() unsafe.Pointer {
	return C.nox_xxx_spellWallDestroy_500080
}
