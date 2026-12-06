package opennox

import (
	"bytes"
	"image"
	"math"
	"testing"

	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/types"
	"github.com/opennox/libs/wall"
	"github.com/opennox/noxscript/ns/asm"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func newClassicVisibilityTestServer(t *testing.T) *Server {
	t.Helper()
	flags := noxflags.GetGame()
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameHost)
	t.Cleanup(func() {
		noxflags.ResetGame()
		noxflags.SetGame(flags)
	})
	host := &Server{Server: server.New(nil, nil, strman.New())}
	t.Cleanup(host.Server.Close)
	host.Map.Init()
	t.Cleanup(host.Map.Free)
	if !host.Objs.InitHigh(4) || host.Walls.InitHigh() == 0 {
		t.Fatal("initialize visibility fixture")
	}
	t.Cleanup(host.Walls.Free)
	loadTestWallDefinition(t, host, "VisibilityWall")
	host.noxScript.Init(host)
	legacy.ClearScriptObjectCache_511E20()
	t.Cleanup(legacy.ClearScriptObjectCache_511E20)
	return host
}

func runClassicVisibilityBuiltin(t *testing.T, host *Server, caller, trigger *server.Object, observerHandle, targetHandle uint32) uint32 {
	t.Helper()
	program := classicBuiltinTestProgram("Visibility", "", asm.BuiltinIsVisibleTo, 1, observerHandle, targetHandle)
	vm := &host.Server.NoxScriptVM
	if err := vm.ReadScript(bytes.NewReader(program)); err != nil {
		t.Fatal(err)
	}
	const callerOperand = 0xaabbccdd
	vm.PushU32(callerOperand)
	if err := vm.CallByIndex(0, caller, trigger); err != nil {
		t.Fatal(err)
	}
	if depth := vm.OperandStackDepth(); depth != 2 {
		t.Fatalf("IsVisibleTo left %d stack words, want 2", depth)
	}
	visible := vm.PopU32()
	if got := vm.PopU32(); got != callerOperand {
		t.Fatalf("IsVisibleTo changed caller operand to %#x", got)
	}
	return visible
}

func TestClassicScriptVisibility513E80(t *testing.T) {
	host := newClassicVisibilityTestServer(t)
	observer, target := host.Objs.NewObject(&server.ObjectType{}), host.Objs.NewObject(&server.ObjectType{})
	if observer == nil || target == nil {
		t.Fatal("allocate visibility objects")
	}
	// The native case just outside 512 ties to 512 in a binary32 subtraction.
	for _, tc := range []struct {
		name     string
		observer types.Pointf
		target   types.Pointf
		want     uint32
	}{
		{"horizontal outside", types.Ptf(513, 300), types.Ptf(math.Float32frombits(0x3f7fffff), 300), 0},
		{"vertical outside", types.Ptf(300, 513), types.Ptf(300, math.Float32frombits(0x3f7fffff)), 0},
		{"horizontal boundary", types.Ptf(513, 300), types.Ptf(1, 300), 1},
		{"diagonal inside both axis bounds", types.Ptf(513, 513), types.Ptf(2, 2), 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			observer.WorldPosition, target.WorldPosition = tc.observer, tc.target
			if got := runClassicVisibilityBuiltin(t, host, observer, target, 0xffffffff, 0xfffffffe); got != tc.want {
				t.Fatalf("IsVisibleTo = %d, want %d", got, tc.want)
			}
		})
	}

	// Original resolution promotes the target after the observer. After 15
	// new insertions, the target is the only remaining entry from the pair.
	observer.ScriptIDVal, target.ScriptIDVal = 21, 22
	observer.ObjNext = target
	host.Objs.List = observer
	_ = runClassicVisibilityBuiltin(t, host, nil, nil, 21, 22)
	for id := int32(100); id < 115; id++ {
		legacy.CacheScriptObject_511D70(&server.Object{ScriptIDVal: id})
	}
	if legacy.FindCachedScriptObject_511C50(21) != nil || legacy.FindCachedScriptObject_511C50(22) != target {
		t.Fatal("script object lookups did not promote the target last")
	}
	host.Objs.List = nil
	observer.ObjNext = nil
}

func TestClassicScriptVisibilityWindowLimit57CA13(t *testing.T) {
	host := newClassicVisibilityTestServer(t)
	window := host.Walls.CreateAtGrid(image.Pt(2, 2))
	if window == nil {
		t.Fatal("create test window")
	}
	window.WallFlags = wall.FlagWindow
	observer := host.Objs.NewObject(&server.ObjectType{})
	target := host.Objs.NewObject(&server.ObjectType{})
	target.WorldPosition = types.Ptf(129.5, 153.5)
	for _, tc := range []struct {
		y    float32
		want uint32
	}{
		{math.Float32frombits(0x4117ffff), 0},
		{9.5, 0},
		{math.Float32frombits(0x41180001), 1},
	} {
		observer.WorldPosition = types.Ptf(21.5, tc.y)
		if got := runClassicVisibilityBuiltin(t, host, observer, target, 0xffffffff, 0xfffffffe); got != tc.want {
			t.Errorf("IsVisibleTo at start Y %#08x = %d, want %d", math.Float32bits(tc.y), got, tc.want)
		}
	}
}
