package client

import (
	"image"
	"testing"
)

func TestNearestVisibleDrawableKeepsPE32Distances(t *testing.T) {
	var drawables clientDrawables
	drawables.Init(2)
	t.Cleanup(drawables.Free)
	farther, closer := drawables.Alloc.NewObject(), drawables.Alloc.NewObject()
	closer.WorldPosition = image.Pt(100, 0)
	closer.NextInSpatialCell = farther
	drawables.SpatialCells_7122AC[0][0] = closer

	for _, tc := range []struct {
		name      string
		x, radius int
		visible   func(*Drawable) bool
		want      *Drawable
	}{
		{name: "distance exceeds original search limit", x: 32768, radius: 33000},
		{name: "radius squared wraps to zero", radius: 65536},
		{name: "keep the smaller negative distance", x: 50000, radius: 65536, want: closer},
		{name: "equal distances keep the first drawable", x: 50, radius: 100, want: closer},
		{name: "distance equal to radius is excluded", radius: 100, visible: func(d *Drawable) bool { return d == closer }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			visible := tc.visible
			if visible == nil {
				visible = func(*Drawable) bool { return true }
			}
			if got := drawables.FindNearestVisibleDrawable_49ABF0(image.Pt(tc.x, 0), tc.radius, visible); got != tc.want {
				t.Fatalf("nearest drawable = %p, want %p", got, tc.want)
			}
		})
	}
}

func TestDrawableSpatialCellOwnerFollowsNativeLinks(t *testing.T) {
	var drawables clientDrawables
	drawables.Init(3)
	t.Cleanup(drawables.Free)
	tail, middle, head := drawables.Alloc.NewObject(), drawables.Alloc.NewObject(), drawables.Alloc.NewObject()
	// Deletion also handles drawables that never entered the grid.
	drawables.UnlinkDrawableSpatialCell_49A9B0(head)
	for _, drawable := range []*Drawable{tail, middle, head} {
		drawables.UpdateDrawableSpatialCell_49AA00(drawable)
	}
	firstSlot := &drawables.SpatialCells_7122AC[0][0]
	if *firstSlot != head || tail.SpatialCellHeadSlot != firstSlot || middle.SpatialCellHeadSlot != firstSlot || head.SpatialCellHeadSlot != firstSlot {
		t.Fatal("the display list and the original per-drawable cell slot disagree")
	}
	middle.WorldPosition = image.Pt(DrawableSpatialCellSize, 2*DrawableSpatialCellSize)
	drawables.UpdateDrawableSpatialCell_49AA00(middle)
	secondSlot := &drawables.SpatialCells_7122AC[1][2]
	if head.NextInSpatialCell != tail || tail.PreviousInSpatialCell != head {
		t.Fatal("moving the middle drawable did not reconnect its former neighbors")
	}
	if middle.SpatialCellHeadSlot != secondSlot || *secondSlot != middle || middle.NextInSpatialCell != nil || middle.PreviousInSpatialCell != nil {
		t.Fatal("the drawable was not installed as the first entry of its new cell")
	}
	drawables.UnlinkDrawableSpatialCell_49A9B0(head)
	if *firstSlot != tail || tail.PreviousInSpatialCell != nil || head.SpatialCellHeadSlot != nil {
		t.Fatal("unlinking the head did not update the original native links")
	}
}
