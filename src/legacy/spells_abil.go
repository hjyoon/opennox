package legacy

import "C"
import (
	"github.com/opennox/opennox/v1/server"
)

//export sub_4FC0B0
func sub_4FC0B0(unit *nox_object_t, ability int32) { ResetUnitAbility_4FC0B0(asObjectS(unit), ability) }

//export nox_xxx_playerCancelAbils_4FC180
func nox_xxx_playerCancelAbils_4FC180(cu *nox_object_t) {
	Nox_xxx_playerCancelAbils_4FC180(asObjectS(cu))
}

//export sub_4FC300
func sub_4FC300(unit *nox_object_t, ability int32) {
	DisableActiveAbility_4FC300(asObjectS(unit), ability)
}

//export sub_4FC070
func sub_4FC070(a1 *nox_object_t, a2_cgo, dt_cgo int32) {
	GetServer().S().Abils.Sub4FC070(asObjectS(a1), server.Ability(a2_cgo), dt_cgo)
}

//export sub_4FC030
func sub_4FC030(a1 *nox_object_t, a2_cgo int32) int32 {
	return GetServer().S().Abils.Sub4FC030(asObjectS(a1), server.Ability(a2_cgo))
}

//export nox_xxx_abilityGetName_425250
func nox_xxx_abilityGetName_425250(a1_cgo int32) *C.char {
	a1 := int(a1_cgo)
	return internCStr(server.Ability(a1).String())
}

//export sub_4FBE60
func sub_4FBE60(a1 *nox_object_t, abil_cgo int32) int32 {
	return GetServer().S().Abils.PlayerAbilityCooldownGet4FBE60(asObjectS(a1), server.Ability(abil_cgo))
}

//export sub_4FBEA0
func sub_4FBEA0(a1 *nox_object_t, abil_cgo, cd_cgo int32) int32 {
	return GetServer().S().Abils.PlayerAbilityCooldownSet4FBEA0(asObjectS(a1), server.Ability(abil_cgo), cd_cgo)
}

//export nox_xxx_abilityGetName_0_425260
func nox_xxx_abilityGetName_0_425260(ca_cgo int32) *wchar2_t {
	ca := int(ca_cgo)
	return internWStr(Nox_xxx_abilityGetName_0_425260(ca))
}

//export nox_common_playerIsAbilityActive_4FC250
func nox_common_playerIsAbilityActive_4FC250(a1 *nox_object_t, a2_cgo int32) int32 {
	return int32(bool2int(GetServer().S().Abils.IsActive(asObjectS(a1), server.Ability(a2_cgo))))
}

//export nox_xxx_abilityCooldown_4252D0
func nox_xxx_abilityCooldown_4252D0(ca_cgo int32) int32 {
	ca := int(ca_cgo)
	return int32(Nox_xxx_abilityCooldown_4252D0(ca))
}

//export sub_4252F0
func sub_4252F0(ability32 int32) *wchar2_t {
	ability := int(ability32)
	return internWStr(AbilityDescription_4252F0(ability))
}

//export nox_xxx_spellGetAbilityIcon_425310
func nox_xxx_spellGetAbilityIcon_425310(abil_cgo, icon_cgo int32) *nox_video_bag_image_t {
	abil := int(abil_cgo)
	icon := int(icon_cgo)
	return (*nox_video_bag_image_t)(Nox_xxx_spellGetAbilityIcon_425310(abil, icon))
}

//export nox_xxx_bookFirstKnownAbil_425330
func nox_xxx_bookFirstKnownAbil_425330() int32 { return int32(Nox_xxx_bookFirstKnownAbil_425330()) }

//export nox_xxx_bookNextKnownAbil_425350
func nox_xxx_bookNextKnownAbil_425350(previousAbility32 int32) int32 {
	previousAbility := int(previousAbility32)
	return int32(Nox_xxx_bookNextKnownAbil_425350(previousAbility))
}

//export sub_425450
func sub_425450(ability32 int32) int32 {
	ability := int(ability32)
	return int32(AbilityFlags_425450(ability))
}

//export nox_xxx_netAbilRepotState_4D8100
func nox_xxx_netAbilRepotState_4D8100(unit *nox_object_t, ability, state C.char) {
	Nox_xxx_netAbilRepotState_4D8100(asObjectS(unit), server.Ability(ability), byte(state))
}
