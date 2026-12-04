package opennox

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"image"
	"testing"

	"github.com/opennox/libs/object"
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
)

func TestFireplaceLightGridMatchesGAMEEXE(t *testing.T) {
	setLegacyValue := func(base, offset uintptr, value int32) {
		slot := memmap.PtrInt32(base, offset)
		before := *slot
		*slot = value
		t.Cleanup(func() { *slot = before })
	}
	setLegacyValue(0x587000, coneLightMaxIntensityOffset_5A9BE4, 0x1f0000)
	setLegacyValue(0x587000, coneLightDistanceScaleOffset_5A9BE8, 961)
	setLegacyValue(0x587000, radialLightMaxIntensityOffset_5A9BF0, 0x1f0000)
	// These entries from the original sine table cover the axes and cone edges.
	for i, sine := range [...]int32{0, 2896, 4095, 2896, 0, -2896, -4095, -2896} {
		setLegacyValue(0x85B3FC, lightSineTableOffset_85E3E0+uintptr(i)*512*4, sine)
	}

	ambient := noxrender.RGB{R: 32 << 16, G: 48 << 16, B: 64 << 16}
	// GAME.EXE 00469140 rendered each stock fireplace with flicker held at zero.
	for _, tc := range []struct {
		name      string
		direction int32
		wantCells int
		wantGrid  string
	}{
		{"Fireplace1", 225, 45, "e93a4247cd379c704aeb374b19808160066ef6f1379fdf6e067eac394c1a17b6"},
		{"Fireplace2", 315, 48, "de9581aca09594c7e77ee486bd0ffd5e137a5266398ed2a83457d55a43bd44f3"},
		{"Fireplace3", 135, 46, "43e788737247c495a1d515eb5970dac2ac7918a077c3ed791dc4d4ded5dbba0f"},
		{"Fireplace4", 45, 52, "de8ad2b3d67db88bb70a9a15a6ee4b9ce8ec6e31dad27f23b9cdb04b4ab87efe"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var cl Client
			cl.tiles.resetLightGrid(ambient)
			dr := &client.Drawable{
				PosVec:   image.Pt(276, 345),
				ObjClass: object.ClassLight,
				ObjFlags: object.FlagActive | object.FlagEnabled,
			}
			dr.SetLightColor(255, 125, 10)
			dr.SetLightIntensity(100)
			dr.SetLightDirection(tc.direction)
			dr.SetLightPenumbra(45)
			cl.addDrawableLight_469140(dr)

			cells := 0
			const stockColumns, stockRows = 57, 45
			grid := make([]byte, 0, stockColumns*stockRows*12)
			for _, column := range cl.tiles.lightGrid_853BC0[:stockColumns] {
				for _, rgb := range column[:stockRows] {
					if rgb != ambient {
						cells++
					}
					grid = binary.LittleEndian.AppendUint32(grid, uint32(rgb.R))
					grid = binary.LittleEndian.AppendUint32(grid, uint32(rgb.G))
					grid = binary.LittleEndian.AppendUint32(grid, uint32(rgb.B))
				}
			}
			if got := fmt.Sprintf("%x", sha256.Sum256(grid)); got != tc.wantGrid || cells != tc.wantCells {
				t.Errorf("lighting grid = %s (%d lit cells), want %s (%d lit cells)", got, cells, tc.wantGrid, tc.wantCells)
			}
		})
	}
}
