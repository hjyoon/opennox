package legacy

/*
#include "defs.h"
#include "cgo_const.h"
#include "common__net_list.h"
#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME2_3.h"
#include "GAME3.h"
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4_2.h"
#include "GAME5.h"
#include "GAME5_2.h"
#include "client__gui__chathelp.h"
#include "client_ui_words.h"
#include "noxstring_format_abi.h"
unsigned int nox_client_getServerAddr_43B300();
void nox_xxx_playerInitColors_461460(nox_playerInfo* pl);
int nox_client_getServerPort_43B320();
int sub_457140(int a1, wchar2_t* a2);
int sub_43AF90(int a1);
int sub_456DF0(int a1);
void sub_455950(wchar2_t* a1);
int sub_455920(wchar2_t* a1);
int sub_43C650();
int sub_467CA0();
int* nox_xxx_guiServerOptionsHide_4597E0(int a1);
void* nox_xxx_spriteGetMB_476F80();
int nox_xxx_netOnPacketRecvCli_48EA70(int a1, unsigned char* data, int sz);

nox_drawable* nox_xxx_netSpriteByCodeDynamic_45A6F0(int a1);

int nox_xxx_netPlayerObjSend_518C30(nox_object_t* a1, nox_object_t* a2, int a3, signed int a4);
*/
import "C"
import (
	"net/netip"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

//export nox_xxx_networkLog_print
func nox_xxx_networkLog_print(cstr *C.char) {
	NetworkLogPrint(GoString(cstr))
}

//export nox_network_log_vprintf_413D30
func nox_network_log_vprintf_413D30(format *C.nox_format_byte, args *C.nox_format_args) {
	var text [512]byte
	legacyFormat(&text[0], uintptr(len(text)-1), (*byte)(unsafe.Pointer(format)), args)
	NetworkLogPrint(alloc.GoStringS(text[:]))
}

//export nox_client_setServerConnectAddr_435720
func nox_client_setServerConnectAddr_435720(addr *C.char) {
	ClientSetServerHost(GoString(addr))
}

//export nox_client_joinGame_438A90
func nox_client_joinGame_438A90() int32 { return int32(Nox_client_joinGame_438A90()) }

//export sub_5550D0
func sub_5550D0(addr_cgo int32, port C.uint16_t, cdata *C.char) int32 {
	addr := int(addr_cgo)
	buf := unsafe.Slice((*byte)(unsafe.Pointer(cdata)), 22)
	n, err := SendLegacyServerPassword_5550D0(netip.AddrPortFrom(int2ip(uint32(addr)), uint16(port)), buf)
	return int32(convSendToServerErr(n, err))
}

//export sub_5545A0
func sub_5545A0() C.short { return C.short(GetServer().S().GameListenerPort_5545A0()) }

//export sub_554230
func sub_554230() *C.char { return internCStr(GetServer().S().GameListenerAddressText_554230()) }

//export nox_xxx_netStatsMultiplier_4D9C20
func nox_xxx_netStatsMultiplier_4D9C20(unit *nox_object_t) int32 {
	return int32(Nox_xxx_netStatsMultiplier_4D9C20(asObjectS(unit)))
}

//export sub_554240
func sub_554240(playerIndex32 int32) int32 {
	playerIndex := int(playerIndex32)
	return int32(PlayerLatency_554240(ntype.PlayerInd(playerIndex)))
}

//export nox_xxx_net_getIP_554200
func nox_xxx_net_getIP_554200(index int32) uint32 { return connectionIPWord554200(uint32(index)) }

//export nox_xxx_netOnPacketRecvCli_48EA70
func nox_xxx_netOnPacketRecvCli_48EA70(playerIndex32 int32, packet *byte, size32 int32) int32 {
	playerIndex := int(playerIndex32)
	size := int(size32)
	return int32(ReceiveClientDatagram_48EA70(ntype.PlayerInd(playerIndex), unsafe.Slice(packet, size)))
}

//export sub_43C6E0
func sub_43C6E0() int32 { return int32(ClientConnectionResponsive_43C6E0()) }

//export sub_43CF40
func sub_43CF40() { FinishClientTimestampResync_43CF40() }

//export sub_43CF70
func sub_43CF70() { RequestClientTimestampResync_43CF70() }

//export nox_xxx_netInformTextMsg_4DA0F0
func nox_xxx_netInformTextMsg_4DA0F0(recipient, subtype C.int, payloadValue *C.int) C.int {
	var value int
	switch subtype {
	case server.InformSpellResult, server.InformSpellCastSuccess, server.InformAbilityResult, server.InformObservationMode,
		server.InformPlayerCondition, server.InformWrongTeam, server.InformSecretFound, server.InformQuestStage:
		value = int(*payloadValue)
	case server.InformClassChanged:
	default:
		return subtype
	}
	return C.int(bool2int(GetServer().S().NetInformTextMsg(ntype.PlayerInd(recipient), byte(subtype), value)))
}

//export nox_xxx_netInformTextMsg2_4DA180
func nox_xxx_netInformTextMsg2_4DA180(subtype C.int, payload *C.uint8_t) C.intptr_t {
	return C.intptr_t(broadcastInformPayload_4DA180(int32(subtype), (*byte)(unsafe.Pointer(payload))))
}

//export nox_xxx_netPriMsgToPlayer_4DA2C0
func nox_xxx_netPriMsgToPlayer_4DA2C0(recipient *C.nox_object_t, text *C.nox_cgo_const_char, formatAsSign C.char) {
	unit := asObjectS(recipient)
	if unit == nil || text == nil || !unit.Class().Has(object.ClassPlayer) {
		return
	}
	GetServer().S().NetPriMsgToPlayer(unit, strman.ID(GoStringP(unsafe.Pointer(text))), byte(formatAsSign))
}

//export nox_xxx_netPrintLineToAll_4DA390
func nox_xxx_netPrintLineToAll_4DA390(text *C.nox_cgo_const_char) C.int {
	GetServer().S().NetPrintLineToAll(strman.ID(GoStringP(unsafe.Pointer(text))))
	return 0
}

func convSendToServerErr(n int, err error) int {
	if err == client.ErrLobbyNoSocket {
		return -17
	} else if err != nil {
		return -1
	}
	return n
}

//export nox_xxx_netOnPacketRecvCli_48EA70_switch
func nox_xxx_netOnPacketRecvCli_48EA70_switch(player, op C.int, data *C.uchar, size C.int) C.int {
	if op < 0 || op > 255 || data == nil || size < 0 {
		return -1
	}
	packet := unsafe.Slice((*byte)(unsafe.Pointer(data)), int(size))
	return C.int(Nox_xxx_netOnPacketRecvCli_48EA70_switch(ntype.PlayerInd(player), netmsg.Op(op), packet))
}

//export sub_4DDE10
func sub_4DDE10(recipient C.int, inventoryOwner *nox_playerInfo) {
	ReportJoinInventoryAppearances_4DDE10(int(recipient), asPlayerS(inventoryOwner))
}

//export nox_xxx_newPlayerSendAllPlayers_4DE300
func nox_xxx_newPlayerSendAllPlayers_4DE300(recipient C.int) *C.char {
	sendExistingPlayerRoster_4DE300(int32(recipient))
	return nil
}

//export nox_xxx_netGauntlet_4D9E70
func nox_xxx_netGauntlet_4D9E70(recipient C.int) C.int {
	return C.int(resetHiddenQuestRankMode_4D9E70(int(recipient)))
}

//export nox_xxx_servMinimapRevealFlag_4DE380
func nox_xxx_servMinimapRevealFlag_4DE380(recipient C.int) C.int {
	revealJoinMinimapObjectives_4DE380(int32(recipient))
	return 0
}

func Nox_xxx_netPlayerObjSend_518C30(recipient, unit *server.Object, useStream, reportHealth int) int {
	return int(C.nox_xxx_netPlayerObjSend_518C30(asObjectC(recipient), asObjectC(unit), C.int(useStream), C.int(reportHealth)))
}

//export nox_xxx_gameServerReadyMB_4DD180
func nox_xxx_gameServerReadyMB_4DD180(playerIndex C.int) C.int {
	return C.int(FinishPlayerMapLoad_4DD180(int32(playerIndex)))
}

func Nox_xxx_netOnPacketRecvServ_51BAD0_net_sdecode_switch(_ ntype.PlayerInd, data []byte, player *server.Player, unit *server.Object, update unsafe.Pointer) int {
	return networkServerDecode51BAD0(data, player, unit, (*server.PlayerUpdateData)(update))
}

//export sub_43AF90
func sub_43AF90(state C.int) C.int {
	SetClientJoinState_43AF90(int(state))
	return state
}
