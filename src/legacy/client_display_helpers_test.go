package legacy

import (
	"bytes"
	"image"
	"io"
	"strings"
	"testing"

	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type floorDumpBuffer struct {
	bytes.Buffer
	closed bool
}

func (b *floorDumpBuffer) Close() error {
	b.closed = true
	return nil
}

func TestIndexedFloorDump430F00(t *testing.T) {
	const header = "P3\r\n#Nox Bitmap dump\r\n640 480 256\r\n"
	palette := [256][3]byte{0: {1, 2, 3}, 255: {255, 128, 0}}
	sequence := int32(9)
	for _, tc := range []struct {
		name, key     string
		width, height int
		data          []byte
		want          string
	}{
		{"sshot009.ppm", "BadOpen", 1, 1, []byte{0}, ""},
		{"sshot010.ppm", "SnapshotWritten", 1, 2, []byte{255, 0, 255, 0}, header + "255 128 0 1 2 3 "},
		{"sshot011.ppm", "SnapshotWritten", 61, 1, append(make([]byte, 60), 255), header + strings.Repeat("1 2 3 ", 60) + "\r\n255 128 0 "},
	} {
		var out floorDumpBuffer
		var messages int
		src := &image.Gray{Rect: image.Rect(0, 0, tc.width, tc.height), Stride: tc.width + 2, Pix: tc.data}
		dumpFloorBitmap_430F00(&sequence, src, &palette, func(name string) (io.WriteCloser, error) {
			if name != tc.name {
				t.Fatalf("name = %q, want %q", name, tc.name)
			}
			if tc.key == "BadOpen" {
				return nil, io.ErrClosedPipe
			}
			return &out, nil
		}, func(key, name string) {
			messages++
			if name != tc.name || key != tc.key || out.closed {
				t.Fatalf("notify %q %q closed=%v", key, name, out.closed)
			}
		})
		if messages != 1 || out.closed != (tc.want != "") || out.String() != tc.want {
			t.Fatalf("%s: messages=%d closed=%v output=%q", tc.name, messages, out.closed, out.String())
		}
	}
	if sequence != 12 {
		t.Fatalf("next number %d", sequence)
	}
}

func TestSpriteFixedParameters47D420(t *testing.T) {
	addresses := [...]uintptr{0x973F80, 0x973F20, 0x973F3C, 0x973F38, 0x973F7C, 0x973F2C, 0x973F90, 0x973F44}
	var words [len(addresses)]*uint32
	for i, a := range addresses {
		ptr := memmap.PtrUint32(0x973F18, a-0x973F18)
		old := *ptr
		t.Cleanup(func() { *ptr = old })
		words[i] = ptr
	}
	for _, values := range [][6]int32{
		{1, 2, 3, 4, 5, 6}, {-1, -2, 0, 32767, 32768, 65535}, {65536, -65537, 1<<31 - 1, -1 << 31, 123, -45},
	} {
		*words[7] = 17
		setSpriteFixedParameters_47D420(values)
		for i, v := range values {
			if *words[i] != uint32(uint16(v))*65536 {
				t.Fatalf("parameter %#x = %#x", addresses[i], *words[i])
			}
		}
		if *words[6] != 1 || *words[7] != 17 {
			t.Fatal("wrong pending or draw parameter")
		}
		ResetSpriteDrawParameters_47D200()
		for i, p := range words {
			if *p != 0 {
				t.Fatalf("reset left %#x at %#x", *p, addresses[i])
			}
		}
	}
}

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
