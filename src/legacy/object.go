package legacy

/*
#include "defs.h"
#include "cgo_const.h"
#include "GAME1_1.h"
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4.h"
#include "GAME4_1.h"
#include "GAME4_2.h"
#include "GAME4_3.h"
#include "GAME5_2.h"
#include "aud_event_drop_4ee2f0.h"
#include "inventory_put_4f3070.h"
void nox_xxx_updateHarpoon_54F380(nox_object_t* a1);
void nox_xxx_script_forcedialog_548CD0(nox_object_t* a1, nox_object_t* a2);
wchar2_t* sub_4E39F0_obj_db(nox_object_t* a1);
static uintptr_t nox_test_unitSetOnOff_resultOffset(nox_object_t* obj, int enabled) {
	return (uintptr_t)((uint8_t*)nox_xxx_unitSetOnOff_4E4670(obj, enabled) - (uint8_t*)obj);
}
static uintptr_t nox_test_setUnitBuffFlags_resultOffset(nox_object_t* obj, unsigned int flags) {
	return (uintptr_t)((uint8_t*)nox_xxx_setUnitBuffFlags_4E48F0(obj, flags) - (uint8_t*)obj);
}
static uintptr_t nox_test_modifSetItemAttrs_result(nox_object_t* obj, nox_modifier_attrs_t* attrs, uint32_t team_base) {
	uint32_t* cache = getMemU32Ptr(0x5D4594, 1564960);
	uint32_t old = *cache;
	*cache = team_base;
	uintptr_t result = nox_xxx_modifSetItemAttrs_4E4990(obj, attrs);
	*cache = old;
	return result;
}
static uintptr_t nox_test_setNPCColor_resultOffset(nox_object_t* obj, unsigned char index, const nox_color3_t* color) {
	return (uintptr_t)((uint8_t*)nox_xxx_setNPCColor_4E4A90(obj, index, color) - (uint8_t*)obj);
}
static uintptr_t nox_test_npcSetItemEquipFlags_resultOffset(nox_object_t* obj, nox_object_t* item, int equipped) {
	return (uintptr_t)((uint8_t*)nox_xxx_npcSetItemEquipFlags_4E4B20(obj, item, equipped) - (uint8_t*)obj);
}
*/
import "C"
import (
	"image"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/server"
)

const missileUpdateDataNativeSize = 28 + 3*(cgoABIPointerSize-4)

var _ = [1]struct{}{}[missileUpdateDataNativeSize-unsafe.Sizeof(server.MissileUpdateData{})]

var _ = [1]struct{}{}[20-unsafe.Sizeof(server.ElevatorUpdateData{})]

var _ = [1]struct{}{}[16-unsafe.Sizeof(server.ElevatorShaftUpdateData{})]

var _ = [1]struct{}{}[36-unsafe.Sizeof(server.MoverUpdateData{})]

type nox_object_t = C.nox_object_t

func asObjectC(p *server.Object) *nox_object_t {
	return (*nox_object_t)(p.CObj())
}

func AsObjectP(p unsafe.Pointer) *server.Object {
	return (*server.Object)(p)
}

func asObjectS(p *nox_object_t) *server.Object {
	return (*server.Object)(unsafe.Pointer(p))
}

//export nox_xxx_isUnit_4E5B50
func nox_xxx_isUnit_4E5B50(obj *nox_object_t) C.int {
	return C.int(bool2int(IsOfflineMigratingMonster_4E5B50(asObjectS(obj))))
}

//export sub_4E5B80
func sub_4E5B80(obj *nox_object_t) C.int {
	return C.int(bool2int(objectIsCoopPlayerPixieRuntime_4E5B80(asObjectS(obj))))
}

//export sub_4E6BD0
func sub_4E6BD0(obj *nox_object_t) C.int {
	return C.int(bool2int(unitWasDamagedRecently_4E6BD0(asObjectS(obj), gameFrameHook)))
}

//export nox_xxx_calcDistance_4E6C00
func nox_xxx_calcDistance_4E6C00(a, b *nox_object_t) C.double {
	return C.double(objectDistance_4E6C00(asObjectS(a), asObjectS(b)))
}

//export sub_4E6CE0
func sub_4E6CE0(a, b *C.float2) C.int {
	bp := types.Ptf(float32(b.field_0), float32(b.field_4))
	ap := types.Ptf(float32(a.field_0), float32(a.field_4))
	return C.int(pointDirection4E6CE0(ap, bp))
}

