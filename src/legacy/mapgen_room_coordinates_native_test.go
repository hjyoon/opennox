//go:build cgo

package legacy

import (
	"runtime"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/internal/cfixture"
)

func TestMapgenRoomCoordinatesNativeCABI(t *testing.T) {
	testMapgenRoomCoordinatesAgainstGameEXE(t,
		func(position *mapgenWaypointPoint, grid *[2]legacyUint32) int64 {
			return cfixture.RoundMapgenGridPoint(unsafe.Pointer(position), unsafe.Pointer(grid))
		},
		func(room *mapgenRoomGeometry, position *mapgenWaypointPoint) *mapgenRoomGeometry {
			var pinner runtime.Pinner
			pinner.Pin(room)
			defer pinner.Unpin()
			return (*mapgenRoomGeometry)(cfixture.SetMapgenRoomPosition(unsafe.Pointer(room), unsafe.Pointer(position)))
		},
		func(room *mapgenRoomGeometry) *mapgenRoomGeometry {
			var pinner runtime.Pinner
			pinner.Pin(room)
			defer pinner.Unpin()
			return (*mapgenRoomGeometry)(cfixture.UpdateMapgenRoomBounds(unsafe.Pointer(room)))
		},
	)
}
