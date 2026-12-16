//go:build !server

package opennox

import (
	"image"
	"testing"

	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestCameraCenterUsesOriginalDWORDs_435600(t *testing.T) {
	world := server.NewHigh(nil, nil, strman.New())
	t.Cleanup(world.Close)
	viewClient := client.NewClientHigh(nil, nil, world)
	t.Cleanup(viewClient.Close)
	t.Cleanup(viewClient.Render().Part.Free)
	viewport := viewClient.Viewport()
	t.Cleanup(func() { alloc.FreePtr(viewport.C()) })

	previousX := memmap.PtrInt32(0x5D4594, legacy.PreviousCameraCenterXOffset_69A6F8)
	previousY := memmap.PtrInt32(0x5D4594, legacy.PreviousCameraCenterYOffset_69A6FC)
	originalClient, originalX, originalY := noxClient, *previousX, *previousY
	t.Cleanup(func() { noxClient, *previousX, *previousY = originalClient, originalX, originalY })
	noxClient = &Client{Client: viewClient}

	for _, tc := range []struct {
		name                   string
		center, size           image.Point
		shake                  int
		wantOrigin, wantCenter image.Point
	}{
		{"BluDeath", image.Pt(3004, 3178), image.Pt(1024, 768), 0, image.Pt(2492, 2794), image.Pt(3004, 3178)},
		{"shake with odd viewport", image.Pt(101, 211), image.Pt(641, 481), -7, image.Pt(-219, -36), image.Pt(101, 204)},
		{"positive center wrap", image.Pt(2147483644, 2147483645), image.Pt(1024, 768), 57, image.Pt(2147483132, 2147483318), image.Pt(2147483644, -2147483594)},
		{"negative origin wrap", image.Pt(-2147483646, -2147483646), image.Pt(641, 481), -23, image.Pt(2147483330, 2147483387), image.Pt(-2147483646, 2147483627)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			*viewport = noxrender.Viewport{
				World:        image.Rect(-9, -10, 611, 477),
				Size:         tc.size,
				CameraShakeY: tc.shake,
			}
			updateCameraCenter_435600(tc.center.X, tc.center.Y)
			if viewport.World.Min != tc.wantOrigin || viewport.World.Max != tc.wantCenter {
				t.Errorf("world origin and center = %+v, want %v and %v", viewport.World, tc.wantOrigin, tc.wantCenter)
			}
			if *previousX != 611 || *previousY != 477 {
				t.Errorf("previous center = (%d,%d), want (611,477)", *previousX, *previousY)
			}
		})
	}
}

func TestMotionDrawQualityUsesOriginalSignedDeltas_4765F0(t *testing.T) {
	var c Client
	floors := legacy.Get_nox_client_highResFloors_154952_ptr()
	walls := legacy.Get_nox_client_highResFrontWalls_80820_ptr()
	player := memmap.PtrPtr(0x852978, 8)
	originalFloors, originalWalls, originalPlayer, originalLock := *floors, *walls, *player, lockHighResFloors_6F7A54
	t.Cleanup(func() {
		*floors, *walls, *player, lockHighResFloors_6F7A54 = originalFloors, originalWalls, originalPlayer, originalLock
	})
	const highFloors, highWalls = uint32(0x80000200), uint32(0xf0000001)

	for _, tc := range []struct {
		name                   string
		previous, current      image.Point
		animation              uint32
		noPlayer, locked, drop bool
	}{
		{"run moving four", image.Pt(10, 10), image.Pt(14, 10), server.PlayerAnimRun, false, false, true},
		{"jump moving south four", image.Pt(10, 10), image.Pt(13, 14), server.PlayerAnimJump, false, false, true},
		{"charge in negative direction", image.Pt(20, 20), image.Pt(10, 10), server.PlayerAnimBerserkerCharge, false, false, false},
		{"under threshold", image.Pt(10, 10), image.Pt(13, 13), server.PlayerAnimRun, false, false, false},
		{"other animation", image.Pt(10, 10), image.Pt(16, 16), 1, false, false, false},
		{"missing player", image.Pt(10, 10), image.Pt(16, 16), server.PlayerAnimRun, true, false, false},
		{"forced high detail", image.Pt(10, 10), image.Pt(16, 16), server.PlayerAnimRun, false, true, false},
		{"wrapped positive delta", image.Pt(2147483645, 0), image.Pt(-2147483647, 0), server.PlayerAnimRun, false, false, true},
		{"wrapped negative delta", image.Pt(-2147483647, 0), image.Pt(2147483645, 0), server.PlayerAnimRun, false, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			*floors, *walls, lockHighResFloors_6F7A54 = highFloors, highWalls, tc.locked
			drawable := &client.Drawable{AnimationState: tc.animation}
			if tc.noPlayer {
				drawable = nil
			}
			c.setClientPlayerUnit(drawable)
			c.previousQualityViewX_6E0100, c.previousQualityViewY_6E0104 = int32(tc.previous.X), int32(tc.previous.Y)
			c.applyMotionDrawQuality_4765F0(&noxrender.Viewport{World: image.Rectangle{Min: tc.current}})

			wantFloors, wantWalls := highFloors, highWalls
			if tc.drop {
				wantFloors, wantWalls = 0, 0
			}
			if *floors != wantFloors || *walls != wantWalls {
				t.Errorf("motion detail = (%#x,%#x), want (%#x,%#x)", *floors, *walls, wantFloors, wantWalls)
			}
			wantPrevious := tc.current
			if tc.noPlayer || tc.locked {
				wantPrevious = tc.previous
			}
			if got := image.Pt(int(c.previousQualityViewX_6E0100), int(c.previousQualityViewY_6E0104)); got != wantPrevious {
				t.Errorf("remembered viewport = %v, want %v", got, wantPrevious)
			}
			c.restoreDrawQuality_476680()
			if *floors != highFloors || *walls != highWalls {
				t.Errorf("restored detail = (%#x,%#x), want (%#x,%#x)", *floors, *walls, highFloors, highWalls)
			}
		})
	}
}
