package legacy

/*
#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME1_2.h"
#include "GAME2.h"
#include "GAME2_1.h"
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4.h"
#include "GAME4_1.h"
#include "common__net_list.h"
#include "defs.h"
typedef const nox_object_t nox_player_const_object_t;
void nox_xxx_WideScreenDo_515240(bool enable);
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/spell"

	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

var (
	Nox_xxx_playerDisconnByPlrID_4DEB00  func(id ntype.PlayerInd)
	Nox_xxx_playerCallDisconnect_4DEAB0  func(ind ntype.PlayerInd, v int8)
	Nox_xxx_playerCameraUnlock_4E6040    func(cplayer *server.Object)
	Nox_xxx_playerCameraFollow_4E6060    func(cplayer, cunit *server.Object)
	Nox_xxx_playerGetPossess_4DDF30      func(cplayer *server.Object) *server.Object
	Nox_xxx_playerGoObserver_4E6860      func(pl *server.Player, a2 int, a3 int) int
	Nox_xxx_playerLeaveObserver_0_4E6AA0 func(pl *server.Player)
	Nox_xxx_playerObserveClear_4DDEF0    func(cplayer *server.Object)
	Nox_xxx_playerObserveMonster_4DDE80  func(cplayer, cunit *server.Object)
)

var clientPlayerNetCode uint32

type nox_playerInfo = C.nox_playerInfo

func asPlayerS(p *nox_playerInfo) *server.Player {
	return (*server.Player)(unsafe.Pointer(p))
}

//export nox_xxx_netNeedTimestampStatus_4174F0
func nox_xxx_netNeedTimestampStatus_4174F0(player *nox_playerInfo, mask C.int) C.int {
	return C.int(GetServer().S().NeedPlayerStatus4174F0(asPlayerS(player), uint32(mask)))
}

type playerRemoveSpawnedStuffHooks struct {
	firstObject   func() *server.Object
	glyphTypeInd  func() int
	monitored     func(owner, unit *server.Object) bool
	pointFx       func(unit *server.Object)
	typeAllowed   func(typeInd int) bool
	delayedDelete func(unit *server.Object)
}

func defaultPlayerRemoveSpawnedStuffHooks() playerRemoveSpawnedStuffHooks {
	s := GetServer()
	return playerRemoveSpawnedStuffHooks{
		firstObject:  s.S().Objs.First,
		glyphTypeInd: s.S().Types.GlyphID,
		monitored:    server.Nox_xxx_creatureIsMonitored_500CC0,
		pointFx: func(unit *server.Object) {
			s.S().Nox_xxx_netSendPointFx_522FF0(netmsg.MSG_FX_BLUE_SPARKS, unit.Pos())
		},
		typeAllowed:   Sub_4E3B80,
		delayedDelete: s.DelayedDelete,
	}
}

func playerRemoveWizardSpawnedStuff_4E5F40(owner *server.Object, hooks playerRemoveSpawnedStuffHooks) {
	glyphTypeInd := hooks.glyphTypeInd()
	for unit := hooks.firstObject(); unit != nil; unit = unit.Next() {
		if unit.HasOwner(owner) && int(unit.TypeInd) == glyphTypeInd && !unit.Flags().Has(object.FlagDestroyed) {
			hooks.pointFx(unit)
			hooks.delayedDelete(unit)
		}
	}
}

func playerRemoveConjurerSpawnedStuff_4E5FC0(owner *server.Object, hooks playerRemoveSpawnedStuffHooks) {
	for unit := owner.FirstOwned516(); unit != nil; {
		nextUnit := unit.NextOwned512()
		if hooks.monitored(owner, unit) {
			for item := unit.FirstItem(); item != nil; {
				nextItem := item.NextItem()
				hooks.delayedDelete(item)
				item = nextItem
			}
			hooks.pointFx(unit)
			hooks.delayedDelete(unit)
		}
		unit = nextUnit
	}
}

func playerRemoveSpawnedStuff_4E5AD0(owner *server.Object, hooks playerRemoveSpawnedStuffHooks) {
	if owner.Class().Has(object.ClassPlayer) {
		switch owner.ControllingPlayer().PlayerClass() {
		case player.Wizard:
			playerRemoveWizardSpawnedStuff_4E5F40(owner, hooks)
		case player.Conjurer:
			playerRemoveConjurerSpawnedStuff_4E5FC0(owner, hooks)
		}
	}
	for unit := owner.FirstOwned516(); unit != nil; {
		nextUnit := unit.NextOwned512()
		if unit.Class().Has(object.ClassMissile) || !hooks.typeAllowed(int(unit.TypeInd)) {
			hooks.delayedDelete(unit)
		}
		unit = nextUnit
	}
}

//export nox_xxx_playerRemoveSpawnedStuff_4E5AD0
func nox_xxx_playerRemoveSpawnedStuff_4E5AD0(owner *nox_object_t) {
	playerRemoveSpawnedStuff_4E5AD0(asObjectS(owner), defaultPlayerRemoveSpawnedStuffHooks())
}

//export sub_4E5F40
func sub_4E5F40(owner *nox_object_t) C.int {
	playerRemoveWizardSpawnedStuff_4E5F40(asObjectS(owner), defaultPlayerRemoveSpawnedStuffHooks())
	return 0
}

//export sub_4E5FC0
func sub_4E5FC0(owner *nox_object_t) {
	playerRemoveConjurerSpawnedStuff_4E5FC0(asObjectS(owner), defaultPlayerRemoveSpawnedStuffHooks())
}

func AsPlayerP(p unsafe.Pointer) *server.Player {
	return (*server.Player)(p)
}

var _ = [1]struct{}{}[16-unsafe.Sizeof(server.ClassStats{})]

//export get_nox_xxx_warriorMaxHealth_587000_312784
func get_nox_xxx_warriorMaxHealth_587000_312784() C.float {
	return C.float(GetServer().S().Players.Mult.Warrior.Health)
}

//export get_nox_xxx_wizardMaxHealth_587000_312816
func get_nox_xxx_wizardMaxHealth_587000_312816() C.float {
	return C.float(GetServer().S().Players.Mult.Wizard.Health)
}

//export get_nox_xxx_conjurerMaxHealth_587000_312800
func get_nox_xxx_conjurerMaxHealth_587000_312800() C.float {
	return C.float(GetServer().S().Players.Mult.Conjurer.Health)
}

//export get_nox_xxx_warriorMaxMana_587000_312788
func get_nox_xxx_warriorMaxMana_587000_312788() C.float {
	return C.float(GetServer().S().Players.Mult.Warrior.Mana)
}

//export get_nox_xxx_wizardMaximumMana_587000_312820
func get_nox_xxx_wizardMaximumMana_587000_312820() C.float {
	return C.float(GetServer().S().Players.Mult.Wizard.Mana)
}

//export get_nox_xxx_conjurerMaxMana_587000_312804
func get_nox_xxx_conjurerMaxMana_587000_312804() C.float {
	return C.float(GetServer().S().Players.Mult.Conjurer.Mana)
}

//export sub_57B350
func sub_57B350() C.float4 {
	return *(*C.float4)(unsafe.Pointer(GetServer().S().Players.BaseStats()))
}

//export nox_xxx_plrGetMaxVarsPtr_57B360
func nox_xxx_plrGetMaxVarsPtr_57B360(cl_cgo int32) C.float4 {
	cl := int(cl_cgo)
	return *(*C.float4)(unsafe.Pointer(GetServer().S().Players.ClassStats(player.Class(cl))))
}

//export nox_xxx_playerSpell_4FB2A0_magic_plyrspel
func nox_xxx_playerSpell_4FB2A0_magic_plyrspel(up *nox_object_t) {
	GetServer().PlayerSpell(asObjectS(up))
}

//export nox_xxx_updateSpellRelated_424830
func nox_xxx_updateSpellRelated_424830(p unsafe.Pointer, ph_cgo int32) unsafe.Pointer {
	ph := int(ph_cgo)
	return ((*server.PhonemeLeaf)(p)).Next(spell.Phoneme(ph)).C()
}

//export nox_common_playerInfoGetFirst_416EA0
func nox_common_playerInfoGetFirst_416EA0() *nox_playerInfo {
	return (*nox_playerInfo)(GetServer().S().Players.First().C())
}

//export nox_common_playerInfoGetNext_416EE0
func nox_common_playerInfoGetNext_416EE0(it *nox_playerInfo) *nox_playerInfo {
	return (*nox_playerInfo)(GetServer().S().Players.Next(asPlayerS(it)).C())
}

//export nox_xxx_getFirstPlayerUnit_4DA7C0
func nox_xxx_getFirstPlayerUnit_4DA7C0() *nox_object_t {
	return asObjectC(GetServer().S().Players.FirstUnit())
}

//export nox_xxx_getNextPlayerUnit_4DA7F0
func nox_xxx_getNextPlayerUnit_4DA7F0(obj *C.nox_player_const_object_t) *nox_object_t {
	unit := asObjectS((*nox_object_t)(unsafe.Pointer(obj)))
	if unit == nil || !unit.ObjClass.Has(object.ClassPlayer) {
		return nil
	}
	return asObjectC(GetServer().S().NextPlayerUnit4DA7F0(unit))
}

//export nox_common_playerInfoCount_416F40
func nox_common_playerInfoCount_416F40() int32 {
	return int32(GetServer().S().Players.Count())
}

//export nox_common_playerInfoGetByID_417040
func nox_common_playerInfoGetByID_417040(id_cgo int32) *nox_playerInfo {
	players := &GetServer().S().Players
	for i := 0; ; i++ {
		p := players.ByIndRaw(ntype.PlayerInd(i))
		if p == nil {
			return nil
		}
		if p.IsActive() && p.NetCodeVal == uint32(id_cgo) {
			p.PlayerInd = byte(i)
			return (*nox_playerInfo)(p.C())
		}
	}
}

//export nox_common_playerInfoFromNum_417090
func nox_common_playerInfoFromNum_417090(ind_cgo int32) *nox_playerInfo {
	ind := int(ind_cgo)
	return (*nox_playerInfo)(GetServer().S().Players.ByInd(ntype.PlayerInd(ind)).C())
}

//export nox_common_playerInfoFromNumRaw
func nox_common_playerInfoFromNumRaw(ind_cgo int32) *nox_playerInfo {
	ind := int(ind_cgo)
	return (*nox_playerInfo)(GetServer().S().Players.ByIndRaw(ntype.PlayerInd(ind)).C())
}

//export nox_xxx_playerDisconnByPlrID_4DEB00
func nox_xxx_playerDisconnByPlrID_4DEB00(id_cgo int32) {
	id := int(id_cgo)
	Nox_xxx_playerDisconnByPlrID_4DEB00(ntype.PlayerInd(id))
}

//export nox_xxx_playerCallDisconnect_4DEAB0
func nox_xxx_playerCallDisconnect_4DEAB0(ind_cgo int32, v C.char) *C.char {
	ind := int(ind_cgo)
	Nox_xxx_playerCallDisconnect_4DEAB0(ntype.PlayerInd(ind), int8(v))
	return nil
}

//export nox_xxx_playerCameraUnlock_4E6040
func nox_xxx_playerCameraUnlock_4E6040(cplayer *nox_object_t) {
	Nox_xxx_playerCameraUnlock_4E6040(asObjectS(cplayer))
}

//export nox_xxx_playerCameraFollow_4E6060
func nox_xxx_playerCameraFollow_4E6060(cplayer, cunit *nox_object_t) {
	Nox_xxx_playerCameraFollow_4E6060(asObjectS(cplayer), asObjectS(cunit))
}

//export nox_xxx_playerGetPossess_4DDF30
func nox_xxx_playerGetPossess_4DDF30(cplayer *nox_object_t) *nox_object_t {
	return asObjectC(Nox_xxx_playerGetPossess_4DDF30(asObjectS(cplayer)))
}

//export nox_xxx_playerGoObserver_4E6860
func nox_xxx_playerGoObserver_4E6860(pl *nox_playerInfo, a2_cgo int32, a3_cgo int32) int32 {
	a2 := int(a2_cgo)
	a3 := int(a3_cgo)
	return int32(Nox_xxx_playerGoObserver_4E6860(asPlayerS(pl), a2, a3))
}

//export nox_xxx_playerLeaveObserver_0_4E6AA0
func nox_xxx_playerLeaveObserver_0_4E6AA0(pl *nox_playerInfo) {
	Nox_xxx_playerLeaveObserver_0_4E6AA0(asPlayerS(pl))
}

//export nox_xxx_playerObserveClear_4DDEF0
func nox_xxx_playerObserveClear_4DDEF0(cplayer *nox_object_t) {
	Nox_xxx_playerObserveClear_4DDEF0(asObjectS(cplayer))
}

//export nox_xxx_playerObserveMonster_4DDE80
func nox_xxx_playerObserveMonster_4DDE80(cplayer, cunit *nox_object_t) {
	Nox_xxx_playerObserveMonster_4DDE80(asObjectS(cplayer), asObjectS(cunit))
}
func Nox_xxx_scavengerTreasureMax_4D1600() uint32 {
	return uint32(nox_xxx_scavengerTreasureMax_4D1600())
}

func Nox_xxx_netMsgFadeBeginPlayer(ind int, dir int, a3 int) {
	nox_xxx_netMsgFadeBeginPlayer(C.int(ind), C.int(dir), C.int(a3))
}

func PrintToPlayers(text string) {
	cstr, free := CWString(text)
	defer free()
	broadcastFormattedText(0, cstr, formatArguments{})
}

func ClientPlayerNetCode() int {
	return int(clientPlayerNetCode)
}

func ClientSetPlayerNetCode(id int) {
	clientPlayerNetCode = uint32(id)
}

//export nox_client_player_net_code
func nox_client_player_net_code() C.uint32_t {
	return C.uint32_t(clientPlayerNetCode)
}

func Nox_xxx_playerForceDisconnect_4DE7C0(ind ntype.PlayerInd) {
	nox_xxx_playerForceDisconnect_4DE7C0(C.int(ind))
}

func Get_nox_xxx_updatePlayerMonsterBot_4FAB20() unsafe.Pointer {
	return unsafe.Pointer(C.nox_xxx_updatePlayerMonsterBot_4FAB20)
}

func Nox_xxx_netNeedTimestampStatus_4174F0(pl *server.Player, v int) {
	GetServer().S().NeedPlayerStatus4174F0(pl, uint32(v))
}

func Sub_40A1F0(v int) {
	C.sub_40A1F0(C.int(v))
}

func Nox_game_sendQuestStage_4D6960(v ntype.PlayerInd) {
	nox_game_sendQuestStage_4D6960(C.int(v))
}

func Nox_xxx_playerForceSendLessons_416E50(v int) {
	C.nox_xxx_playerForceSendLessons_416E50(C.int(v))
}

func Get_nox_xxx_updatePlayerObserver_4E62F0() unsafe.Pointer {
	return C.nox_xxx_updatePlayerObserver_4E62F0
}

func Nox_xxx_playerRemoveSpawnedStuff_4E5AD0(u *server.Object) {
	playerRemoveSpawnedStuff_4E5AD0(u, defaultPlayerRemoveSpawnedStuffHooks())
}

func Get_nox_xxx_updatePlayer_4F8100() unsafe.Pointer {
	return C.nox_xxx_updatePlayer_4F8100
}

func Nox_xxx_playerUnsetStatus_417530(p *server.Player, a2 int) {
	C.nox_xxx_playerUnsetStatus_417530((*nox_playerInfo)(p.C()), C.int(a2))
}

func Nox_xxx_playerResetImportantCtr_4E4F40(v ntype.PlayerInd) int {
	return int(C.nox_xxx_playerResetImportantCtr_4E4F40(C.int(v)))
}

func Get_dword_5d4594_1046492() unsafe.Pointer {
	return unsafe.Pointer(serverSharedWindows.options)
}

//export nox_xxx_playerInitColors_461460
func nox_xxx_playerInitColors_461460(pl *nox_playerInfo) {
	asPlayerS(pl).InitColors()
}

func Nox_xxx_playerInitColors_461460(pl *server.Player) {
	pl.InitColors()
}

func Sub_425B30(a1 unsafe.Pointer, a2 ntype.PlayerInd) {
	C.sub_425B30(a1, C.int(a2))
}

func Sub_425A70(a1 int) unsafe.Pointer {
	return unsafe.Pointer(C.sub_425A70(C.int(a1)))
}

func Sub_425AD0(a1 int, a2 *uint16) unsafe.Pointer {
	return unsafe.Pointer(C.sub_425AD0(C.int(a1), (*C.ushort)(unsafe.Pointer(a2))))
}

func Sub_41D670(a1 string) {
	sub_41D670(internCStr(a1))
}

func Sub_425F10(p *server.Player) {
	sub_425F10((*nox_playerInfo)(p.C()))
}

func Sub_40AA70(p *server.Player) int {
	return int(C.sub_40AA70((*nox_playerInfo)(p.C())))
}

func Nox_xxx_netReportPlayerStatus_417630(p *server.Player) {
	C.nox_xxx_netReportPlayerStatus_417630((*nox_playerInfo)(p.C()))
}

func Nox_xxx_netGuiGameSettings_4DD9B0(code int, settings *server.Settings2, index int) {
	nox_xxx_netGuiGameSettings_4DD9B0(C.char(code), C.nox_important_payload_t(unsafe.Pointer(settings)), C.int(index))
}

//export nox_xxx_netGuiGameSettings_4DD9B0
func nox_xxx_netGuiGameSettings_4DD9B0(code C.char, settings C.nox_important_payload_t, index C.int) C.int {
	var packet [60]byte
	packet[0], packet[1] = byte(netmsg.MSG_UPDATE_GUI_GAME_SETTINGS), byte(code)
	copy(packet[2:], unsafe.Slice((*byte)(unsafe.Pointer(settings)), len(packet)-2))
	return nox_xxx_netSendPacket1_4E5390(index, C.nox_important_payload_t(unsafe.Pointer(&packet[0])), C.int(len(packet)), nil, 0)
}

//export nox_xxx_netNewPlayerMakePacket_4DDA90
func nox_xxx_netNewPlayerMakePacket_4DDA90(buf *C.uchar, player *nox_playerInfo) {
	p := asPlayerS(player)
	// C callers reserve room for the whole profile field and its terminator.
	size := 119 + alloc.StrLenS(p.Field2096Buf[:]) + 1
	p.EncodeNewPlayerPacket(unsafe.Slice((*byte)(unsafe.Pointer(buf)), size))
}

func Sub_459AA0(a1 *server.Settings2) {
	game2ServerApply459AA0(unsafe.Pointer(a1))
}

func Nox_xxx_netNotifyRate_4D7F10(v ntype.PlayerInd) {
	nox_xxx_netNotifyRate_4D7F10(C.int(v))
}

func Nox_xxx_plrReadVals_4EEDC0(obj *server.Object, a2 int) {
	playerReadValuesCall4EEDC0(obj, int32(a2))
}

func Sub_4FD0E0(obj *server.Object, sp spell.ID) int {
	return int(GetServer().S().SpellPrecheck4FD0E0(obj, sp))
}

func Nox_xxx_checkPlrCantCastSpell_4FD150(obj *server.Object, sp spell.ID, a3 int) int {
	return int(GetServer().S().CheckPlayerCantCastSpell4FD150(obj, sp, a3))
}

func Sub_4D79A0(pli ntype.PlayerInd) {
	sub_4D79A0(C.char(pli))
}

func Sub_425E90(pl *server.Player, a2 int8) {
	sub_425E90((*nox_playerInfo)(pl.C()), C.char(a2))
}

func Sub_425ED0(pl *server.Player, a2 int8) {
	sub_425ED0((*nox_playerInfo)(pl.C()), C.char(a2))
}

func Sub_4E55F0(pli ntype.PlayerInd) {
	C.sub_4E55F0(C.uint8_t(pli))
}

var (
	_ [unsafe.Offsetof(nox_playerInfo{}.tail_padding) - unsafe.Offsetof(server.Player{}.QuestClientRank)]struct{}
	_ [unsafe.Offsetof(server.Player{}.QuestClientRank) - unsafe.Offsetof(nox_playerInfo{}.tail_padding)]struct{}
	_ [unsafe.Offsetof(nox_playerInfo{}.tail_padding) + 4 - unsafe.Offsetof(server.Player{}.QuestClientDetails)]struct{}
	_ [unsafe.Offsetof(server.Player{}.QuestClientDetails) - unsafe.Offsetof(nox_playerInfo{}.tail_padding) - 4]struct{}
	_ [unsafe.Offsetof(nox_playerInfo{}.tail_padding) + 8 - unsafe.Offsetof(server.Player{}.QuestClientKeys)]struct{}
	_ [unsafe.Offsetof(server.Player{}.QuestClientKeys) - unsafe.Offsetof(nox_playerInfo{}.tail_padding) - 8]struct{}
)