//export nox_server_testTwoPointsAndDirection_4E6E50
func nox_server_testTwoPointsAndDirection_4E6E50(a *C.float2, dir C.int, b *C.float2) C.int {
	bp := types.Ptf(float32(b.field_0), float32(b.field_4))
	ap := types.Ptf(float32(a.field_0), float32(a.field_4))
	return C.int(twoPointsAndDirection4E6E50(ap, int32(dir), bp))
}

//export sub_4E5BF0
func sub_4E5BF0(preservationMode C.int) {
	DeleteDepartingMapObjects_4E5BF0(int32(preservationMode))
}

func ToObjS(p *nox_object_t) server.Obj {
	if p == nil {
		return nil
	}
	return asObjectS(p)
}

//export nox_server_getFirstObject_4DA790
func nox_server_getFirstObject_4DA790() *nox_object_t {
	return asObjectC(GetServer().S().Objs.First())
}

//export nox_server_getFirstObjectUninited_4DA870
func nox_server_getFirstObjectUninited_4DA870() *nox_object_t {
	return asObjectC(GetServer().S().Objs.FirstPending())
}

//export nox_server_getNextObject_4DA7A0
func nox_server_getNextObject_4DA7A0(cobj *nox_object_t) *nox_object_t {
	return asObjectC(asObjectS(cobj).Next())
}

//export nox_server_getNextObjectUninited_4DA880
func nox_server_getNextObjectUninited_4DA880(cobj *nox_object_t) *nox_object_t {
	return asObjectC(asObjectS(cobj).Next())
}

//export nox_xxx_getNextUpdatable2Object_4DA850
func nox_xxx_getNextUpdatable2Object_4DA850(cobj *nox_object_t) *nox_object_t {
	return asObjectC(asObjectS(cobj).Next())
}

//export nox_xxx_unitAddToUpdatable_4DA8D0
func nox_xxx_unitAddToUpdatable_4DA8D0(cobj *nox_object_t) {
	GetServer().S().Objs.AddToUpdatable(asObjectS(cobj))
}

//export nox_xxx_unitRemoveFromUpdatable_4DA920
func nox_xxx_unitRemoveFromUpdatable_4DA920(cobj *nox_object_t) {
	GetServer().S().Objs.RemoveFromUpdatable(asObjectS(cobj))
}

//export nox_xxx_servFinalizeDelObject_4DADE0
func nox_xxx_servFinalizeDelObject_4DADE0(cobj *nox_object_t) {
	GetServer().ObjectDeleteLast(asObjectS(cobj))
}

//export nox_xxx_getFirstUpdatable2Object_4DA840
func nox_xxx_getFirstUpdatable2Object_4DA840() *nox_object_t {
	return asObjectC(GetServer().S().Objs.MissileList)
}

//export nox_xxx_unitsNewAddToList_4DAC00
func nox_xxx_unitsNewAddToList_4DAC00() {
	GetServer().ObjectsAddPending()
}

//export nox_xxx_unitClearPendingMB_4DB030
func nox_xxx_unitClearPendingMB_4DB030() {
	GetServer().S().Objs.ObjectsClearPending()
}

//export nox_xxx_getFirstUpdatableObject_4DA8A0
func nox_xxx_getFirstUpdatableObject_4DA8A0() *nox_object_t {
	return asObjectC(GetServer().S().Objs.UpdatableList)
}

//export nox_xxx_getNextUpdatableObject_4DA8B0
func nox_xxx_getNextUpdatableObject_4DA8B0(obj *nox_object_t) *nox_object_t {
	if obj == nil {
		return nil
	}
	return obj.updatable_next
}

//export sub_548600
func sub_548600(object *nox_object_t, forceX, forceY C.float) {
	asObjectS(object).ApplyExternalForce_548600(types.Pointf{X: float32(forceX), Y: float32(forceY)})
}

//export sub_5485B0_go
func sub_5485B0_go(monster, candidate *nox_object_t) C.int {
	return C.int(monsterPathTraversalContainsObject_5485B0(asObjectS(monster), asObjectS(candidate)))
}

//export nox_xxx_delayedDeleteObject_4E5CC0
func nox_xxx_delayedDeleteObject_4E5CC0(obj *nox_object_t) {
	GetServer().DelayedDelete(asObjectS(obj))
}

