package opennox

import (
	"bytes"
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/server"
)

func TestQueueObserverCameraUsesOriginalCoordinateWords519330(t *testing.T) {
	world := &Server{Server: &server.Server{NetList: netlist.New()}}
	world.NetList.Init()
	t.Cleanup(world.NetList.Free)
	oldServer := noxServer
	noxServer = nil
	t.Cleanup(func() { noxServer = oldServer })

	const recipient = 7
	player := &server.Player{PlayerInd: recipient}
	update := &server.PlayerUpdateData{Player: player}
	unit := &server.Object{ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(update)}
	for _, test := range []struct {
		name   string
		center types.Pointf
		words  [4]byte
	}{
		{name: "fractional", center: types.Ptf(-32.75, 8193.5), words: [4]byte{0xe0, 0xff, 0x01, 0x20}},
		{name: "signed qword", center: types.Ptf(0x1p35+0x3000, -(0x1p35 + 0x1000)), words: [4]byte{0x00, 0x30, 0x00, 0xf0}},
		{name: "out of range", center: types.Ptf(float32(math.Inf(1)), 0x1p63)},
	} {
		t.Run(test.name, func(t *testing.T) {
			world.NetList.ResetServerUpdateQueue_40F020(recipient)
			player.ViewCenterPos = test.center
			want := [12]byte{0: 0xc3, 10: 0xff}
			copy(want[5:9], test.words[:])
			if !world.queueObserverCamera_519330(unit) {
				t.Fatal("camera packet was rejected")
			}
			if got := world.NetList.ByInd(recipient, netlist.Kind2).Get(); !bytes.Equal(got, want[:]) {
				t.Fatalf("camera packet = % x, want % x", got, want)
			}
		})
	}
}

func TestObjectBoundsOutsideView51920A(t *testing.T) {
	unordered := math.Float32frombits(0x7fc00001)
	view := types.Rectf{Min: types.Pointf{X: -10, Y: -10}, Max: types.Pointf{X: 10, Y: 10}}
	for _, test := range []struct {
		name      string
		boundMinX float32
		boundMaxX float32
		wantCull  bool
	}{
		{name: "touch lower edge", boundMinX: -12, boundMaxX: -10},
		{name: "below lower edge", boundMinX: -12, boundMaxX: -11, wantCull: true},
		{name: "touch upper edge", boundMinX: 10, boundMaxX: 12},
		{name: "above upper edge", boundMinX: 11, boundMaxX: 12, wantCull: true},
		{name: "unordered lower edge", boundMinX: -2, boundMaxX: unordered, wantCull: true},
		{name: "unordered upper edge", boundMinX: unordered, boundMaxX: 2},
	} {
		t.Run(test.name, func(t *testing.T) {
			worldObject := &server.Object{
				CollisionBoundsMin: types.Pointf{X: test.boundMinX, Y: -2},
				CollisionBoundsMax: types.Pointf{X: test.boundMaxX, Y: 2},
			}
			if got := objectBoundsOutsideView_51920A(worldObject, view); got != test.wantCull {
				t.Fatalf("cull = %t, want %t", got, test.wantCull)
			}
		})
	}
}

func TestTrackedObjectViewportRefresh519760(t *testing.T) {
	world := &Server{Server: server.New(nil, nil, strman.New())}
	defer world.Server.Close()
	world.NetList.Init()
	defer world.NetList.Free()
	world.SetFrame(201)
	const recipientIndex = 7
	player := world.Players.ByIndRaw(recipientIndex)
	player.PlayerInd = recipientIndex
	update := &server.PlayerUpdateData{Player: player}
	recipient := &server.Object{ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(update)}
	tracked := &server.Object{ObjClass: object.ClassClientPredict, NetCode: 0x1234, Elevation: 3}
	next := &server.MinimapItem{}
	first := &server.MinimapItem{Object: tracked, Next: next}
	next.Next = first
	view := types.Rectf{Min: types.Pointf{X: -10, Y: -10}, Max: types.Pointf{X: 10, Y: 10}}

	for _, test := range []struct {
		name        string
		position    types.Pointf
		wantRefresh bool
	}{
		{name: "on edge", position: types.Pointf{X: -10, Y: 10}},
		{name: "outside", position: types.Pointf{X: 11}, wantRefresh: true},
		{name: "unordered X", position: types.Pointf{X: math.Float32frombits(0x7fc00001)}, wantRefresh: true},
		{name: "unordered Y", position: types.Pointf{Y: math.Float32frombits(0x7fc00001)}, wantRefresh: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			update.LastTrackedObjectRefreshFrame = 100
			tracked.WorldPosition = test.position
			tracked.PendingSyncMask = 1
			player.MinimapTrackHead = first
			world.NetList.InitByInd(recipientIndex)
			world.refreshOffscreenTrackedObject_519760(recipient, view)

			frame, pending, packet := uint32(100), uint32(1), []byte(nil)
			if test.wantRefresh {
				frame, pending, packet = 201, 1|1<<recipientIndex, []byte{94, 0x34, 0x12, 3}
			}
			if player.MinimapTrackHead != next || update.LastTrackedObjectRefreshFrame != frame || tracked.PendingSyncMask != pending {
				t.Fatalf("head = %p, refresh frame = %d, pending = %#x", player.MinimapTrackHead, update.LastTrackedObjectRefreshFrame, tracked.PendingSyncMask)
			}
			if got := world.NetList.CopyPacketsA(recipientIndex, netlist.Kind1); !bytes.Equal(got, packet) {
				t.Fatalf("height packet = % x, want % x", got, packet)
			}
		})
	}
}
