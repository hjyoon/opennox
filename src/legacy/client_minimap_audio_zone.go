package legacy

import (
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/memmap"
)

func Sub_472540(drawable *client.Drawable) int {
	var position [2]int32
	switch {
	case drawable == AsDrawableP(*memmap.PtrPtr(0x852978, 8)):
		pos := GetClient().Viewport().World.Max
		position = [2]int32{int32(pos.X), int32(pos.Y)}
	case drawable != nil:
		position = [2]int32{int32(drawable.PosVec.X), int32(drawable.PosVec.Y)}
	}
	previous := memmap.PtrInt32(0x5D4594, 1096312)
	if polygon := findMapPolygonAt(&position, uint32(*previous), false); polygon != nil && polygon.Index != 0 {
		*previous = int32(polygon.Index)
	}
	if *previous != 0 {
		if polygon := mapPolygonByIndex(uint32(*previous)); polygon != nil {
			return int(polygon.AudioZone)
		}
	}
	return 1
}