//export nox_xxx_unitSetOwner_4EC290
func nox_xxx_unitSetOwner_4EC290(owner, ownedObject *nox_object_t) {
	GetServer().S().ObjSetOwner(asObjectS(owner), asObjectS(ownedObject))
}

//export nox_xxx_unitClearOwner_4EC300
func nox_xxx_unitClearOwner_4EC300(obj *nox_object_t) {
	GetServer().S().ObjClearOwner(asObjectS(obj))
}

//export nox_xxx_unitTransferSlaves_4EC4B0
func nox_xxx_unitTransferSlaves_4EC4B0(obj *nox_object_t) {
	GetServer().S().ObjTransferSlaves(asObjectS(obj))
}

//export nox_xxx_netMarkMinimapObject_417190
func nox_xxx_netMarkMinimapObject_417190(playerSlot int32, object *nox_object_t, reasons uint32) {
	playerIndex := int(playerSlot)
	GetServer().S().Players.MarkMinimapObject_417190(ntype.PlayerInd(playerIndex), asObjectS(object), reasons)
}

//export nox_xxx_netUnmarkMinimapObj_417300
func nox_xxx_netUnmarkMinimapObj_417300(playerSlot int32, object *nox_object_t, reasons uint32) {
	playerIndex := int(playerSlot)
	GetServer().S().Players.UnmarkMinimapObject_417300(ntype.PlayerInd(playerIndex), asObjectS(object), reasons)
}

//export sub_417270
func sub_417270(playerInd int32) int32 {
	pl := GetServer().S().Players.ByIndRaw(ntype.PlayerInd(playerInd))
	return int32(pl.MinimapTrackCount())
}

//export nox_xxx_playerMapTracksObj_4173D0
func nox_xxx_playerMapTracksObj_4173D0(playerInd int32, obj *nox_object_t) int32 {
	pl := GetServer().S().Players.ByIndRaw(ntype.PlayerInd(playerInd))
	return int32(bool2int(pl.MinimapTracks(asObjectS(obj))))
}

//export nox_xxx_monsterMarkUpdate_4E8020
func nox_xxx_monsterMarkUpdate_4E8020(obj *nox_object_t) {
	GetServer().S().RefreshObjectFriendList_4E8020(asObjectS(obj))
}

//export sub_4E8110
func sub_4E8110(playerInd int32) *nox_object_t {
	return asObjectC(GetServer().S().RebuildPlayerFriendListState_4E8110(playerInd))
}

//export nox_xxx_unitIsHostileMimic_4E7F90
func nox_xxx_unitIsHostileMimic_4E7F90(observer, target *nox_object_t) int32 {
	return int32(bool2int(GetServer().S().IsFriendlyForSync_4E7F90(asObjectS(observer), asObjectS(target))))
}

//export nox_new_npc
func nox_new_npc(netCode int32) unsafe.Pointer {
	return GetServer().S().NPCs.Allocate_49A300(int(netCode)).C()
}

//export nox_npc_by_id
func nox_npc_by_id(netCode int32) unsafe.Pointer {
	return GetServer().S().NPCs.ByNetCode_49A340(int(netCode)).C()
}

//export nox_init_npc
func nox_init_npc(record unsafe.Pointer, netCode int32) {
	GetServer().S().NPCs.ResetRecord_49A380((*server.NPC)(record), int(netCode))
}

//export nox_npc_set_328
func nox_npc_set_328(netCode, poisonFlag int32) {
	GetServer().S().NPCs.SetPoisonFlag_49A3B0(int(netCode), int(poisonFlag))
}

func AsPoint(p unsafe.Pointer) image.Point {
	cp := (*C.nox_point)(p)
	return image.Point{
		X: int(cp.x),
		Y: int(cp.y),
	}
}

//export nox_xxx_createAt_4DAA50
func nox_xxx_createAt_4DAA50(placedObject, newOwner *nox_object_t, worldX, worldY C.float) {
	var owner server.Obj
	if newOwner != nil {
		owner = asObjectS(newOwner)
	}
	GetServer().CreateObjectAt(ToObjS(placedObject), owner, types.Pointf{X: float32(worldX), Y: float32(worldY)})
}

//export nox_xxx_objectFreeMem_4E38A0
func nox_xxx_objectFreeMem_4E38A0(object *nox_object_t) int32 {
	return int32(GetServer().S().Objs.FreeObject(asObjectS(object)))
}

