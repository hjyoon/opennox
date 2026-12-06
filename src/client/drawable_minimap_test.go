package client

import (
	"testing"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/common/ntype"
)

func TestAddMinimapMarkerReasonsRepairsExistingLink(t *testing.T) {
	var drawables clientDrawables
	older, newest := new(Drawable), new(Drawable)
	drawables.AddMinimapMarkerReasons_459DD0(older, ntype.MinimapMarkerObject)
	drawables.AddMinimapMarkerReasons_459DD0(newest, ntype.MinimapMarkerObject)

	older.ObjFlags &^= object.FlagMarked
	drawables.AddMinimapMarkerReasons_459DD0(older, ntype.MinimapMarkerCamping)
	if !older.ObjFlags.Has(object.FlagMarked) || older.MinimapMarkerReasons != ntype.MinimapMarkerObject|ntype.MinimapMarkerCamping {
		t.Fatalf("marker membership was not restored, flags %#x, reasons %#x", uint32(older.ObjFlags), older.MinimapMarkerReasons)
	}
	if drawables.FirstMinimapDrawable_459EB0() != newest || newest.NextMinimapDrawable != older || older.NextMinimapDrawable != nil {
		t.Fatal("re-adding the marker changed the list order")
	}

	drawables.RemoveMinimapMarkerReasons_459E30(older, ntype.MinimapMarkerObject)
	if newest.NextMinimapDrawable != older || older.MinimapMarkerReasons != ntype.MinimapMarkerCamping {
		t.Fatal("removing one reason also removed an active marker")
	}
	drawables.RemoveMinimapMarkerReasons_459E30(older, ntype.MinimapMarkerCamping)
	if newest.NextMinimapDrawable != nil || older.ObjFlags.Has(object.FlagMarked) {
		t.Fatal("removing the final reason left the marker linked")
	}
}
