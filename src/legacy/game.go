package legacy

/*
#include "nox_wchar.h"
#include "cgo_const.h"
#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME1_2.h"
#include "GAME1_3.h"
#include "GAME2.h"
#include "GAME2_1.h"
#include "GAME2_2.h"
#include "GAME2_3.h"
#include "GAME3.h"
#include "GAME3_1.h"
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "gameplay_float_abi_386.h"
#include "GAME4.h"
#include "GAME4_1.h"
#include "GAME4_3.h"
#include "GAME5.h"
#include "GAME5_2.h"
#include "client__shell__noxworld.h"
#include "client__system__parsecmd.h"
#include "common__net_list.h"
#include "client__gui__guicon.h"
#include "client__gui__guisave.h"
#include "client__gui__guirank.h"
#include "client__gui__guisumn.h"
#include "client__gui__guiquit.h"
#include "client__gui__gui_ctf.h"
#include "client__gui__guitrade.h"
#include "client__gui__guiinput.h"
#include "client__shell__mainmenu.h"
#include "client__shell__selchar.h"
#include "client__shell__selcolor.h"
#include "client__drawable__drawable.h"
#include "client__gui__guimeter.h"

void sub_417160();
void sub_4D2160();
void sub_4D22B0();
void nox_console_sendSysOpPass_4409D0(wchar2_t* a1);
char* nox_xxx_getSomeMapName_4D0CF0();
int  nox_server_loadMapFile_4CF5F0(char* a1, int a2);
void  sub_500510(const char* a1);
void sub_41CAC0(char* a1, void* a2);
int nox_game_showOptions_native(void);

wchar2_t* nox_xxx_guiServerOptionsGetGametypeName_4573C0(short mode);
void nox_xxx_mapSwitchLevel_4D12E0_tileFree();
*/
import "C"
import (
	"context"
	"image"
	"math"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy/common/ccall"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/server"
)

//export nox_xxx_gameGetPlayState_4356B0
func nox_xxx_gameGetPlayState_4356B0() int32 {
	return int32(GameGetPlayState())
}

//export nox_xxx_GetEndgameDialog_578D80
func nox_xxx_GetEndgameDialog_578D80() *C.char {
	if s := Nox_xxx_GetEndgameDialog(); s != "" {
		return internCStr(s)
	}
	return nil
}

//export nox_xxx_serverHost_43B4D0
func nox_xxx_serverHost_43B4D0() {
	Nox_xxx_serverHost_43B4D0()
}

//export nox_xxx_netServerCmd_440950_empty
func nox_xxx_netServerCmd_440950_empty() {
	Nox_xxx_netServerCmd_440950(0, "")
}

//export nox_server_parseCmdText_443C80
func nox_server_parseCmdText_443C80(cstr *wchar2_t, _ int32) int32 {
	cmd := GoWString(cstr)
	if cmd == "" {
		return int32(0)
	}
	res := ExecConsoleCmd(context.Background(), cmd)
	return int32(bool2int(res))
}

//export nox_xxx_gameIsNotMultiplayer_4DB250
func nox_xxx_gameIsNotMultiplayer_4DB250() int32 {
	return activeSoloMapRestore.UseSavedMap_751F48
}

//export nox_xxx_gameSetSwitchSolo_4DB220
func nox_xxx_gameSetSwitchSolo_4DB220(pending int32) {
	activeSoloMapRestore.Pending_751F44 = pending
}

//export nox_xxx_gameIsSwitchToSolo_4DB240
func nox_xxx_gameIsSwitchToSolo_4DB240() int32 {
	return activeSoloMapRestore.Pending_751F44
}

//export nox_xxx_mapTraceRay_535250
func nox_xxx_mapTraceRay_535250(segment *C.float4, outHitPos *C.float2, outHitGrid *C.int2, traceFlags C.char) int32 {
	start := (*types.Pointf)(unsafe.Pointer(&segment.field_0))
	end := (*types.Pointf)(unsafe.Pointer(&segment.field_8))
	outPos := (*types.Pointf)(unsafe.Pointer(outHitPos))
	// A hit cell is always in bounds. A clear ray or invalid start leaves it unset.
	hitCell := image.Pt(-1, -1)
	clear := GetServer().S().MapTraceRayAt(*start, *end, outPos, &hitCell, server.MapTraceFlags(traceFlags))
	if outHitGrid != nil && hitCell.X >= 0 {
		outHitGrid.field_0, outHitGrid.field_4 = C.int(hitCell.X), C.int(hitCell.Y)
	}
	return int32(bool2int(clear))
}

