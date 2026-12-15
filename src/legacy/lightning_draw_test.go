package legacy

import (
	"image"
	"image/color"
	"testing"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
)

type lightningSegmentTestClient struct {
	Client
	render Render2
}

func (c lightningSegmentTestClient) R2() Render2 { return c.render }

type lightningSegmentTestRenderer struct {
	Render2
	data       noxrender.RenderData
	brightness []int
}

func (r *lightningSegmentTestRenderer) Data() *noxrender.RenderData { return &r.data }
func (r *lightningSegmentTestRenderer) AddPoint(image.Point)        {}
func (r *lightningSegmentTestRenderer) ClearPoints()                {}
func (r *lightningSegmentTestRenderer) DrawLineFromPoints(color.Color, ...image.Point) bool {
	return true
}
func (r *lightningSegmentTestRenderer) DrawGlowLine_49ED80(brightness int) bool {
	r.brightness = append(r.brightness, brightness)
	return true
}

func TestLightningCoreHaloBrightness4BB070(t *testing.T) {
	renderer := new(lightningSegmentTestRenderer)
	core := memmap.PtrUint32(0x5D4594, lightningDrawCoreLayerOffset_715C30)
	width := memmap.PtrUint8(0x5D4594, lightningCoreWidthOffset_715BD8)
	oldClient, oldCore, oldWidth := GetClient, *core, *width
	GetClient = func() Client { return lightningSegmentTestClient{render: renderer} }
	t.Cleanup(func() { GetClient, *core, *width = oldClient, oldCore, oldWidth })

	for _, tc := range []struct {
		core  uint32
		width uint8
		want  int
	}{
		{0, 254, 32},
		{1, 207, 255},
		{1, 208, 0},
		{1, 254, 46},
	} {
		*core, *width = tc.core, tc.width
		renderer.brightness = renderer.brightness[:0]
		drawLightningSegment(rayPoint{x: 10, y: 20}, rayPoint{x: 90, y: 25})
		if len(renderer.brightness) != 1 || renderer.brightness[0] != tc.want {
			t.Errorf("core %d, width %d: glow calls %v, want [%d]", tc.core, tc.width, renderer.brightness, tc.want)
		}
	}
}
