package opennox

import (
	"image"
	"math"
	"testing"

	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
)

func TestSampleWorldLight469920UsesSignedDWORDs(t *testing.T) {
	saved := noxflags.GetEngine() & noxflags.EngineNoSoftLights
	noxflags.UnsetEngine(noxflags.EngineNoSoftLights)
	t.Cleanup(func() {
		noxflags.UnsetEngine(noxflags.EngineNoSoftLights)
		noxflags.SetEngine(saved)
	})

	const low, high = math.MinInt32, math.MaxInt32
	const originX, originY = 4617, -8127
	c := &Client{}
	c.tiles.lightGridOriginX_85B7C8, c.tiles.lightGridOriginY_85B7CC = originX, originY
	c.tiles.lightsOutBuf = []uint32{255, 255, 255, 0, 0, 0}
	c.tiles.lightGrid_853BC0[0][0] = noxrender.RGB{R: low, G: high, B: high}
	c.tiles.lightGrid_853BC0[1][0] = noxrender.RGB{R: high, G: low, B: high}
	c.tiles.lightGrid_853BC0[0][1] = noxrender.RGB{B: low}
	c.tiles.lightGrid_853BC0[1][1] = noxrender.RGB{R: high, G: low, B: low}

	for _, tc := range []struct {
		offset image.Point
		want   [3]int32
	}{
		{image.Pt(22, 22), [3]int32{-32768, 32767, 32767}},
		{image.Pt(11, 17), [3]int32{32396, -32397, 32767}},
		{image.Pt(0, 22), [3]int32{-32768, 32767, 32767}},
		{image.Pt(22, 0), [3]int32{-32768, 32767, 32767}},
		{image.Pt(-1, -22), [3]int32{-31406, -31406, 32767}},
		{image.Pt(-23, 0), [3]int32{255, 255, 255}},
		{image.Pt(0, -23), [3]int32{255, 255, 255}},
	} {
		got := c.SampleWorldLight_469920(tc.offset.Add(image.Pt(originX, originY)))
		channels := [3]int32{int32(got[0]), int32(got[1]), int32(got[2])}
		if channels != tc.want {
			t.Errorf("sample at %v = %v, want %v", tc.offset, channels, tc.want)
		}
	}

	// A cell past the original grid is part of the existing HD render target.
	c.tiles.lightGrid_853BC0[80][60] = noxrender.RGB{R: 1 << 16, G: 2 << 16, B: 3 << 16}
	atHDCell := image.Pt(originX+80*lightGrid, originY+60*lightGrid)
	got := c.SampleWorldLight_469920(atHDCell)
	if got[0] != 1 || got[1] != 2 || got[2] != 3 {
		t.Errorf("extended grid sample = %v, want [1 2 3]", got)
	}

	noxflags.SetEngine(noxflags.EngineNoSoftLights)
	got = c.SampleWorldLight_469920(atHDCell)
	if got[0] != 255 || got[1] != 255 || got[2] != 255 {
		t.Errorf("lighting disabled = %v, want white", got[:3])
	}
}
