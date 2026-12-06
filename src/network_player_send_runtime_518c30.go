package opennox

import (
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func (s *Server) PlayerObjectSendRuntimeNative518C30() server.PlayerObjectSendRuntime518C30 {
	queueResult := func(value bool) int32 {
		if value {
			return 1
		}
		return 0
	}
	return server.PlayerObjectSendRuntime518C30{
		ServerFrame:       s.Frame,
		ReportHealthDelta: legacy.PlayerSendHealthDeltaNative4D8760,
		ReportSelf:        s.playerReportSelfNative4D9900,
		WireObjectCode:    func(unit *server.Object) uint32 { return uint32(s.GetUnitNetCode(unit)) },
		ConvertCoordinate: legacy.PlayerSendFloatToIntNative419A70,
		AnimationState:    func(unit *server.Object) uint32 { return uint32(s.Server.PlayerActionState4FA2B0(unit)) },
		RandomInt:         func(min, max int32) int32 { return int32(s.Rand.Logic.IntClamp(int(min), int(max))) },
		AnimationFrames: func(animationIndex int32) (int32, int32) {
			frameCount, frameDelay := s.PlayerAnimFrames(int(animationIndex))
			return int32(frameCount), int32(frameDelay)
		},
		IndexedDirection: legacy.PlayerSendDirectionNative509E20,
		QueueUpdateStream: func(recipientIndex int32, packet [server.PlayerObjectPacketSize]byte) int32 {
			return queueResult(s.queueWorldUpdatePacket_40EF40(ntype.PlayerInd(recipientIndex), packet[:]))
		},
		QueueDirectReport: func(recipientIndex, queueKind int32, packet [server.PlayerObjectPacketSize]byte) int32 {
			return queueResult(s.NetList.AddToMsgListCli(ntype.PlayerInd(recipientIndex), netlist.Kind(queueKind), packet[:]))
		},
	}
}
