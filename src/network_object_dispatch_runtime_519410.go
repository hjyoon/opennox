package opennox

import (
	"math"

	"github.com/opennox/libs/types"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

// ObjectDispatchRuntimeNative519410 binds the visibility and packet callbacks
// to the production Go services.
func (s *Server) ObjectDispatchRuntimeNative519410() server.ObjectDispatchNativeRuntime519410 {
	boolWord := func(value bool) uint32 {
		if value {
			return 1
		}
		return 0
	}
	return server.ObjectDispatchNativeRuntime519410{
		ReportFriendChange: func(recipientIndex int32, worldObject *server.Object, addFriend uint32) uint32 {
			s.netFriendAddRemoveNative4D97A0(ntype.PlayerInd(recipientIndex), worldObject, addFriend != 0)
			return 0
		},
		HasOwner:    func(worldObject, recipient *server.Object) uint32 { return boolWord(worldObject.HasOwner(recipient)) },
		HasGameFlag: func(gameFlag uint32) uint32 { return boolWord(noxflags.HasGame(noxflags.GameFlag(gameFlag))) },
		MinimapTracks: func(recipientIndex int32, worldObject *server.Object) uint32 {
			// GAME.EXE 004173F8 reads the tracked-object list from the indexed slot.
			recipient := s.Players.ByIndRaw(ntype.PlayerInd(recipientIndex))
			return boolWord(playerMapTracksObjectNative519410(recipient, worldObject))
		},
		TraceSightRay: func(endpoints [4]uint32, _, _ int32, traceFlags int32) uint32 {
			viewCenter := types.Pointf{X: math.Float32frombits(endpoints[0]), Y: math.Float32frombits(endpoints[1])}
			objectPosition := types.Pointf{X: math.Float32frombits(endpoints[2]), Y: math.Float32frombits(endpoints[3])}
			return boolWord(s.MapTraceRayAt(viewCenter, objectPosition, nil, nil, server.MapTraceFlags(traceFlags)))
		},
		SendImmobileState: func(recipient *server.Object, recipientIndex int32, worldObject *server.Object) uint32 {
			return uint32(legacy.NetSpriteUpdate518AE0(recipient, recipientIndex, worldObject))
		},
		SendComplexMonster: func(recipientIndex int32, monster *server.Object, reportHealth int32) uint32 {
			return uint32(legacy.NetSendComplexObject518960(recipientIndex, monster, reportHealth))
		},
		SendPlayer: func(recipient, playerUnit *server.Object, updateStream, _ int32) uint32 {
			return boolWord(s.netPlayerObjectSendNative518C30(recipient, playerUnit, updateStream != 0))
		},
		SendPhantom: func(recipientIndex int32, worldObject *server.Object) uint32 {
			return uint32(legacy.NetSendPhantomObject5187E0(recipientIndex, worldObject))
		},
		SendSimple: func(recipientIndex int32, worldObject *server.Object) uint32 {
			return uint32(s.netSendSimpleObjectNative5188A0(recipientIndex, worldObject))
		},
		SendSpecialReports: func(recipient, worldObject *server.Object) uint32 {
			return boolWord(s.netUpdateObjectSpecialNative527E50(recipient, worldObject))
		},
		SendOutOfSight: func(recipientIndex int32, worldObject *server.Object) uint32 {
			return uint32(s.SendObjectOutOfSight_528A60(int(recipientIndex), worldObject))
		},
		SendInShadows: func(recipientIndex int32, worldObject *server.Object) uint32 {
			return uint32(s.SendObjectInShadows_528A90(int(recipientIndex), worldObject))
		},
	}
}
