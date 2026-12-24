package client

import (
	"image"
	"testing"

	"github.com/opennox/libs/noximage"

	"github.com/opennox/opennox/v1/client/noxrender"
)

func TestProtectionOrbitSegmentGAMEEXE(t *testing.T) {
	// These segments are arguments captured at GAME.EXE 00474DD0.
	for _, test := range []struct {
		name      string
		center    image.Point
		elevation int16
		angle     uint8
		radius    float32
		tilt      int
		back      bool
		particle  image.Point
		tail      image.Point
		visible   bool
	}{
		{
			name: "equal world Y draws in front", center: image.Pt(17, 101),
			elevation: 7, angle: 254, radius: 1,
			particle: image.Pt(49, 74), tail: image.Pt(49, 70), visible: true,
		},
		{
			name: "equal world Y skips the back pass", center: image.Pt(17, 101),
			elevation: 7, angle: 254, radius: 1, back: true,
		},
		{
			name: "tilted orbit with negative elevation", center: image.Pt(102, 606),
			elevation: -32768, angle: 187, radius: tiltedProtectionOrbitRadius_474C44, tilt: 35, back: true,
			particle: image.Pt(100, 33334), tail: image.Pt(97, 33336), visible: true,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			drawable := Drawable{Elevation: uint16(test.elevation)}
			opts := ProtectEffect{Height: 20, TailLeng: 6, Angle: test.tilt, Radius: test.radius}
			particle, tail, visible := protectionOrbitSegment_474D04(test.center, drawable.Z(), test.angle, opts, test.back)
			if particle != test.particle || tail != test.tail || visible != test.visible {
				t.Fatalf("got (%v, %v, %t), want (%v, %v, %t)", particle, tail, visible, test.particle, test.tail, test.visible)
			}
		})
	}
}

func TestProtectionParticle474DD0MatchesOriginalRaster(t *testing.T) {
	type pixelSample struct {
		x, y  int
		color uint16
	}
	// Framebuffer samples from 00474DD0 in the RGB5551 mode.
	for _, tc := range []struct {
		name                           string
		particle, tail, camera, screen image.Point
		pixels                         []pixelSample
	}{
		{
			name: "packed horizontal tail", particle: image.Pt(110, 220), tail: image.Pt(112, 220),
			camera: image.Pt(80, 190), screen: image.Pt(7, 5),
			pixels: []pixelSample{{37, 34, 31}, {36, 35, 31}, {37, 35, 31}, {38, 35, 31}, {39, 35, 0x7c00}, {37, 36, 31}},
		},
		{
			name: "wrapped projection", particle: image.Pt(2147483647, 2147483647), tail: image.Pt(2147483645, 2147483646),
			camera: image.Pt(-2147483648, -2147483648), screen: image.Pt(17, 20),
			pixels: []pixelSample{{14, 18, 31}, {15, 18, 31}, {16, 18, 31}, {15, 19, 31}, {16, 19, 31}, {17, 19, 31}, {16, 20, 31}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			render := noxrender.NewRender(nil, nil)
			t.Cleanup(render.Part.Free)
			data, free := noxrender.NewRenderData()
			t.Cleanup(free)
			render.SetData(data)
			render.Part.RenderGlow = false
			canvas := noximage.NewImage16(image.Rect(0, 0, 96, 96))
			render.SetPixBuffer(canvas)
			data.SetClip(true)
			data.SetImageClipBounds(image.Rect(2, 1, 94, 95))
			data.SetPrimitiveClipBounds(image.Rect(2, 1, 93, 94))
			data.SetColor2Packed(0x12345678)
			queuePrefix := image.Pt(17, 19)
			render.AddPoint(queuePrefix)
			for i := range canvas.Pix {
				canvas.Pix[i] = 0x2104
			}
			viewport := &noxrender.Viewport{
				Screen: image.Rectangle{Min: tc.screen, Max: canvas.Rect.Max},
				World:  image.Rectangle{Min: tc.camera},
			}
			const tailColor = 0x7c00001f
			(&Client{r: render}).drawProtectParticle_474DD0(viewport, tc.particle, tc.tail, 0x111183e0, tailColor)
			if got := data.Color2Packed(); got != tailColor {
				t.Errorf("primitive color = %#08x, want %#08x", got, uint32(tailColor))
			}
			if got, ok := render.LastPoint(false); !ok || got != queuePrefix {
				t.Errorf("earlier render point = %v (%t), want %v", got, ok, queuePrefix)
			}
			for _, sample := range tc.pixels {
				if got := uint16(canvas.RGBA5551At(sample.x, sample.y)); got != sample.color {
					t.Errorf("pixel (%d, %d) = %#04x, want %#04x", sample.x, sample.y, got, sample.color)
				}
			}
			var drawn int
			for _, pixel := range canvas.Pix {
				if pixel != 0x2104 {
					drawn++
				}
			}
			if drawn != len(tc.pixels) {
				t.Errorf("drew %d pixels, want %d", drawn, len(tc.pixels))
			}
		})
	}
}