//export nox_xxx_mapTraceObstacles_50B580
func nox_xxx_mapTraceObstacles_50B580(source *nox_object_t, segment *C.float4) int32 {
	if GetServer().S().MapTraceObstacles(asObjectS(source), types.Pointf{
		X: float32(segment.field_0),
		Y: float32(segment.field_4),
	}, types.Pointf{
		X: float32(segment.field_8),
		Y: float32(segment.field_C),
	}) {
		return int32(1)
	}
	return int32(0)
}

//export sub_517B70
func sub_517B70(pos *C.float2, callback unsafe.Pointer, context unsafe.Pointer) {
	if callback == nil {
		return
	}
	GetServer().S().Map.EachObjectInMapCell_517B70(*(*types.Pointf)(unsafe.Pointer(pos)), func(candidate *server.Object) {
		ccall.CallVoidPtr2(callback, candidate.CObj(), context)
	})
}

//export sub_517590
func sub_517590(x float32, y float32) int32 {
	return int32(bool2int(GetServer().S().Map.ValidIndexPos(types.Ptf(x, y))))
}

//export sub_518740
func sub_518740(pos *C.float2, linkMask uint8) *nox_waypoint_t {
	return (*nox_waypoint_t)(GetServer().S().FindNearestVisibleWaypoint_518460(*(*types.Pointf)(unsafe.Pointer(pos)), linkMask, true).C())
}

//export nox_xxx_getMissilesInCircle_518170
func nox_xxx_getMissilesInCircle_518170(center *C.float2, radius float32, callback unsafe.Pointer, contextObject *nox_object_t) {
	if callback == nil {
		return
	}
	GetServer().S().Map.EachMissileInCirclePtr518170((*types.Pointf)(unsafe.Pointer(center)), radius, func(missile *server.Object) bool {
		ccall.CallVoidPtr2(callback, missile.CObj(), unsafe.Pointer(contextObject))
		return true
	})
}

//export nox_xxx_getUnitsInRectAdv_517ED0
func nox_xxx_getUnitsInRectAdv_517ED0(rect *C.float4, callback unsafe.Pointer, context unsafe.Pointer) {
	if callback == nil {
		return
	}
	bounds := (*types.Rectf)(unsafe.Pointer(rect))
	GetServer().S().Map.VisitObjectsAndMissilesInRect_517ED0(bounds, func(candidate *server.Object) {
		ccall.CallVoidPtr2(callback, candidate.CObj(), context)
	})
}

//export nox_xxx_getUnitsInRect_517C10
func nox_xxx_getUnitsInRect_517C10(rect *C.float4, callback unsafe.Pointer, context unsafe.Pointer) {
	if callback == nil {
		return
	}
	bounds := (*types.Rectf)(unsafe.Pointer(rect))
	GetServer().S().Map.VisitObjectsInRect_517C10(bounds, func(candidate *server.Object) {
		ccall.CallVoidPtr2(callback, candidate.CObj(), context)
	})
}

//export nox_xxx_unitsGetInCircle_517F90
func nox_xxx_unitsGetInCircle_517F90(pos *C.float2, r C.float, fnc unsafe.Pointer, data unsafe.Pointer) {
	p := (*types.Pointf)(unsafe.Pointer(pos))
	GetServer().S().Map.EachObjInCirclePtr517F90(p, float32(r), func(it *server.Object) bool {
		ccall.CallVoidPtr2(fnc, it.CObj(), data)
		return true
	})
}

//export nox_xxx_gameSetWallsDamage_4E25A0
func nox_xxx_gameSetWallsDamage_4E25A0(damageWalls int32) {
	Nox_xxx_gameSetWallsDamage_4E25A0(int(damageWalls))
}

//export nox_xxx_mapDamageUnitsAroundBits_4E25B0
func nox_xxx_mapDamageUnitsAroundBits_4E25B0(center *C.float, outerBits, innerBits C.uint32_t, damage, typ int32, source, excluded *nox_object_t) {
	outer := math.Float32frombits(uint32(outerBits))
	inner := math.Float32frombits(uint32(innerBits))
	mapDamageUnitsAround4E25B0((*types.Pointf)(unsafe.Pointer(center)), outer, inner, damage, object.DamageType(typ), asObjectS(source), asObjectS(excluded))
}