//export nox_xxx_findParentChainPlayer_4EC580
func nox_xxx_findParentChainPlayer_4EC580(obj *nox_object_t) *nox_object_t {
	return asObjectC(asObjectS(obj).FindOwnerChainPlayer())
}

// GAME.EXE 004EC4F0 returns a 32-bit C int on every pointer width.
//
//export nox_xxx_unitHasThatParent_4EC4F0
func nox_xxx_unitHasThatParent_4EC4F0(obj, owner *nox_object_t) C.int {
	return C.int(bool2int(asObjectS(obj).HasOwner(asObjectS(owner))))
}

//export nox_xxx_unitIsEnemyTo_5330C0
func nox_xxx_unitIsEnemyTo_5330C0(observer, target *nox_object_t) int32 {
	return int32(bool2int(GetServer().S().IsEnemyTo(asObjectS(observer), asObjectS(target))))
}

//export nox_get_and_zero_server_objects_4DA3C0
func nox_get_and_zero_server_objects_4DA3C0() *nox_object_t {
	return asObjectC(GetServer().S().Objs.GetAndZeroObjects())
}

//export nox_set_server_objects_4DA3E0
func nox_set_server_objects_4DA3E0(list *nox_object_t) {
	GetServer().S().Objs.SetObjects(asObjectS(list))
}

//export nox_xxx_equipWeaponNPC_53A030
func nox_xxx_equipWeaponNPC_53A030(owner, item *nox_object_t) C.int {
	return C.int(npcWeaponDequipNative53A030(asObjectS(owner), asObjectS(item)))
}

//export nox_xxx_NPCEquipWeapon_53A2C0
func nox_xxx_NPCEquipWeapon_53A2C0(owner, item *nox_object_t) C.int {
	return C.int(npcWeaponEquipNative53A2C0(asObjectS(owner), asObjectS(item)))
}

//export sub_53A0F0
func sub_53A0F0(owner *nox_object_t, report, broadcast C.int) {
	dequipEquippedQuiver53A0F0(asObjectS(owner), int32(report), int32(broadcast))
}

//export sub_53A3D0
func sub_53A3D0(owner *nox_object_t) {
	dequipEquippedShields53A3D0(asObjectS(owner))
}

//export sub_57AEE0
func sub_57AEE0(spellID32 int32, owner *nox_object_t) int32 {
	spellID := int(spellID32)
	return int32(bool2int(server.SummonAllowedForSpell_57AEE0(spell.ID(spellID), asObjectS(owner))))
}

//export sub_4E71F0
func sub_4E71F0(projectile *nox_object_t) {
	ExpireSpellProjectile_4E71F0(asObjectS(projectile))
}

//export nox_bomberDead_54A150
func nox_bomberDead_54A150(bomber *nox_object_t) int32 {
	return int32(Nox_bomberDead_54A150(asObjectS(bomber)))
}

//export nox_xxx_dieGlyph_54DF30
func nox_xxx_dieGlyph_54DF30(glyph *nox_object_t) {
	glyphDieCall54DF30(asObjectS(glyph))
}

//export nox_xxx_unitSetXStatus_4E4800
func nox_xxx_unitSetXStatus_4E4800(unit *nox_object_t, statusMask uint32) {
	asObjectS(unit).SetXStatus(statusMask)
}

//export nox_xxx_unitUnsetXStatus_4E4780
func nox_xxx_unitUnsetXStatus_4E4780(unit *nox_object_t, statusMask uint32) {
	asObjectS(unit).UnsetXStatus(statusMask)
}

//export nox_xxx_playerSetState_4FA020
func nox_xxx_playerSetState_4FA020(playerUnit *nox_object_t, stateCode int32) int32 {
	nextState := int(stateCode)
	return int32(bool2int(Nox_xxx_playerSetState_4FA020(asObjectS(playerUnit), server.PlayerState(nextState))))
}

//export nox_xxx_weaponInventoryEquipFlags_415820
func nox_xxx_weaponInventoryEquipFlags_415820(obj *C.nox_cgo_const_object_t) int32 {
	return int32(int(GetServer().S().Weapons.Nox_xxx_weaponInventoryEquipFlags_415820(asObjectS(obj))))
}

