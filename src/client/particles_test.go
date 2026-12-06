package client

import (
	"image"
	"testing"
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
