package legacy

/*
#include "GAME1.h"
#include "cgo_const.h"
#include "GAME1_2.h"
#include "GAME1_1.h"
#include "GAME1_3.h"
#include "GAME2.h"
#include "GAME2_1.h"
#include "GAME2_2.h"
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4.h"
#include "GAME4_1.h"
#include "GAME5.h"
#include "GAME5_2.h"
#include "client__gui__guiquit.h"
#include "common__system__team.h"
#include "server__system__server.h"
#include "server__script__script.h"
#include "server__script__activator.h"
#include "common__magic__speltree.h"
#include "common__net_list.h"
#include "common__crypt.h"
#include "common__log.h"



void nox_xxx_netlist_4DEB50();
void nox_xxx_updateUnits_51B100();
void sub_4E4170();
unsigned int sub_50D890();
void nox_xxx_gameTick_4D2580_server_D();
int nox_xxx_netUpdateObjectSpecial_527E50(nox_object_t* a1p, nox_object_t* a2p);
void sub_4139C0();
int sub_4DCF20();
nox_object_t* sub_537700();

void nox_xxx_updateUnits_51B100_D();
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/server"
)

//export nox_getHostPlayerUnit
func nox_getHostPlayerUnit() *nox_object_t {
	return asObjectC(GetServer().S().Players.HostUnit())
}

//export nox_xxx_servStartCountdown_40A2A0
func nox_xxx_servStartCountdown_40A2A0(seconds int32, noticeKey *C.nox_cgo_const_char) {
	GetServer().StartMatchCountdownOverride_40A2A0(int(seconds), strman.ID(GoString(noticeKey)))
}

//export sub_40A040_settings
func sub_40A040_settings(modeFlags C.short, minutes C.uchar) {
	GetServer().SetGameModeTimeLimitMinutes_40A040(int(modeFlags), int(minutes))
}

//export nox_server_SetLastObjectScriptID
func nox_server_SetLastObjectScriptID(id C.uint) {
	GetServer().S().Objs.SetLastObjectScriptID(server.ObjectScriptID(id))
}

//export nox_server_LastObjectScriptID
func nox_server_LastObjectScriptID() C.uint {
	return C.uint(GetServer().S().Objs.LastObjectScriptID())
}

//export nox_server_NextObjectScriptID
func nox_server_NextObjectScriptID() C.uint {
	return C.uint(GetServer().S().Objs.NextObjectScriptID())
}

//export nox_xxx_servGetPort_40A430
func nox_xxx_servGetPort_40A430() int32 {
	return int32(GetServer().ServerPort())
}

//export sub_40A300
func sub_40A300() int32 {
	return int32(bool2int(GetServer().MatchCountdownOverrideActive_40A300()))
}

//export nox_xxx_mapLoad_4D2450
func nox_xxx_mapLoad_4D2450(mapPath *C.char) {
	GetServer().SwitchMap(GoString(mapPath))
}

//export nox_mapToGameFlags_4CFF50
func nox_mapToGameFlags_4CFF50(mapTypeFlags int32) int32 {
	return int32(int(Nox_mapToGameFlags(int(mapTypeFlags))))
}

//export sub_40A1A0
func sub_40A1A0() int32 {
	return int32(MatchTimerExpired_40A1A0())
}

//export gameFPS
func gameFPS() uint32 { return gameFPSHook() }

//export gameFrame
func gameFrame() uint32 { return gameFrameHook() }
func Nox_xxx_netReportUnitHeight_4D9020(recipient ntype.PlayerInd, subject *server.Object) {
	C.nox_xxx_netReportUnitHeight_4D9020(C.int(recipient), asObjectC(subject))
}

func Nox_xxx_netSendObjects2Plr_519410(recipient, subject *server.Object) byte {
	return byte(C.nox_xxx_netSendObjects2Plr_519410(asObjectC(recipient), asObjectC(subject)))
}
func Nox_xxx_playerMapTracksObj_4173D0(playerIndex int, subject *server.Object) int {
	return int(C.nox_xxx_playerMapTracksObj_4173D0(C.int(playerIndex), asObjectC(subject)))
}
func TrackedObjectRefreshDue_519710(updateData unsafe.Pointer) int {
	return int(C.sub_519710(updateData))
}

func TickMonsterSpawnRegistry_50D890() {
	C.sub_50D890()
}
func BroadcastSecretWallClosed_4DF120(wall unsafe.Pointer) {
	C.sub_4DF120((*C.nox_map_wall_504290)(wall))
}
func BroadcastSecretWallOpened_4DF180(wall unsafe.Pointer) {
	C.sub_4DF180((*C.nox_map_wall_504290)(wall))
}
func Nox_xxx_netUpdateObjectSpecial_527E50(recipient, subject *server.Object) {
	C.nox_xxx_netUpdateObjectSpecial_527E50(asObjectC(recipient), asObjectC(subject))
}
func Nox_xxx_allocMonsterRelatedArrays_50D780() int {
	return int(C.nox_xxx_allocMonsterRelatedArrays_50D780())
}
func FreeMonsterSpawnRegistry_50D820() {
	C.sub_50D820()
}

func Nox_xxx_mapInfoSetCapflag_417EA0() int {
	return int(C.nox_xxx_mapInfoSetCapflag_417EA0())
}
func Nox_xxx_mapInfoSetFlagball_417F30() int {
	return int(C.nox_xxx_mapInfoSetFlagball_417F30())
}
func Nox_xxx_mapInfoSetKotr_4180D0() int {
	return int(C.nox_xxx_mapInfoSetKotr_4180D0())
}

func ResetMonsterSpawnRegistry_50D7E0() {
	C.sub_50D7E0()
}

const tileDefNativeSize = 60 + (cgoABIPointerSize - 4)

var _ = [1]struct{}{}[tileDefNativeSize-unsafe.Sizeof(server.TileDef{})]
