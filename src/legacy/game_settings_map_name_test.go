package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestRefreshGameSettingsPreservesServerNameOnMapChange(t *testing.T) {
	for _, mapName := range []string{"inferno", "auditmaps"} {
		t.Run(mapName, func(t *testing.T) {
			const name = "Tungsten Seat"
			var region [256]byte
			var dirty uint32
			copy(region[:9], "bludeath")
			copy(region[9:24], name)

			restore := pushGameSettingsNativeObserver4161E0(&gameSettingsNativeObserver4161E0{
				Region: unsafe.Pointer(&region[0]),
				Dirty:  unsafe.Pointer(&dirty),
				Word:   func(int, int32) (uint32, bool) { return 0, true },
				Fill:   func(int, []byte) bool { return true },
				String: func(service int) (unsafe.Pointer, bool) {
					if service == gameSettingsMapName4161E0 {
						return unsafe.Pointer(alloc.InternCString(mapName)), true
					}
					return unsafe.Pointer(alloc.InternCString(name)), true
				},
			})
			defer restore()

			if got := refreshGameSettings_4161E0(); got != 1 || dirty != 1 {
				t.Fatalf("map change returned %d with dirty=%d, want both 1", got, dirty)
			}
			if got := alloc.GoStringS(region[:9]); got != mapName {
				t.Fatalf("cached map = %q, want %q", got, mapName)
			}
			if got := alloc.GoStringS(region[9:24]); got != name {
				t.Fatalf("cached server name = %q, want %q", got, name)
			}
		})
	}
}
