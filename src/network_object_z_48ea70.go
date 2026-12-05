package opennox

import (
	"encoding/binary"

	"github.com/opennox/opennox/v1/client"
)

const drawableElevationReportSize = 4

type drawableElevationReport_48EA70 struct {
	NetCode   uint16 // Packet +0x01. The high bit identifies a static drawable.
	Magnitude byte   // Packet +0x03. The opcode supplies the sign.
}

type drawableElevationHooks_48EA70 struct {
	connected func() bool
	byNetCode func(uint16) *client.Drawable
}

func decodeDrawableElevationReport_48EA70(data []byte) (drawableElevationReport_48EA70, bool) {
	if len(data) < drawableElevationReportSize {
		return drawableElevationReport_48EA70{}, false
	}
	return drawableElevationReport_48EA70{
		NetCode:   binary.LittleEndian.Uint16(data[1:3]),
		Magnitude: data[3],
	}, true
}

// GAME.EXE dispatches the two signs at 00491678 and 004916CA, at PE32 file
// offsets 0x091678 and 0x0916CA. Both write a WORD at Drawable+0x68.
func applyDrawableElevationReport_491678(data []byte, negative bool, hooks drawableElevationHooks_48EA70) int {
	report, ok := decodeDrawableElevationReport_48EA70(data)
	if !ok {
		return -1
	}
	if !hooks.connected() {
		return drawableElevationReportSize
	}
	drawable := hooks.byNetCode(report.NetCode)
	if drawable == nil {
		return drawableElevationReportSize
	}
	elevation := int32(report.Magnitude)
	if negative {
		elevation = -elevation
	}
	drawable.Elevation = uint16(elevation)
	return drawableElevationReportSize
}

func (c *Client) handleDrawableElevationPacket_48EA70(data []byte, negative bool) int {
	return applyDrawableElevationReport_491678(data, negative, drawableElevationHooks_48EA70{
		connected: nox_client_isConnected,
		byNetCode: c.Objs.ByNetCode,
	})
}
