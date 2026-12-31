package client

import (
	"image"
	"testing"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/server"
)

// The four fixtures below share their inputs with game_exe_drawable_helpers.py.
func TestClientTypeScratchBoxes_44D2C0(t *testing.T) {
	var types clientObjTypes
	var defs [4]ObjectType
	for i, kind := range []uint16{2, 3, 0x103, 1} {
		defs[i] = ObjectType{ShapeKind: kind, ShapeRadius: 2.5 + float32(i), ShapeBoxWidth: 100, ShapeBoxHeight: 200}
		if i > 0 {
			defs[i-1].NextDefinition = &defs[i]
		}
	}
	types.definitionHead_69F220 = &defs[0]
	it := types.firstClientObjectType_44D310()
	for i := range defs {
		if it != &defs[i] {
			t.Fatalf("type %d out of order", i)
		}
		it = it.nextClientObjectType_44D320()
	}
	if it != nil || it.nextClientObjectType_44D320() != nil {
		t.Fatal("type list did not terminate")
	}
	before := defs
	var scratch server.Shape
	scratch.Box.Width, scratch.Box.Height = 10, 4
	want := scratch
	want.Kind = server.ShapeKindBox
	want.Circle.Radius, want.Circle.RadiusSquared = 4.5, 20.25
	want.Box.Calc()
	types.calculateScratchBoxesForClientTypeList_44D2C0(&scratch)
	if defs != before || scratch != want {
		t.Fatalf("scratch %+v, changed definitions %v", scratch, defs != before)
	}
}

func TestPendingDrawableFlag_45A0C0(t *testing.T) {
	d := &Drawable{ObjClass: object.ClassArmor, ObjFlags: object.FlagPending}
	c := &Drawable{ObjClass: object.ClassArmor, NextDrawable: d}
	b := &Drawable{ObjFlags: object.FlagPending, NextDrawable: c}
	a := &Drawable{ObjClass: object.ClassArmor, NextDrawable: b}
	list := clientDrawables{DrawableHead_6D3DC0: a}
	if list.firstPendingDrawable_45A0C0() != b || b.nextPendingDrawable_45A0E0() != d || d.nextPendingDrawable_45A0E0() != nil {
		t.Fatal("wrong pending list")
	}
	b.ObjFlags, d.ObjFlags = 0, 0
	if list.firstPendingDrawable_45A0C0() != nil {
		t.Fatal("armor class was mistaken for a pending flag")
	}
}

func TestNeighboringDrawableByCode_49AD20(t *testing.T) {
	const code = 0x12348001
	c := &Drawable{NetCode32: code}
	b := &Drawable{NetCode32: code, NextInSpatialCell: c}
	a := &Drawable{NetCode32: 0x8001, NextInSpatialCell: b}
	d := &Drawable{NetCode32: code}
	grid := clientDrawables{SpatialGridSide_7122B0: 4, SpatialCells_7122AC: make([][]*Drawable, 4)}
	for i := range grid.SpatialCells_7122AC {
		grid.SpatialCells_7122AC[i] = make([]*Drawable, 4)
	}
	grid.SpatialCells_7122AC[2][0], grid.SpatialCells_7122AC[0][1], grid.SpatialCells_7122AC[3][3] = a, d, c
	for _, tc := range []struct {
		x, y int
		key  uint32
		want *Drawable
	}{
		{128, 128, code, b}, {128, 128, 0x8001, a}, {128, 128, 1, nil},
		{0, 0, code, d}, {-127, 0, code, d}, {-128, 0, code, d}, {-256, 0, code, nil},
		{384, 384, code, c}, {512, 512, code, c}, {640, 512, code, nil},
	} {
		if got := grid.findDrawableByCodeInNeighboringCells_49AD20(image.Pt(tc.x, tc.y), tc.key); got != tc.want {
			t.Errorf("(%d, %d) key %#x = %p, want %p", tc.x, tc.y, tc.key, got, tc.want)
		}
	}
}

func TestExtrapolatedDrawableFrames_45A750(t *testing.T) {
	c := &Client{Server: new(server.Server), vp: new(noxrender.Viewport)}
	c.Server.SetFrame(63)
	c.Objs.InitHigh(1)
	t.Cleanup(c.Objs.Free)
	dr := c.Objs.Alloc.NewObject()
	c.Objs.DrawableHead_6D3DC0 = dr
	// Signed odd deltas round toward negative infinity before either threshold.
	for _, tc := range []struct {
		class object.Class
		local bool
	}{
		{1, true}, {object.ClassSimple, false}, {object.ClassComplex, true}, {object.ClassSimple | object.ClassComplex, true},
	} {
		var player *Drawable
		if tc.local {
			player = dr
		}
		for _, dx := range []int{-22, -21, -20, -3, -2, 0, 2, 3, 4, 20, 21, 22, 256} {
			for _, dy := range []int{-21, -20, -3, 0, 3, 20, 22} {
				c.Objs.UnlinkDrawableSpatialCell_49A9B0(dr)
				*dr = Drawable{ObjClass: tc.class, WorldPosition: image.Pt(256, 300), PreviousPositionX: uint32(256 - dx), PreviousPositionY: uint32(300 - dy), PreviousPositionFrame: 4, PositionUpdateFrame: 11, LastNetworkUpdateFrame: 9}
				c.vp.World.Max = image.Point{}
				c.ExtrapolateSimpleAndComplexDrawables_45A750(player)
				pos, prev := image.Pt(256, 300), image.Pt(256-dx, 300-dy)
				prevFrame, frame, received := uint32(4), uint32(11), uint32(9)
				var camera image.Point
				if tc.class != 1 && dx == 256 {
					prev = pos
				} else if tc.class != 1 && dx >= -20 && dx < 22 && dy >= -20 && dy < 22 {
					prev, prevFrame, frame, received = pos, 11, 63, 63
					if dx < -2 || dx >= 4 {
						pos.X += dx >> 1
					}
					if dy < -2 || dy >= 4 {
						pos.Y += dy >> 1
					}
					if tc.local && pos != prev {
						camera = pos
					}
				}
				if dr.WorldPosition != pos || dr.PreviousPosition() != prev || dr.PreviousPositionFrame != prevFrame || dr.PositionUpdateFrame != frame ||
					dr.LastNetworkUpdateFrame != received || c.vp.World.Max != camera || (dr.SpatialCellHeadSlot != nil) != (frame == 63) {
					t.Fatalf("%#x delta (%d,%d): position %v previous %v frames %d/%d/%d camera %v", tc.class, dx, dy, dr.WorldPosition, dr.PreviousPosition(), dr.PreviousPositionFrame, dr.PositionUpdateFrame, dr.LastNetworkUpdateFrame, c.vp.World.Max)
				}
			}
		}
	}
}
