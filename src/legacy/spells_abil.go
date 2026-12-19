package legacy

import "C"
import (
	"github.com/opennox/opennox/v1/server"
)

//export sub_4FC0B0
func sub_4FC0B0(unit *nox_object_t, ability int32) { ResetUnitAbility_4FC0B0(asObjectS(unit), ability) }

//export nox_xxx_playerCancelAbils_4FC180
func nox_xxx_playerCancelAbils_4FC180(unit *nox_object_t) {
	CancelUnitAbilities_4FC180(asObjectS(unit))
}

//export sub_4FC300
func sub_4FC300(unit *nox_object_t, ability int32) {
	DisableActiveAbility_4FC300(asObjectS(unit), ability)
}

//export sub_4FC070
func sub_4FC070(unit *nox_object_t, abilityID, remainingFrames int32) {
	GetServer().S().Abils.SetRemainingAbilityFrames_4FC070(asObjectS(unit), server.Ability(abilityID), remainingFrames)
}

//export sub_4FC030
func sub_4FC030(unit *nox_object_t, abilityID int32) int32 {
	return GetServer().S().Abils.RemainingAbilityFrames_4FC030(asObjectS(unit), server.Ability(abilityID))
}

//export nox_xxx_abilityGetName_425250
func nox_xxx_abilityGetName_425250(abilityID int32) *C.char {
	return internCStr(server.Ability(abilityID).String())
}

//export sub_4FBE60
func sub_4FBE60(unit *nox_object_t, abilityID int32) int32 {
	return GetServer().S().Abils.PlayerAbilityCooldownGet4FBE60(asObjectS(unit), server.Ability(abilityID))
}

//export sub_4FBEA0
func sub_4FBEA0(unit *nox_object_t, abilityID, remainingFrames int32) int32 {
	return GetServer().S().Abils.PlayerAbilityCooldownSet4FBEA0(asObjectS(unit), server.Ability(abilityID), remainingFrames)
}

//export nox_xxx_abilityGetName_0_425260
func nox_xxx_abilityGetName_0_425260(abilityID int32) *wchar2_t {
	return internWStr(AbilityDisplayName_425260(int(abilityID)))
}

//export nox_common_playerIsAbilityActive_4FC250
func nox_common_playerIsAbilityActive_4FC250(unit *nox_object_t, abilityID int32) int32 {
	return int32(bool2int(GetServer().S().Abils.HasAbilityExecution_4FC250(asObjectS(unit), server.Ability(abilityID))))
}

//export nox_xxx_abilityCooldown_4252D0
func nox_xxx_abilityCooldown_4252D0(abilityID int32) int32 {
	return int32(AbilityCooldownFrames_4252D0(int(abilityID)))
}

//export sub_4252F0
func sub_4252F0(ability32 int32) *wchar2_t {
	description, ok := AbilityDescription_4252F0(int(ability32))
	if !ok {
		return nil
	}
	return internWStr(description)
}

//export nox_xxx_spellGetAbilityIcon_425310
func nox_xxx_spellGetAbilityIcon_425310(abilityID, variant int32) *nox_video_bag_image_t {
	return (*nox_video_bag_image_t)(AbilityIcon_425310(int(abilityID), int(variant)))
}

//export nox_xxx_bookFirstKnownAbil_425330
func nox_xxx_bookFirstKnownAbil_425330() int32 { return int32(FirstLoadedAbility_425330()) }

//export nox_xxx_bookNextKnownAbil_425350
func nox_xxx_bookNextKnownAbil_425350(previousAbility32 int32) int32 {
	previousAbility := int(previousAbility32)
	return int32(NextLoadedAbility_425350(previousAbility))
}

//export sub_425450
func sub_425450(ability32 int32) int32 {
	ability := int(ability32)
	return int32(AbilityFlags_425450(ability))
}

//export nox_xxx_netAbilRepotState_4D8100
func nox_xxx_netAbilRepotState_4D8100(unit *nox_object_t, ability, ready C.char) {
	ReportAbilityCooldownState_4D8100(asObjectS(unit), server.Ability(ability), byte(ready))
}
