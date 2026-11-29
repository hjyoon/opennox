package legacy

import (
	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/server"
)

func Nox_xxx_playerMakeDefItems_4EF7D0(a1 *server.Object, a2 int32, a3 int32) uint8 {
	return playerMakeDefItemsCall4EF7D0(a1, a2, a3)
}

func Nox_xxx_isUnit_4E5B50(a1 *server.Object) int {
	return bool2int(objectIsUnit_4E5B50(a1))
}

func Sub_4E5B80(a1 *server.Object) int {
	return bool2int(objectIsCoopPlayerPixieRuntime_4E5B80(a1))
}

func Sub_4E81D0(a1 *server.Object) {
	GetServer().S().ClearPixieTarget4E81D0(a1)
}

func Nox_xxx_calcDistance_4E6C00(a1 *server.Object, a2 *server.Object) float32 {
	return float32(objectDistance_4E6C00(a1, a2))
}

func Nox_server_getObjectFromNetCode_4ECCB0(a1 int) *server.Object {
	return GetServer().S().ObjectFromNetCode4ECCB0(uint32(a1))
}

func Nox_xxx_decay_5116F0(a1 *server.Object) {
	GetServer().S().DecayRemove5116F0(a1)
}

func Sub_4ECFA0(a1 *server.Object) {
	GetServer().S().ObjectNetCodeCacheRemove4ECFA0(a1)
}

func Nox_xxx_objectSetOff_4E7600(a1 *server.Object) {
	objectSetOffRuntime4E7600(a1)
}

func Nox_xxx_objectSetOn_4E75B0(a1 *server.Object) {
	objectSetOnRuntime4E75B0(a1)
}

func Nox_xxx_objectToggle_4E7650(a1 *server.Object) (result byte, wasEnabled bool) {
	return objectToggleNative4E7650(a1, objectSetOffRuntime4E7600, objectSetOnRuntime4E75B0)
}

func Nox_xxx_drop_4ED790(a1 *server.Object, a2 *server.Object, pos types.Pointf) int {
	return int(objectDropDispatchCall4ED790(a1, a2, &pos))
}

func Nox_xxx_unitsHaveSameTeam_4EC520(a1, a2 *server.Object) bool {
	return server.UnitsHaveSameTeam4EC520(a1, a2)
}

func Nox_xxx_playerCanMove_4F9BC0(a1 *server.Object) int {
	return int(server.PlayerCanMove4F9BC0(a1))
}

func Nox_xxx_playerCanAttack_4F9C40(a1 *server.Object) int {
	return int(server.PlayerCanAttack4F9C40(a1))
}

func Nox_xxx_playerSubStamina_4F7D30(a1 *server.Object, a2 int) int {
	return int(GetServer().S().PlayerSubStamina4F7D30(a1, int32(a2)))
}

func Sub_4E7540(a1 *server.Object, a2 *server.Object) {
	recordPlayerAttributionRuntime4E7540(a1, a2)
}

func Nox_xxx_playerCheckStrength_4F3180(a1 *server.Object, a2 *server.Object) bool {
	return playerCheckStrengthCall4F3180(a1, a2) != 0
}

func Nox_xxx_unitDamageClear_4EE5E0(a1 *server.Object, a2 int) {
	unitDamageClearCall4EE5E0(a1, int32(a2))
}

func Nox_xxx_unitAdjustHP_4EE460(a1 *server.Object, a2 int) {
	unitAdjustHPCall4EE460(a1, int32(a2))
}

func Nox_xxx_unitInitPlayer_4EFE80(a1 *server.Object) uint8 {
	return playerUnitInitCall4EFE80(a1)
}

func Nox_xxx_playerRespawnItem_4EF750(a1 *server.Object, a2 string, attrs *server.ModifierInitData, a4 int32, a5 int32) *server.Object {
	return playerRespawnItemCall4EF750(a1, a2, attrs, a4, a5)
}

func Sub_511100(a1 int) {
	GetServer().S().SentryGlobeSendToPlayer511100(a1)
}

func Nox_xxx_decay_511750() {
	srv := GetServer()
	srv.S().DecayTick511750(srv.DelayedDelete)
}

func Nox_xxx_updatePoison_4EE8F0(a1 *server.Object, a2 int) {
	GetServer().S().UpdatePoison4EE8F0(a1, int32(a2))
}

func Nox_xxx_updateUnitBuffs_4FF620(a1 *server.Object) {
	unitBuffUpdateLegacy4FF620(a1)
}

func SetFlagObjectCount417EC0(count uint32) {
	worldWordStorage.team_entries_limit = uint32(count)
}

func Nox_xxx_decayDestroy_5117B0() {
	GetServer().S().DecayDestroy5117B0()
}

func Sub_510E50() {
	GetServer().S().SentryGlobeReset510E50()
}

func Sub_4ECFE0() {
	GetServer().S().ObjectNetCodeCacheClear4ECFE0()
}

func Nox_xxx_mobInformOwnerHP_4EE4C0(a1 *server.Object) {
	mobInformOwnerHPCall4EE4C0(a1)
}

func Nox_xxx_protectMana_56F9E0(a1 int, a2 int16) {
	addPlayerProtectedStat(uint32(a1), uint32(a2))
}
