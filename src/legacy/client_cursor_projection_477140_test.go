package legacy

import (
	"image"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func TestCursorCircleProjection477140(t *testing.T) {
	drawable := &client.Drawable{WorldPosition: image.Pt(100, 100), ZSizeMax: 20}
	drawable.Shape.Kind = server.ShapeKindCircle
	for _, tc := range []struct {
		point  image.Point
		radius float32
		hit    bool
	}{
		{image.Pt(100, 70), 10, false},
		{image.Pt(100, 75), 10, true},
		{image.Pt(108, 75), 10, true},
		{image.Pt(109, 75), 10, false},
		{image.Pt(90, 93), 10, false},
		{image.Pt(91, 93), 10, true},
		{image.Pt(100, 100), 10, true},
		{image.Pt(100, 105), 10, true},
		{image.Pt(100, 110), 10, false},
		// 0047729F stores a value just below 17, so the strict test rejects distance squared 16.
		{image.Pt(100, 104), 4.1231055, false},
		{image.Pt(100, 103), 4.1231055, true},
	} {
		drawable.Shape.Circle.Radius = tc.radius
		if got := cursorHitsDrawableProjection_477140(drawable, tc.point); got != tc.hit {
			t.Errorf("cursor %v, radius %g: hit = %t, want %t", tc.point, tc.radius, got, tc.hit)
		}
	}
}

type cursorSightTestClient struct {
	Client
	onSight func(*client.Drawable)
}

func (c cursorSightTestClient) DrawableInSight_4984B0(candidate *client.Drawable) bool {
	c.onSight(candidate)
	return true
}

func TestCursorTarget477050ReadsStateAfterSight(t *testing.T) {
	world := server.NewHigh(nil, nil, strman.New())
	t.Cleanup(world.Close)
	observer := world.Players.ByIndRaw(0)
	observer.Active, observer.NetCodeVal, observer.StatusFlags = 1, 15, server.PlayerStatusObserver

	localSlot := memmap.PtrPtr(0x852978, localPlayerDrawableOffset_852980)
	polypType := memmap.PtrUint32(0x5D4594, cursorSearchPolypTypeOffset_6E015C)
	glyphType := memmap.PtrUint32(0x5D4594, cursorGlyphAccessTypeOffset_83C878)
	highlightDepth := memmap.PtrUint32(0x5D4594, cursorHighlightDepthOffset_6E0148)
	oldClient, oldServer, oldPlayer := GetClient, GetServer, LocalClientPlayer_853BB0()
	oldLocal, oldPolyp, oldGlyph := *localSlot, *polypType, *glyphType
	oldHighlight, oldInteraction := CursorHighlight_6E0154(), CursorInteractionDrawable_6E0158()
	oldHighlightDepth, oldInteractionDepth := *highlightDepth, legacyWords.cursorInteractionDepth_6E0150
	t.Cleanup(func() {
		GetClient, GetServer = oldClient, oldServer
		SetLocalClientPlayer_853BB0(oldPlayer)
		*localSlot, *polypType, *glyphType = oldLocal, oldPolyp, oldGlyph
		SetCursorHighlight_6E0154(oldHighlight)
		SetCursorInteractionDrawable_6E0158(oldInteraction)
		*highlightDepth, legacyWords.cursorInteractionDepth_6E0150 = oldHighlightDepth, oldInteractionDepth
	})
	*polypType, *glyphType = 1, 2
	SetLocalClientPlayer_853BB0(new(server.Player))
	GetServer = func() Server { return clientInformTestServer{core: world} }

	local := new(client.Drawable)
	for _, tc := range []struct {
		name              string
		onSight           func(*client.Drawable)
		highlight, target bool
	}{
		{"pickup", func(*client.Drawable) {}, true, true},
		{"became an observer", func(dr *client.Drawable) { dr.ObjClass = object.ClassPlayer }, false, false},
		{"became the local drawable", func(dr *client.Drawable) { *localSlot = unsafe.Pointer(dr) }, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			*localSlot = unsafe.Pointer(local)
			*highlightDepth, legacyWords.cursorInteractionDepth_6E0150 = 0, 0
			SetCursorHighlight_6E0154(nil)
			SetCursorInteractionDrawable_6E0158(nil)
			GetClient = func() Client { return cursorSightTestClient{onSight: tc.onSight} }
			drawable := &client.Drawable{
				WorldPosition: image.Pt(100, 100), ZSizeMax: 20,
				ObjClass: object.ClassPickup, NetCode32: 15, TypeIDVal: 3,
			}
			drawable.Shape.Kind, drawable.Shape.Circle.Radius = server.ShapeKindCircle, 10
			point := image.Pt(100, 93)
			considerCursorDrawable_477050(drawable, &point)
			highlight, target := CursorHighlight_6E0154(), CursorInteractionDrawable_6E0158()
			if (highlight == drawable) != tc.highlight || (target == drawable) != tc.target {
				t.Fatalf("highlight = %p, target = %p for %p; want highlight %t and target %t", highlight, target, drawable, tc.highlight, tc.target)
			}
		})
	}
}
