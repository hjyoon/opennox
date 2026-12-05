//go:build !server

package opennox

import (
	"image"
	"math/rand"
	"slices"
	"sort"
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

func TestWorldDrawQueueOrder(t *testing.T) {
	if len(memmap.BlobByAddr(0x5D4594).Data) == 0 {
		blobdata.InitData()
	}
	playerSlot := memmap.PtrPtr(0x852978, 8)
	savedPlayer := *playerSlot
	t.Cleanup(func() { *playerSlot = savedPlayer })
	c := &Client{Client: &client.Client{}}
	random := rand.New(rand.NewSource(476160))
	for _, player := range []*client.Drawable{nil, {WorldPosition: image.Pt(120, 64)}} {
		c.setClientPlayerUnit(player)
		for _, count := range []int{0, 1, 12, 13, 200, 1024, 8} {
			c.DrawableQueue = make([]*client.Drawable, count)
			c.DepthSortedWalls = make([]*server.Wall, count)
			for i := range c.DrawableQueue {
				dr := &client.Drawable{
					WorldPosition:    image.Pt(random.Intn(256), random.Intn(16)),
					Elevation:        uint16(int16(random.Intn(9) - 4)),
					AngleOrIdleState: byte(random.Intn(32)),
				}
				if i%3 == 0 {
					dr.ObjClass = object.ClassDoor
				}
				c.DrawableQueue[i] = dr
				c.DepthSortedWalls[i] = &server.Wall{
					Direction: byte(random.Intn(13)),
					GridX:     byte(random.Intn(16)),
					GridY:     byte(random.Intn(6)),
				}
			}
			objects := slices.Clone(c.DrawableQueue)
			walls := slices.Clone(c.DepthSortedWalls)
			sort.Slice(objects, func(i, j int) bool {
				return drawableDepthKey_476160(objects[i], player)-drawableDepthKey_476160(objects[j], player) < 0
			})
			sort.Slice(walls, func(i, j int) bool {
				return legacy.WallDepthForPlayer_476080(walls[i].C()) < legacy.WallDepthForPlayer_476080(walls[j].C())
			})
			c.sortWorldDrawQueues()
			if !slices.Equal(c.DrawableQueue, objects) || !slices.Equal(c.DepthSortedWalls, walls) {
				t.Fatalf("draw order changed for %d entries, player=%v", count, player != nil)
			}
		}
	}
}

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
			cl.Objs.LinkPlayerDrawable_459ED0(carrier)
			crown := &client.Drawable{TypeIDVal: crownType}
			cl.DrawableQueue = []*client.Drawable{crown}

			cl.drawDepthSortedWorld_475810(&noxrender.Viewport{})
			// The world draw pass records its frame after processing the drawable.
			if drew := crown.LastVisibleDrawFrame == world.Frame(); drew != tc.wantDraw {
				t.Fatalf("ground crown drawn = %t, want %t", drew, tc.wantDraw)
			}
		})
	}
}
