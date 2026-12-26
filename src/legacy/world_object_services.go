package legacy

import (
	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/server"
)

func MakePlayerDefaultItems_4EF7D0(unit *server.Object, restoreStats int32, keepItems int32) uint8 {
	return playerMakeDefItemsCall4EF7D0(unit, restoreStats, keepItems)
}

// Deprecated: Use IsOfflineMigratingMonster_4E5B50.
func IsUnit_4E5B50(obj *server.Object) int {
	return bool2int(IsOfflineMigratingMonster_4E5B50(obj))
}

func IsCoopPlayerPixie_4E5B80(obj *server.Object) int {
	return bool2int(objectIsCoopPlayerPixieRuntime_4E5B80(obj))
}

func ClearPixieTarget_4E81D0(pixie *server.Object) {
	GetServer().S().ClearPixieTarget4E81D0(pixie)
}

func ObjectDistance_4E6C00(obj *server.Object, other *server.Object) float32 {
	return float32(objectDistance_4E6C00(obj, other))
}

func ObjectFromNetCode_4ECCB0(code int) *server.Object {
	return GetServer().S().ObjectFromNetCode4ECCB0(uint32(code))
}

func CancelObjectDecay_5116F0(obj *server.Object) {
	GetServer().S().DecayRemove5116F0(obj)
}

func RemoveObjectFromNetCodeCache_4ECFA0(obj *server.Object) {
	GetServer().S().ObjectNetCodeCacheRemove4ECFA0(obj)
}

func TurnObjectOff_4E7600(obj *server.Object) {
	objectSetOffRuntime4E7600(obj)
}

func TurnObjectOn_4E75B0(obj *server.Object) {
	objectSetOnRuntime4E75B0(obj)
}

func ToggleObject_4E7650(obj *server.Object) (result byte, wasEnabled bool) {
	return objectToggleNative4E7650(obj, objectSetOffRuntime4E7600, objectSetOnRuntime4E75B0)
}

func DropObject_4ED790(owner *server.Object, item *server.Object, pos types.Pointf) int {
	return int(objectDropDispatchCall4ED790(owner, item, &pos))
}

func UnitsHaveSameTeam_4EC520(unit, other *server.Object) bool {
	return server.UnitsHaveSameTeam4EC520(unit, other)
}

func PlayerCanMove_4F9BC0(unit *server.Object) int {
	return int(server.PlayerCanMove4F9BC0(unit))
}

func PlayerCanAttack_4F9C40(unit *server.Object) int {
	return int(server.PlayerCanAttack4F9C40(unit))
}

func SpendPlayerStamina_4F7D30(unit *server.Object, cost int) int {
	return int(GetServer().S().PlayerSubStamina4F7D30(unit, int32(cost)))
}

func RecordPlayerAttribution_4E7540(source *server.Object, target *server.Object) {
	recordPlayerAttributionRuntime4E7540(source, target)
}

func PlayerMeetsItemStrength_4F3180(player *server.Object, item *server.Object) bool {
	return playerCheckStrengthCall4F3180(player, item) != 0
}

func ApplyDirectDamage_4EE5E0(unit *server.Object, damage int) {
	unitDamageClearCall4EE5E0(unit, int32(damage))
}

func AdjustUnitHP_4EE460(unit *server.Object, delta int) {
	unitAdjustHPCall4EE460(unit, int32(delta))
}

func InitPlayerUnit_4EFE80(unit *server.Object) uint8 {
	return playerUnitInitCall4EFE80(unit)
}

func CreatePlayerInventoryItem_4EF750(player *server.Object, typeID string, attrs *server.ModifierInitData, pickupReport int32, equipReport int32) *server.Object {
	return playerRespawnItemCall4EF750(player, typeID, attrs, pickupReport, equipReport)
}

func SendSentryGlobesToPlayer_511100(playerIndex int) {
	GetServer().S().SentryGlobeSendToPlayer511100(playerIndex)
}

func ProcessObjectDecay_511750() {
	srv := GetServer()
	srv.S().DecayTick511750(srv.DelayedDelete)
}

func UpdatePoison_4EE8F0(unit *server.Object, amount int) {
	GetServer().S().UpdatePoison4EE8F0(unit, int32(amount))
}

func UpdateUnitBuffs_4FF620(unit *server.Object) {
	unitBuffUpdateLegacy4FF620(unit)
}

func SetFlagObjectCount417EC0(count uint32) {
	SetFlagObjectCountInWorld_417EC0(activeGameSettingsWorld(), count)
}

func flagObjectCountInWorld_654D58(world *server.Server) *uint32 {
	if world == nil {
		return &worldWordStorage.mapFlagObjectCount_654D58
	}
	return &world.Map.FlagObjectCount_654D58
}

func SetFlagObjectCountInWorld_417EC0(world *server.Server, count uint32) {
	*flagObjectCountInWorld_654D58(world) = count
}

func ClearObjectDecayQueue_5117B0() {
	GetServer().S().DecayDestroy5117B0()
}

func ResetSentryGlobeList_510E50() {
	GetServer().S().SentryGlobeReset510E50()
}

func ClearObjectNetCodeCache_4ECFE0() {
	GetServer().S().ObjectNetCodeCacheClear4ECFE0()
}

func ReportMonsterHealthToOwner_4EE4C0(monster *server.Object) {
	mobInformOwnerHPCall4EE4C0(monster)
}

func AdjustProtectedMana_56F9E0(token int, delta int16) {
	addPlayerProtectedStat(uint32(token), uint32(delta))
}
