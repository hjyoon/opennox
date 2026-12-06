package legacy

import (
	"image"
	"image/color"
	"os"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
)

type lineTrailTestClient struct {
	Client
	render *lineTrailTestRender
}

func (c *lineTrailTestClient) R2() Render2 { return c.render }

type lineTrailTestRender struct {
	Render2
	state  *noxrender.RenderData
	points []image.Point
	alpha  []byte
}

func (r *lineTrailTestRender) Data() *noxrender.RenderData { return r.state }
func (r *lineTrailTestRender) AddPoint(point image.Point)  { r.points = append(r.points, point) }

func (r *lineTrailTestRender) DrawLineFromPoints(color.Color, ...image.Point) bool {
	if r.state.IsAlphaEnabled() {
		r.alpha = append(r.alpha, r.state.Alpha())
	}
	return true
}

func TestDrawableLineTrailPreservesAlphaStepsAndCoordinates(t *testing.T) {
	loadOriginalRenderTable(t, 194136, 8)
	state, free := noxrender.NewRenderData()
	defer free()
	render := &lineTrailTestRender{state: state}
	oldClient := GetClient
	GetClient = func() Client { return &lineTrailTestClient{render: render} }
	defer func() { GetClient = oldClient }()

	dr := &client.Drawable{WorldPosition: image.Pt(140, 160), Elevation: 3, SpriteZOffset: 65534}
	fx := &client.DrawableFX{
		TrailPointCount: 5,
		TrailPoints:     [6][2]int32{{135, 158}, {132, 150}, {128, 145}, {122, 141}, {120, 139}, {115, 132}},
	}
	view := &noxrender.Viewport{
		Screen: image.Rect(10, 20, 650, 500),
		World:  image.Rect(100, 100, 740, 580),
	}
	if got := drawLineTrail_495D00(dr, fx, view); got != 1 {
		t.Fatalf("line trail result = %d, want 1", got)
	}
	if want := []byte{192, 129, 66, 3, 196}; !slices.Equal(render.alpha, want) || state.IsAlphaEnabled() {
		t.Fatalf("line alpha = %v, left enabled = %t, want %v and disabled", render.alpha, state.IsAlphaEnabled(), want)
	}
	want := []image.Point{
		{X: 38, Y: 69}, {X: 33, Y: 67},
		{X: 33, Y: 67}, {X: 30, Y: 59},
		{X: 30, Y: 59}, {X: 26, Y: 54},
		{X: 26, Y: 54}, {X: 20, Y: 50},
		{X: 20, Y: 50}, {X: 18, Y: 48},
	}
	if !slices.Equal(render.points, want) {
		t.Fatalf("line endpoints = %v, want %v", render.points, want)
	}
	if trail := ([6][2]int32{{140, 160}, {135, 158}, {132, 150}, {128, 145}, {122, 141}, {120, 139}}); fx.TrailPoints != trail || fx.TrailPointCount != 5 {
		t.Fatalf("line history = %v count %d, want %v count 5", fx.TrailPoints, fx.TrailPointCount, trail)
	}
}

func TestSpriteTrailUsesLiveSampleCount(t *testing.T) {
	state, free := noxrender.NewRenderData()
	t.Cleanup(free)
	oldClient := GetClient
	GetClient = func() Client { return &lineTrailTestClient{render: &lineTrailTestRender{state: state}} }
	t.Cleanup(func() { GetClient = oldClient })

	var marker byte
	callback := unsafe.Pointer(&marker)
	oldDefault := client.ThingDrawDefault
	client.ThingDrawDefault = callback
	t.Cleanup(func() {
		client.ThingDrawDefault = oldDefault
		client.BindDrawGo(callback, nil)
	})

	worldPosition := image.Pt(100, 200)
	drawable := &client.Drawable{WorldPosition: worldPosition, DrawFuncPtr: callback}
	effect := &client.DrawableFX{
		Kind:            client.DrawableEffectSpriteTrail,
		Owner:           drawable,
		TrailPointCount: 3,
		TrailPoints:     [6][2]int32{{91, 189}, {82, 174}, {71, 160}},
	}
	drawable.EffectListHead = effect
	var positions []image.Point
	client.BindDrawGo(callback, func(_ *noxrender.Viewport, drawable *client.Drawable) int32 {
		positions = append(positions, drawable.Pos())
		effect.TrailPointCount = 1
		return 1
	})

	drawDrawableTrails_495BB0(drawable, &noxrender.Viewport{})
	if want := []image.Point{image.Pt(91, 189)}; !slices.Equal(positions, want) {
		t.Fatalf("sprite positions = %v, want %v", positions, want)
	}
	if want := ([6][2]int32{{100, 200}, {91, 189}, {71, 160}}); effect.TrailPoints != want || effect.TrailPointCount != 2 {
		t.Fatalf("history = %v, count = %d, want %v and 2", effect.TrailPoints, effect.TrailPointCount, want)
	}
	if drawable.Pos() != worldPosition || state.IsAlphaEnabled() {
		t.Fatalf("sprite cleanup left position %v and alpha enabled = %t", drawable.Pos(), state.IsAlphaEnabled())
	}
}

func TestUnlinkDrawableEffectKeepsOtherEffectsOnRetry(t *testing.T) {
	head := drawableEffectListHead_6FA434()
	oldHead := *head
	*head = nil
	t.Cleanup(func() { *head = oldHead })

	drawable := &client.Drawable{}
	survivor, removed := &client.DrawableFX{}, &client.DrawableFX{}
	linkDrawableEffect_495FC0(survivor, drawable)
	linkDrawableEffect_495FC0(removed, drawable)
	unlinkDrawableEffect_495B50(removed)
	unlinkDrawableEffect_495B50(removed)

	if *head != survivor || drawable.EffectListHead != survivor || survivor.GlobalPrev != nil || survivor.PreviousOnDrawable != nil {
		t.Fatal("unlinking a detached effect modified the remaining effect")
	}
}

func loadOriginalRenderTable(t *testing.T, offset uintptr, size int) {
	t.Helper()
	blob, err := os.ReadFile("../common/memmap/nox/blobdata/blob_587000.dat")
	if err != nil {
		t.Fatal(err)
	}
	end := int(offset) + size
	if len(blob) < end {
		t.Fatalf("shipped render table at %#x is truncated", offset)
	}
	data := unsafe.Slice((*byte)(memmap.PtrOff(0x587000, offset)), size)
	saved := slices.Clone(data)
	t.Cleanup(func() { copy(data, saved) })
	copy(data, blob[int(offset):end])
}
