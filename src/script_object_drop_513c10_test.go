package opennox

import (
	"fmt"
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/prand"
	"github.com/opennox/libs/types"
	"github.com/opennox/noxscript/ns/asm"

	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestClassicScriptDropKeepsOriginalResultAndLookupOrder(t *testing.T) {
	world := newClassicMapTargetTestServer(t)
	world.Rand.Logic = prand.New(5)
	if world.Walls.InitHigh() == 0 {
		t.Fatal("initialize empty wall grid")
	}
	t.Cleanup(world.Walls.Free)
	previousGetServer := legacy.GetServer
	legacy.GetServer = func() legacy.Server { return world }
	t.Cleanup(func() {
		legacy.ClearScriptObjectCache_511E20()
		legacy.GetServer = previousGetServer
	})
	legacy.ClearScriptObjectCache_511E20()

	token := new(byte)
	item := &server.Object{ScriptIDVal: 22, Drop: server.DropFuncPtr{Ptr: unsafe.Pointer(token)}}
	holder := &server.Object{ScriptIDVal: 21, WorldPosition: types.Ptf(1200.25, 1550.625), ObjNext: item}
	world.Objs.List = holder
	stockResultWord := uint32(0xa5c001f9)
	calls := 0
	server.RegisterObjectDrop(fmt.Sprintf("classic-script-drop-%p", token), unsafe.Pointer(token),
		func(gotHolder, gotItem *server.Object, point *types.Pointf) int32 {
			calls++
			if gotHolder != holder || gotItem != item {
				t.Fatalf("drop objects = %p, %p, want %p, %p", gotHolder, gotItem, holder, item)
			}
			got := [2]uint32{math.Float32bits(point.X), math.Float32bits(point.Y)}
			want := [2]uint32{0x44996a66, 0x44c7151e}
			if got != want {
				t.Errorf("drop point = %#x, want %#x", got, want)
			}
			return int32(stockResultWord)
		})

	got := runClassicMapTargetBuiltin(t, world, "Drop", "", asm.BuiltinDrop, 1, 21, 22)
	if got != stockResultWord || calls != 1 || world.Rand.Logic.Index() != 6 {
		t.Errorf("Drop returned %#x with %d calls and RNG index %d, want %#x, one call and index 6",
			got, calls, world.Rand.Logic.Index(), stockResultWord)
	}
	var cacheFillers [15]server.Object
	for i := range cacheFillers {
		cacheFillers[i].ScriptIDVal = int32(1000 + i)
		legacy.CacheScriptObject_511D70(&cacheFillers[i])
	}
	if got := legacy.FindCachedScriptObject_511C50(22); got != item {
		t.Errorf("item cache entry = %p, want %p", got, item)
	}
	if got := legacy.FindCachedScriptObject_511C50(21); got != nil {
		t.Errorf("holder cache entry survived eviction: %p", got)
	}
}
