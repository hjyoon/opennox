//go:build !server

package opennox

import (
	"image"
	"testing"
	"unsafe"

	noxcolor "github.com/opennox/libs/color"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy"
)

func TestIndicatorDrawKindFor4B9790(t *testing.T) {
	tests := []struct {
		name string
		fn   unsafe.Pointer
		want indicatorDrawKind4B9790
	}{
		{"player waypoint", legacy.Get_nox_thing_player_waypoint_draw(), indicatorDrawPlayerWaypoint4B9790},
		{"pressure plate", legacy.Get_nox_thing_pressure_plate_draw(), indicatorDrawPressurePlate4BBB30},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if tc.fn == nil {
				t.Fatal("callback pointer is nil")
			}
			if got := indicatorDrawKindFor4B9790(tc.fn); got != tc.want {
				t.Fatalf("kind = %d, want %d", got, tc.want)
			}
		})
	}
	if got := indicatorDrawKindFor4B9790(nil); got != indicatorDrawUnknown4B9790 {
		t.Fatalf("nil kind = %d", got)
	}
}

func TestPlayerWaypointDrawState4B9790HighAddress(t *testing.T) {
	dr := &client.Drawable{WorldPosition: image.Pt(150, 260)}
	if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(unsafe.Pointer(dr)) <= uintptr(^uint32(0)) {
		t.Skipf("allocator returned a low address: %p", dr)
	}
	vp := &noxrender.Viewport{
		Screen: image.Rect(10, 20, 650, 500),
		World:  image.Rect(100, 200, 740, 680),
	}
	center := waypointScreenCenter4B9790(dr, vp)
	if center != image.Pt(50, 60) {
		t.Fatalf("center = %v, want (50,60)", center)
	}
	ring := waypointRingEdges4C32A0(center)
	if got, want := ring[0], (indicatorLine4B9790{
		from: image.Pt(50+10*sincosTable16[0].X/16, 60+10*sincosTable16[0].Y/16),
		to:   image.Pt(50+10*sincosTable16[16].X/16, 60+10*sincosTable16[16].Y/16),
	}); got != want {
		t.Fatalf("first circle line = %+v, want %+v", got, want)
	}
	if got, want := ring[15], (indicatorLine4B9790{from: ring[0].from, to: ring[14].to}); got != want {
		t.Fatalf("closing edge = %+v, want %+v", got, want)
	}
	if got, want := waypointStarEdges_4B97EB(center, 32)[0], (indicatorLine4B9790{
		from: image.Pt(50+10*sincosTable16[64].X/16, 60+10*sincosTable16[64].Y/16),
		to:   image.Pt(50+10*sincosTable16[166].X/16, 60+10*sincosTable16[166].Y/16),
	}); got != want {
		t.Fatalf("first line = %+v, want %+v", got, want)
	}
}

func TestPressurePlateDrawState4BBB30HighAddress(t *testing.T) {
	dr := &client.Drawable{WorldPosition: image.Pt(150, 260)}
	if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(unsafe.Pointer(dr)) <= uintptr(^uint32(0)) {
		t.Skipf("allocator returned a low address: %p", dr)
	}
	dr.Shape.Box.NorthX = -10.5
	dr.Shape.Box.NorthY = -20.5
	dr.Shape.Box.WestX = -30.5
	dr.Shape.Box.WestY = 40.5
	dr.Shape.Box.EastX = 50.5
	dr.Shape.Box.EastY = -60.5
	dr.Shape.Box.SouthX = 70.5
	dr.Shape.Box.SouthY = 80.5
	dr.UnionPlateColors().PrimaryRGBAndSecondaryRed = 0x04030201
	dr.UnionPlateColors().SecondaryGreenBlue = 0x00000605
	vp := &noxrender.Viewport{
		Screen: image.Rect(10, 20, 650, 500),
		World:  image.Rect(100, 200, 740, 680),
	}
	if !pressurePlateHasOutline4BBB30(dr) {
		t.Fatal("colored pressure plate is invisible")
	}
	colors := [2]uint32{pressurePlateOutlineColor4BBC45(dr, 0), pressurePlateOutlineColor4BBC45(dr, 1)}
	if colors != [2]uint32{
		noxcolor.RGB5551Color(1, 2, 3).Color32(),
		noxcolor.RGB5551Color(4, 5, 6).Color32(),
	} {
		t.Fatalf("colors = %#v", colors)
	}
	want := [4]indicatorLine4B9790{
		{from: image.Pt(50, 60), to: image.Pt(110, 20)},
		{from: image.Pt(130, 160), to: image.Pt(110, 20)},
		{from: image.Pt(50, 60), to: image.Pt(30, 120)},
		{from: image.Pt(130, 160), to: image.Pt(30, 120)},
	}
	layers := pressurePlateEdges4BBB30(dr, vp)
	if layers[0] != want {
		t.Fatalf("first layer = %+v, want %+v", layers[0], want)
	}
	for i, line := range layers[1] {
		if line.from != want[i].from.Add(image.Pt(1, 0)) || line.to != want[i].to.Add(image.Pt(1, 0)) {
			t.Fatalf("second layer line %d = %+v", i, line)
		}
	}

	dr.UnionPlateColors().PrimaryRGBAndSecondaryRed = 0
	dr.UnionPlateColors().SecondaryGreenBlue = 0
	if pressurePlateHasOutline4BBB30(dr) {
		t.Fatal("uncolored pressure plate is visible")
	}
}

func TestPressurePlateOutlineTruncatesOffsets4BBB30(t *testing.T) {
	drawable := &client.Drawable{}
	drawable.UnionPlateColors().PrimaryRGBAndSecondaryRed = 1
	viewport := &noxrender.Viewport{}
	tests := []struct {
		value float32
		want  int
	}{
		{1.5, 1},
		{2.5, 2},
		{-1.5, -1},
		{-2.5, -2},
	}
	for _, tc := range tests {
		drawable.Shape.Box.NorthX, drawable.Shape.Box.NorthY = tc.value, -tc.value
		layers := pressurePlateEdges4BBB30(drawable, viewport)
		want := image.Pt(tc.want, -tc.want)
		if got := layers[0][0].from; got != want {
			t.Fatalf("outline corner (%v, %v) = %v, want %v", tc.value, -tc.value, got, want)
		}
	}
}
