//go:build cgo && !server

package legacy

import (
	"image"
	"math"
	"runtime"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/internal/cfixture"
	"github.com/opennox/opennox/v1/server"
)

func TestWallDrawUsesNativeImagePointers(t *testing.T) {
	if !cfixture.ClientWallDrawImageArgumentNative473C10() {
		t.Fatal("wall edge draw image argument is not a native pointer")
	}

	image, freeImage := alloc.MallocHigh(1)
	t.Cleanup(freeImage)
	addr := uintptr(image)
	if unsafe.Sizeof(addr) == 8 && addr <= math.MaxUint32 {
		t.Fatalf("wall image pointer = %p, want native address above 4 GiB", image)
	}
	if got := cfixture.ClientWallImageAddressRoundTrip473C10(addr); got != addr {
		t.Fatalf("wall image pointer round trip = %#x, want %#x", got, addr)
	}
	var def server.WallDef
	def.Sprites[2][3][4] = image
	if got := def.Sprite(3, 4, 2); got != image {
		t.Fatalf("wall definition image = %p, want %p", got, image)
	}
	runtime.KeepAlive(image)
}

func TestWallDrawUsesNativeViewportCoordinates(t *testing.T) {
	vp := noxrender.Viewport{
		Screen: image.Rect(111, 222, 333, 444),
		World:  image.Rect(1000, 2000, 3000, 4000),
	}
	wall := server.Wall{GridX: 50, GridY: 70}

	x, y := cfixture.ClientWallScreenPosition473C10(vp.C(), wall.C())
	if want := vp.Screen.Min.X + 23*int(wall.GridX) - vp.World.Min.X; x != want {
		t.Errorf("wall screen x = %d, want %d", x, want)
	}
	if want := vp.Screen.Min.Y + 23*int(wall.GridY) - vp.World.Min.Y; y != want {
		t.Errorf("wall screen y = %d, want %d", y, want)
	}
}
