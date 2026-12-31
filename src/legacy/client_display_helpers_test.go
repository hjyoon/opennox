package legacy

import (
	"bytes"
	"image"
	"testing"

	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestRGB555FloorSpanDispatch49D1C0(t *testing.T) {
	const length = 40
	base, free := alloc.Malloc(length)
	defer free()
	got := (*[length]byte)(base)[:]
	for size := -1; size <= 33; size++ {
		for _, color := range []uint32{0, 0x44332211, 0x7fff7fff, 0xffffffff} {
			want := bytes.Repeat([]byte{0xa5}, length)
			copy(got, want)
			dispatchFloorSpanFill_49D1C0(base, color, int32(size))
			for i := 0; i < max(0, size)&^1; i++ {
				want[i] = byte(color >> (8 * (i % 4)))
			}
			if !bytes.Equal(got, want) {
				t.Fatalf("size %d color %#x: got %x, want %x", size, color, got, want)
			}
		}
	}
}

type displayHelperClient struct {
	Client
	game      *client.Client
	duration  [96]*client.Drawable
	sequences ClientSequenceQueue
}

func (c *displayHelperClient) Cli() *client.Client { return c.game }
func (c *displayHelperClient) IsDurationRayDrawable(drawable *client.Drawable) bool {
	for _, slot := range c.duration {
		if slot == drawable {
			return true
		}
	}
	return false
}
func (c *displayHelperClient) ImportantSequenceQueue_6F8AB0() *ClientSequenceQueue {
	return &c.sequences
}

func TestRegisteredRayContainsDrawable49C520(t *testing.T) {
	oldClient, oldRays := GetClient, transientRays
	count := memmap.PtrUint32(0x5D4594, transientRayCountOffset_712C88)
	oldCount := *count
	t.Cleanup(func() { GetClient, transientRays, *count = oldClient, oldRays, oldCount })
	owner := new(displayHelperClient)
	GetClient = func() Client { return owner }
	rays := make([]client.Drawable, 297)
	for _, occupied := range []int{0, 95, 96} {
		clear(owner.duration[:])
		for i := range occupied {
			owner.duration[i] = &rays[i+1]
		}
		for _, n := range []int{0, 1, 96} {
			clearTransientRayRegistry_49C4DB()
			for i := range n {
				if !appendTransientRay_49C10B(&rays[200+i]) {
					t.Fatal("append failed")
				}
			}
			for _, id := range []int{0, 1, 95, 96, 97, 200, 201, 295, 296} {
				candidate := &rays[id]
				if id == 0 {
					candidate = nil
				}
				want := id > 0 && id <= occupied || id >= 200 && id < 200+n
				if got := registeredRayContainsDrawable_49C520(candidate); got != want {
					t.Errorf("duration %d, transient %d, id %d: got %t, want %t", occupied, n, id, got, want)
				}
			}
		}
	}
}

func TestPreviousCameraAndSequenceEnd435690(t *testing.T) {
	old := GetClient
	defer func() { GetClient = old }()
	GetClient = nil
	dst := [2]int32{1, 2}
	if copyPreviousCameraCenter_435690(nil) != nil || copyPreviousCameraCenter_435690(&dst) != &dst || dst != [2]int32{} {
		t.Fatal("unavailable camera did not preserve the output contract")
	}
	world := server.New(nil, nil, strman.New())
	defer world.Close()
	game := client.NewClient(nil, nil, world)
	defer game.Close()
	owner := &displayHelperClient{game: game}
	GetClient = func() Client { return owner }
	for _, pt := range [][2]int32{{0, 0}, {-1, 2}, {-2147483648, 2147483647}} {
		game.Viewport().World.Max = image.Pt(int(pt[0]), int(pt[1]))
		game.UpdateCameraCenter_435600(3, 5)
		if copyPreviousCameraCenter_435690(&dst) != &dst || dst != pt {
			t.Errorf("camera %v, want %v", dst, pt)
		}
	}
	q := &owner.sequences
	for _, n := range []int{0, 1, 5} {
		for q.packets.Len() < n {
			q.packets.PushBack(clientSequencePacket{sequence: uint16(q.packets.Len())})
		}
		first, last := q.packets.Front(), q.packets.Back()
		if clientSequenceQueueEnd_48D7B0() != nil || q.packets.Len() != n || q.packets.Front() != first || q.packets.Back() != last {
			t.Fatalf("unexpected queue end or change for %d packets", n)
		}
	}
}
