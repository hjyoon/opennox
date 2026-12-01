//go:build !server

package opennox

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/memmap/nox/blobdata"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestSpriteQueuePredicatesNative4756E0(t *testing.T) {
	static := legacy.Get_nox_thing_static_draw()
	if static == nil {
		t.Fatal("static draw pointer is nil")
	}
	dr := &client.Drawable{DrawFuncPtr: static, ObjFlags: object.Flags(1 | 0x40)}
	if !spriteBackWallQueueNative4756E0(dr) || spriteFrontQueueNative475740(dr) {
		t.Fatal("static wall drawable was not assigned exclusively to the back-wall queue")
	}
	dummyDraw := byte(0)
	dr.DrawFuncPtr = unsafe.Pointer(&dummyDraw)
	if spriteBackWallQueueNative4756E0(dr) || !spriteFrontQueueNative475740(dr) {
		t.Fatal("non-static front drawable was assigned to the wrong queue")
	}
	dr.ObjFlags = object.Flags(0x4000 | 0x40)
	if !spriteOverlayQueueNative4757A0(dr) {
		t.Fatal("overlay drawable was not recognized before the world queue")
	}
	dr.ObjFlags = 0
	if !spriteWorldQueueNative4757D0(dr) {
		t.Fatal("ordinary drawable was not assigned to the world queue")
	}
	dr.ObjFlags = object.Flags(0x1000)
	if spriteBackWallQueueNative4756E0(dr) || spriteFrontQueueNative475740(dr) || spriteOverlayQueueNative4757A0(dr) || spriteWorldQueueNative4757D0(dr) {
		t.Fatal("hidden drawable entered a render queue")
	}
}

func TestGroundCrownWorldDraw(t *testing.T) {
	if len(memmap.BlobByAddr(0x5D4594).Data) == 0 {
		blobdata.InitData()
	}
	const crownType = uint32(242)
	cache := memmap.PtrUint32(0x5D4594, 1096448)
	savedType := *cache
	t.Cleanup(func() { *cache = savedType })
	*cache = crownType

	for _, tc := range []struct {
		name     string
		teams    bool
		crowned  bool
		wantDraw bool
	}{
		{"no teams, no carrier", false, false, true},
		{"no teams, carrier", false, true, false},
		{"teams, no carrier", true, false, true},
		{"teams, carrier", true, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			world := server.New(nil, console.NewMultiPrinter(), strman.New())
			t.Cleanup(world.Close)
			if tc.teams {
				world.Teams.Create(server.TeamID(server.TeamRed))
				world.Teams.Create(server.TeamID(server.TeamBlue))
			}
			world.SetFrame(17)
			cl := &Client{Client: &client.Client{}, srv: &Server{Server: world}}
			carrier := &client.Drawable{ObjClass: object.ClassPlayer}
			if tc.crowned {
				carrier.Buffs = 1 << server.ENCHANT_CROWN
			}
			cl.Objs.PlayerListAdd(carrier)
			crown := &client.Drawable{TypeIDVal: crownType}
			cl.DrawableQueue = []*client.Drawable{crown}

			cl.nox_xxx_drawAllMB_475810_draw_E(&noxrender.Viewport{})
			// The world draw pass records its frame after processing the drawable.
			if drew := crown.Field_85 == world.Frame(); drew != tc.wantDraw {
				t.Fatalf("ground crown drawn = %t, want %t", drew, tc.wantDraw)
			}
		})
	}
}
