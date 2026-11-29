package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

func TestFloorTileStateNativeLayout(t *testing.T) {
	var state floorTileState
	ptrWidth := unsafe.Sizeof(uintptr(0))
	stride := unsafe.Sizeof(server.TileDef{})
	if stride != 56+ptrWidth || unsafe.Offsetof(state.definitions) != ptrWidth {
		t.Fatalf("floor definitions ABI: stride=%d offset=%d", stride, unsafe.Offsetof(state.definitions))
	}
	if worldTileCapacity411160() != 128 || len(worldTileDefinitions411160()) != 176 {
		t.Fatal("floor grid or definition capacity changed")
	}
	if thingTileCountCell411540() != &floorTileStorage.count || thingTileOwner411540(175) != &worldTileDefinitions411160()[175] {
		t.Fatal("terrain loader and renderer must share one native table")
	}
}
