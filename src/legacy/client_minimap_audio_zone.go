package legacy

import (
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/memmap"
)

func ClientMinimapZone_472540(drawable *client.Drawable) int {
	var position [2]int32
	switch {
	case drawable == AsDrawableP(*memmap.PtrPtr(0x852978, 8)):
		pos := GetClient().Viewport().World.Max
		position = [2]int32{int32(pos.X), int32(pos.Y)}
	case drawable != nil:
		position = [2]int32{int32(drawable.WorldPosition.X), int32(drawable.WorldPosition.Y)}
	}
	const minimapPolygonIndexOffset_6E000C = 1096312
	polygonIndex := memmap.PtrInt32(0x5D4594, minimapPolygonIndexOffset_6E000C)
	if polygon := findMapPolygonAt(&position, uint32(*polygonIndex), false); polygon != nil && polygon.Index != 0 {
		*polygonIndex = int32(polygon.Index)
	}
	if *polygonIndex != 0 {
		if polygon := mapPolygonByIndex(uint32(*polygonIndex)); polygon != nil {
			return int(polygon.AudioZone)
		}
	}
	return 1
}