//export nox_xxx_unitArmorInventoryEquipFlags_415C70
func nox_xxx_unitArmorInventoryEquipFlags_415C70(obj *C.nox_cgo_const_object_t) int32 {
	return int32(int(GetServer().S().Armor.Nox_xxx_unitArmorInventoryEquipFlags_415C70(asObjectS(obj))))
}

//export nox_xxx_objectSetArmorValue
func nox_xxx_objectSetArmorValue(cobj *nox_object_t, value C.float) {
	obj := asObjectS(cobj)
	if obj == nil {
		return
	}
	if obj.Class().Has(object.ClassPlayer) {
		if update := obj.UpdateDataPlayer(); update != nil {
			*(*float32)(unsafe.Pointer(&update.ArmorAbsorptionBits)) = float32(value)
		}
		return
	}
	if obj.Class().Has(object.ClassMonster) {
		if update := obj.UpdateDataMonster(); update != nil {
			*(*float32)(unsafe.Pointer(&update.ArmorAbsorptionBits)) = float32(value)
		}
	}
}

//export nox_xxx_unitGetStrength_4F9FD0
func nox_xxx_unitGetStrength_4F9FD0(cobj *nox_object_t) C.int {
	return C.int(asObjectS(cobj).Strength())
}

//export nox_xxx_ammoCheck_415880
func nox_xxx_ammoCheck_415880(typeIndex int32) int32 {
	return int32(int(GetServer().S().Weapons.WeaponEquipBitForTypeIndex_415880(int(typeIndex))))
}

//export sub_415D10
func sub_415D10(typeIndex int32) int32 {
	return int32(int(GetServer().S().Armor.ArmorEquipBitForTypeIndex_415D10(int(typeIndex))))
}

//export sub_415CD0
func sub_415CD0(equipBit int32) int32 {
	return int32(int(GetServer().S().Armor.ArmorTypeIndexForEquipBit_415CD0(uint32(equipBit))))
}

//export sub_415840
func sub_415840(equipBit int32) int32 {
	return int32(int(GetServer().S().Weapons.WeaponTypeIndexForEquipBit_415840(uint32(equipBit))))
}

//export sub_4159B0
func sub_4159B0(equipBit int32) *C.char {
	return internCStr(GetServer().S().Weapons.WeaponThingIDForEquipBit_4159B0(uint32(equipBit)))
}

//export sub_415E40
func sub_415E40(equipBit int32) *C.char {
	return internCStr(GetServer().S().Armor.ArmorThingIDForEquipBit_415E40(uint32(equipBit)))
}

//export sub_415B60
func sub_415B60(obj *nox_object_t) *wchar2_t {
	return internWStr(GetServer().S().Armor.ArmorDisplayName_415B60(asObjectS(obj)))
}

func DeleteTrackedMonsterSpawn_50E210(monster *server.Object) {
	outer := GetServer()
	outer.S().MonsterSpawnDelete50E210(monster, server.MonsterSpawnDeleteRuntime50E210{
		DelayedDelete: outer.DelayedDelete,
	})
}

//export nox_xxx_unitNewAddShadow_4DA9A0
func nox_xxx_unitNewAddShadow_4DA9A0(obj *nox_object_t) *C.uint32_t {
	AddObjectShadow_4DA9A0(asObjectS(obj))
	return (*C.uint32_t)(unsafe.Pointer(obj))
}

