package legacy

import (
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/memmap"
)

// GAME.EXE 00472585 remembers the last nonzero polygon index in this word.
const minimapPolygonIndexOffset_6E000C = 0x6E000C - 0x5D4594

// ClientMinimapZone_472540 selects and retains the audio polygon used by the minimap.
// GAME.EXE PE32 file offset 0x072540.
func ClientMinimapZone_472540(drawable *client.Drawable) int {
	return clientMinimapZone(drawable, mapPolygonTable{}, memmap.PtrInt32(0x5D4594, minimapPolygonIndexOffset_6E000C))
}

func ClientMinimapZoneInWorld_472540(drawable *client.Drawable, front *client.Client) int {
	if front == nil || usesSharedMapState(front.Server) {
		return ClientMinimapZone_472540(drawable)
	}
	return clientMinimapZone(drawable, mapPolygonsInWorld(front.Server), &front.MinimapPolygonIndex_6E000C)
}

func clientMinimapZone(drawable *client.Drawable, polygons mapPolygonTable, polygonIndex *int32) int {
	var position [2]int32
	switch {
	case drawable == localPlayerDrawable_852980():
		pos := GetClient().Viewport().World.Max
		position = [2]int32{int32(pos.X), int32(pos.Y)}
	case drawable != nil:
		position = [2]int32{int32(drawable.WorldPosition.X), int32(drawable.WorldPosition.Y)}
	}
	if polygon := polygons.findAt(&position, uint32(*polygonIndex), false); polygon != nil && polygon.Index != 0 {
		*polygonIndex = int32(polygon.Index)
	}
	if *polygonIndex != 0 {
		if polygon := polygons.record(uint32(*polygonIndex)); polygon != nil {
			return int(polygon.AudioZone)
		}
	}
	return 1
}
