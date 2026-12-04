package legacy

import (
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/server"
)

var pointFXRuntimeForCall522FF0 = pointFXDefaultRuntime522FF0

func pointFXDefaultRuntime522FF0() server.PointFXNativeRuntime522FF0 {
	s := GetServer().S()
	return server.PointFXNativeRuntime522FF0{Send: func(point *types.Pointf, packet []byte) int32 {
		s.QueuePointFXForVisiblePlayers_523030(*point, packet)
		return 0
	}}
}
