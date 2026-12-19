package legacy

import (
	"image"
	"image/color"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

type minimapMarkerTestClient struct {
	Client
	client *client.Client
	render *minimapMarkerTestRender
}

func (c minimapMarkerTestClient) Cli() *client.Client { return c.client }
func (c minimapMarkerTestClient) R2() Render2         { return c.render }

type minimapMarkerTestRender struct {
	Render2
	data                noxrender.RenderData
	onData              func()
	position            image.Point
	radius, dots, balls int
}

func (r *minimapMarkerTestRender) Data() *noxrender.RenderData {
	if f := r.onData; f != nil {
		r.onData = nil
		f()
	}
	return &r.data
}
func (r *minimapMarkerTestRender) DrawCircle(x, y, radius int, _ color.Color) {
	r.position, r.radius = image.Pt(x, y), radius
	r.balls++
}
func (r *minimapMarkerTestRender) DrawPointPacked(at image.Point, radius int, _ uint32) {
	r.position, r.radius = at, radius
	r.dots++
}

func TestMinimapTrackedMarkers472C4AReadCurrentTypeAndLocalDrawable(t *testing.T) {
	oldClient := GetClient
	oldGame := noxflags.GetGame()
	oldPolygonCount := worldWordStorage.nextMapPolygonIndex_595BC0
	zoom := &legacyAddressableWords.minimapZoom_5AB6F0
	crown, ball := memmap.PtrUint32(0x5D4594, minimapCrownTypeIndexOffset_6E0004), memmap.PtrUint32(0x5D4594, minimapBallTypeIndexOffset_6E0008)
	localSlot := memmap.PtrPtr(0x852978, localPlayerDrawableOffset_852980)
	oldZoom, oldCrown, oldBall, oldLocal := *zoom, *crown, *ball, *localSlot
	t.Cleanup(func() {
		GetClient = oldClient
		noxflags.ResetGame()
		noxflags.SetGame(oldGame)
		worldWordStorage.nextMapPolygonIndex_595BC0 = oldPolygonCount
		*zoom, *crown, *ball, *localSlot = oldZoom, oldCrown, oldBall, oldLocal
	})
	noxflags.ResetGame()
	worldWordStorage.nextMapPolygonIndex_595BC0 = 1
	*zoom, *crown, *ball, *localSlot = 1000, 1, 2, nil
	front := new(client.Client)
	drawable := &client.Drawable{WorldPosition: image.Pt(230, 350), TypeIDVal: 3}
	front.Objs.AddMinimapMarkerReasons_459DD0(drawable, 1)
	render := &minimapMarkerTestRender{onData: func() { *ball = 3 }}
	GetClient = func() Client { return minimapMarkerTestClient{client: front, render: render} }
	view := clientMinimapView{audioZone: 1, top: 20, zoom: 1000}
	view.drawTrackedObjects_472C4A()
	if render.balls != 1 || render.dots != 0 || render.position != image.Pt(23, 55) || render.radius != 3 {
		t.Fatalf("ball pass: balls %d, dots %d, position %v, radius %d", render.balls, render.dots, render.position, render.radius)
	}

	*ball = 2
	drawable.ObjClass = object.ClassPlayer
	render.onData = func() { *localSlot = unsafe.Pointer(drawable) }
	view.drawTrackedObjects_472C4A()
	if render.balls != 1 || render.dots != 1 || render.position != image.Pt(23, 55) || render.radius != 6 {
		t.Fatalf("local player pass: balls %d, dots %d, position %v, radius %d", render.balls, render.dots, render.position, render.radius)
	}

	*zoom = 2000
	if at := view.projectMarker_472C8C(drawable.WorldPosition); at != [2]int32{11, 37} {
		t.Errorf("current zoom: marker = %v, want [11 37]", at)
	}
	*zoom = 0
	if at := view.projectMarker_472C8C(drawable.WorldPosition); at != [2]int32{23, 55} {
		t.Errorf("zero zoom safety: marker = %v, want [23 55]", at)
	}
}

func TestMinimapPlayers472F0BReadLocalDrawableDuringPass(t *testing.T) {
	world := server.NewHigh(nil, nil, strman.New())
	t.Cleanup(world.Close)
	first, second := world.Players.ByIndRaw(0), world.Players.ByIndRaw(1)
	first.Active, first.NetCodeVal = 1, 3
	second.Active, second.NetCodeVal = 1, 4
	localSlot := memmap.PtrPtr(0x852978, localPlayerDrawableOffset_852980)
	oldLocal, oldPlayer := *localSlot, LocalClientPlayer_853BB0()
	oldClient, oldServer, oldGame := GetClient, GetServer, noxflags.GetGame()
	oldPolygonCount := worldWordStorage.nextMapPolygonIndex_595BC0
	oldZoom := legacyAddressableWords.minimapZoom_5AB6F0
	t.Cleanup(func() {
		*localSlot = oldLocal
		SetLocalClientPlayer_853BB0(oldPlayer)
		GetClient, GetServer = oldClient, oldServer
		noxflags.ResetGame()
		noxflags.SetGame(oldGame)
		worldWordStorage.nextMapPolygonIndex_595BC0 = oldPolygonCount
		legacyAddressableWords.minimapZoom_5AB6F0 = oldZoom
	})
	noxflags.ResetGame()
	worldWordStorage.nextMapPolygonIndex_595BC0 = 1
	legacyAddressableWords.minimapZoom_5AB6F0 = 1000
	SetLocalClientPlayer_853BB0(first)
	front := new(client.Client)
	local := &client.Drawable{WorldPosition: image.Pt(230, 350), NetCode32: 3}
	next := &client.Drawable{WorldPosition: image.Pt(300, 400), NetCode32: 4}
	front.Objs.LinkPlayerDrawable_459ED0(next)
	front.Objs.LinkPlayerDrawable_459ED0(local)
	*localSlot = unsafe.Pointer(local)
	render := &minimapMarkerTestRender{onData: func() { *localSlot = unsafe.Pointer(next) }}
	GetClient = func() Client { return minimapMarkerTestClient{client: front, render: render} }
	GetServer = func() Server { return clientInformTestServer{core: world} }
	view := clientMinimapView{audioZone: 1, top: 20, zoom: 1000}
	view.drawPlayerMarkers_472F0B(nil)
	if render.dots != 2 || render.position != image.Pt(30, 60) {
		t.Fatalf("player pass: dots %d, last position %v, want 2 at (30,60)", render.dots, render.position)
	}
}
