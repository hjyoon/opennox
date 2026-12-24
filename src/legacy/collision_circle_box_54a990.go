package legacy

import (
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/server"
)

func circleBoxCollisionNative54A990(center types.Pointf, radius float32, box *server.Object) (float64, types.Pointf) {
	var normal types.Pointf
	depth := server.CircleBoxGeometry54A990(center, radius, box, &normal, func() types.Pointf {
		return circleCollisionDirection550D00(true, nil)
	})
	return depth, normal
}
