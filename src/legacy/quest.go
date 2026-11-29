package legacy

/*
#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME3_2.h"
#include "GAME3_3.h"
#include "GAME4_1.h"
int  sub_51A920(int a1);
void sub_4D10F0(char* a1);
void sub_51A1F0(int a1);
*/
import "C"
import (
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/server"
)

//export nox_server_questNextStageThreshold_4D74F0
func nox_server_questNextStageThreshold_4D74F0(lvl C.int) C.int {
	return C.int(Nox_server_questNextStageThreshold_4D74F0(int32(lvl)))
}

//export sub_4D6F30
func sub_4D6F30() int32 { return int32(Sub_4D6F30()) }

//export sub_4D6000
func sub_4D6000(a1 *nox_object_t) C.int {
	obj := asObjectS(a1)
	Sub_4D6000(obj)
	return C.int(bool2int(obj != nil))
}

//export sub_4D60B0
func sub_4D60B0() C.int {
	return C.int(resetQuestPlayers4D60B0())
}

//export sub_4D6540
func sub_4D6540(ind C.int) C.uint {
	return C.uint(GetServer().S().QuestPlayerScore4D6540(ntype.PlayerInd(ind), questStatsExponent4D66E0()))
}

//export sub_4D66E0
func sub_4D66E0(generators, secrets, monsters, stage C.uint) C.int {
	return C.int(int32(server.QuestScore4D66E0(
		uint32(generators),
		uint32(secrets),
		uint32(monsters),
		uint32(stage),
		questStatsExponent4D66E0(),
	)))
}

//export sub_4D6770
func sub_4D6770(ind C.int) C.int {
	return C.int(sendQuestStats4D6770(ntype.PlayerInd(ind)))
}

func Nox_xxx_cliPlrInfoLoadFromFile_41A2E0(a1 string, a2 ntype.PlayerInd) int {
	return bool2int(loadServerPlayerSave(a1, int32(a2)) == nil)
}
