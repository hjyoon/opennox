package legacy

import (
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/server"
)

var complexObjectSendRuntimeNative518960 = func() server.ComplexObjectSendNativeRuntime518960 {
	return server.ComplexObjectSendNativeRuntime518960{
		Frame:        func() uint32 { return GetServer().S().Frame() },
		ReportHealth: PlayerSendHealthDeltaNative4D8760,
		UnitCode: func(unit *server.Object) uint32 {
			return uint32(GetServer().S().GetUnitNetCode(unit))
		},
		FloatToInt: server.X87TruncateSignedDWORD419A70,
		Animation: func(unit *server.Object) int32 {
			return server.MonsterAnimationNative533790(unit, monsterAnimationRuntimeNative533790())
		},
		Random: commonRandomInt,
		Frames: func(index int32) (int32, int32) {
			frames, duration := playerAnimFrames4F9F90(int(index))
			return int32(frames), int32(duration)
		},
		Direction: func(index int32, out *server.IndexedDirectionVector509E20) {
			server.IndexedDirection509E20(index, out)
		},
		Enqueue: func(player int32, packet [11]byte) int32 {
			if Nox_netlist_addToMsgListSrv(ntype.PlayerInd(player), packet[:]) {
				return 1
			}
			return 0
		},
	}
}

// NetSendComplexObject518960 is the ordinary sender and the public C entry's
// shared native implementation. Dependencies remain lazy until reached.
func NetSendComplexObject518960(player int32, unit *server.Object, report int32) int32 {
	return server.ComplexObjectSendNative518960(player, unit, report, complexObjectSendRuntimeNative518960())
}