func mapDamageUnitsAround4E25B0(center *types.Pointf, outer, inner float32, damage int32, typ object.DamageType, source, excluded *server.Object) {
	s := GetServer()
	if native, ok := s.(interface {
		MapDamageUnitsAroundNative4E25B0(*types.Pointf, float32, float32, int32, object.DamageType, *server.Object, *server.Object)
	}); ok {
		native.MapDamageUnitsAroundNative4E25B0(center, outer, inner, damage, typ, source, excluded)
		return
	}
	// Existing value-only service implementations retain their interface.
	var exclusion server.Obj
	if excluded != nil {
		exclusion = excluded
	}
	s.Nox_xxx_mapDamageUnitsAround(*center, outer, inner, int(damage), typ, source, exclusion, GetDoDamageWalls())
}

//export nox_game_addStateCode_43BDD0
func nox_game_addStateCode_43BDD0(code_cgo int32) {
	code := int(code_cgo)
	GetClient().GameAddStateCode(gui.StateID(code))
}

//export nox_game_getStateCode_43BE10
func nox_game_getStateCode_43BE10() int32 {
	return int32(int(GetClient().GameGetStateCode()))
}

//export nox_game_decStateInd_43BDC0
func nox_game_decStateInd_43BDC0() {
	GetClient().GamePopState()
}

//export nox_game_switchStates_43C0A0
func nox_game_switchStates_43C0A0() int32 { return showCurrentMenuState_43C0A0() }

//export sub_4537F0
func sub_4537F0() {
	GetServer().S().EnableAllEquipmentTypes_4537F0()
}

//export sub_41CC00
func sub_41CC00(savePath *C.char) {
	SendServerPlayerSave_41CC00(GoString(savePath))
}

//export nox_xxx_playerSendMOTD_4DD140
func nox_xxx_playerSendMOTD_4DD140(playerIndex32 int32) {
	playerIndex := int(playerIndex32)
	SendMOTDToPlayer_4DD140(ntype.PlayerInd(playerIndex))
}

//export nox_xxx_unitCanInteractWith_5370E0
func nox_xxx_unitCanInteractWith_5370E0(observer, target *nox_object_t, visibilityFlags int32) int32 {
	return int32(bool2int(GetServer().S().CanInteract(asObjectS(observer), asObjectS(target), int(visibilityFlags))))
}

//export nox_xxx_unitCanSee_536FB0
func nox_xxx_unitCanSee_536FB0(observer, target *nox_object_t, visibilityFlags int32) int32 {
	return int32(bool2int(GetServer().S().CanSee(asObjectS(observer), asObjectS(target), int(visibilityFlags))))
}

//export nox_xxx_mapCheck_537110
func nox_xxx_mapCheck_537110(observer, target *nox_object_t) int32 {
	return int32(bool2int(GetServer().S().MapTraceVision(asObjectS(observer), asObjectS(target))))
}

//export sub_497180
func sub_497180(firstSegment, secondSegment *C.float4, outIntersection *C.float2) int32 {
	intersection, ok := server.IntersectLines(*(*types.Rectf)(unsafe.Pointer(firstSegment)), *(*types.Rectf)(unsafe.Pointer(secondSegment)))
	if !ok {
		return 0
	}
	out := (*types.Pointf)(unsafe.Pointer(outIntersection))
	*out = intersection
	return 1
}

//export sub_427980
func sub_427980(segment, edge *C.float4) int32 {
	return int32(bool2int(server.TraceIntersectsEdge_427980(*(*types.Rectf)(unsafe.Pointer(segment)), *(*types.Rectf)(unsafe.Pointer(edge)))))
}

//export nox_client_getChatMap_49FF40
func nox_client_getChatMap_49FF40(cursorPosition *C.short) *C.char {
	return internCStr(Nox_client_getChatMap_49FF40())
}

//export nox_xxx_mapSwitchLevel_4D12E0
func nox_xxx_mapSwitchLevel_4D12E0(preservationMode int32) {
	ResetServerMapState_4D12E0(preservationMode)
}

func Nox_xxx_mapFindPlayerStart_4F7AB0(player *server.Object) types.Pointf {
	return GetServer().S().MapFindPlayerStart4F7AB0(player)
}

func ShowCurrentMenuStateCallback_43C0A0() unsafe.Pointer {
	return C.nox_game_switchStates_43C0A0
}
func Get_nox_game_showOptions_4AA6B0() unsafe.Pointer {
	return C.nox_game_showOptions_native
}

//export nox_game_showOptions_native
func nox_game_showOptions_native() int32 { return showOptionsAnimation() }
func ShowMainMenuCallback_4A1C00() unsafe.Pointer {
	return C.nox_game_showMainMenu_4A1C00
}

func CancelSpellGesturesInRange_4FE680(source *server.Object, radius float32) {
	C.nox_xxx_spell_4FE680(asObjectC(source), C.float(radius))
}