//export nox_xxx_action_4DA9F0
func nox_xxx_action_4DA9F0(obj *nox_object_t) *C.uint32_t {
	RemoveObjectShadow_4DA9F0(asObjectS(obj))
	return (*C.uint32_t)(unsafe.Pointer(obj))
}
func objectRaiseC(object *server.Object, height float32) {
	defer pinObjectForC(object)()
	C.nox_xxx_unitRaise_4E46F0(asObjectC(object), C.float(height))
}
func objectMarkAnimFrameC(obj *server.Object, frame uint32) uintptr {
	defer pinObjectForC(obj)()
	end := C.nox_xxx_servMarkObjAnimFrame_4E4880(asObjectC(obj), C.int(frame))
	return uintptr(unsafe.Pointer(end)) - uintptr(unsafe.Pointer(obj))
}
func objectSetOnOffC(obj *server.Object, enabled bool) uintptr {
	defer pinObjectForC(obj)()
	var cenabled C.int
	if enabled {
		cenabled = 1
	}
	return uintptr(C.nox_test_unitSetOnOff_resultOffset(asObjectC(obj), cenabled))
}
func objectSetBuffFlagsC(obj *server.Object, flags uint32) uintptr {
	defer pinObjectForC(obj)()
	return uintptr(C.nox_test_setUnitBuffFlags_resultOffset(asObjectC(obj), C.uint(flags)))
}
func objectSetModifierAttrsC(obj *server.Object, attrs *server.ModifierInitData, teamBase uint32) uintptr {
	return uintptr(C.nox_test_modifSetItemAttrs_result(asObjectC(obj), (*C.nox_modifier_attrs_t)(unsafe.Pointer(attrs)), C.uint32_t(teamBase)))
}
func objectSetNPCColorC(obj *server.Object, index byte, color *server.Color3) uintptr {
	defer pinObjectForC(obj)()
	return uintptr(C.nox_test_setNPCColor_resultOffset(asObjectC(obj), C.uchar(index), (*C.nox_color3_t)(unsafe.Pointer(color))))
}
func objectSetNPCItemEquipFlagsC(obj, item *server.Object, equipped int) uintptr {
	defer pinObjectForC(obj)()
	return uintptr(C.nox_test_npcSetItemEquipFlags_resultOffset(asObjectC(obj), asObjectC(item), C.int(equipped)))
}
func objectMassC(obj *server.Object) float64 {
	return float64(C.nox_xxx_objectGetMass_4E4A70(asObjectC(obj)))
}
func objectBuffsC(obj *server.Object) uint32 {
	return uint32(C.nox_xxx_objectGetBuffs_4E4A80(asObjectC(obj)))
}
func objectNetCodeC(obj *server.Object) uint32 {
	return uint32(C.nox_xxx_objectGetNetCode_4E4C00(asObjectC(obj)))
}
func objectTypeIndC(obj *server.Object) uint16 {
	return uint16(C.nox_xxx_objectGetTypeInd_4E4C10(asObjectC(obj)))
}
func objectInitDataC(obj *server.Object) unsafe.Pointer {
	return C.nox_object_getInitData_4E4C30(asObjectC(obj))
}
func objectInitDataSizeC(obj *server.Object) uint32 {
	return uint32(C.nox_xxx_objectGetInitDataSize_4E4C50(asObjectC(obj)))
}
func objectIDC(obj *server.Object) unsafe.Pointer {
	return unsafe.Pointer(C.nox_xxx_objectGetID_4E4C80(asObjectC(obj)))
}
func objectHasSyncDataC(obj *server.Object, key uint32) bool {
	return C.nox_xxx_objectHasSyncData_4E4C90(asObjectC(obj), C.uint(key)) != 0
}

func NormalizeFacingDirection_4E7680(object *server.Object) *server.Object {
	return objectNormalizeDirectionNative4E7680(object)
}

func Get_nox_objectDropAudEvent_4EE2F0() unsafe.Pointer {
	return C.nox_objectDropAudEvent_4EE2F0
}
func Nox_xxx_script_forcedialog_548CD0(obj, obj2 *server.Object) {
	C.nox_xxx_script_forcedialog_548CD0(asObjectC(obj), asObjectC(obj2))
}

//export sub_4E39F0_obj_db
func sub_4E39F0_obj_db(target *nox_object_t) *wchar2_t {
	return internWStr(GetServer().S().LocalizedObjectDisplayName_4E39F0(asObjectS(target)))
}

// Deprecated: use Server.LocalizedObjectDisplayName_4E39F0.
func Sub_4E39F0_obj_db(target *server.Object) string {
	return GetServer().S().LocalizedObjectDisplayName_4E39F0(target)
}

func Nox_xxx_monsterCanCast_534300(obj *server.Object) bool {
	return C.nox_xxx_monsterCanCast_534300(asObjectC(obj)) != 0
}

//export nox_xxx_inventoryPutImpl_4F3070
func nox_xxx_inventoryPutImpl_4F3070(obj, item *nox_object_t, report C.int) {
	inventoryPutImpl4F3070(asObjectS(obj), asObjectS(item), report != 0)
}

func inventoryPutExportCall4F3070(obj, item *server.Object, report int32) {
	C.nox_xxx_inventoryPutImpl_4F3070(asObjectC(obj), asObjectC(item), C.int32_t(report))
}

var (
	_ [C.sizeof_float2 - unsafe.Sizeof(types.Pointf{})]struct{}
	_ [unsafe.Sizeof(types.Pointf{}) - C.sizeof_float2]struct{}
)
