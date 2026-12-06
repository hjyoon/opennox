package opennox

import (
	"math"
	"testing"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/types"
	"github.com/opennox/noxscript/ns/asm"

	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestClassicScriptObjectPositionMatchesGAMEEXE(t *testing.T) {
	host := NewServer(nil, nil, strman.New())
	t.Cleanup(host.Close)
	host.Map.Init()
	t.Cleanup(host.Map.Free)
	if !host.Objs.InitHigh(2) {
		t.Fatal("initialize object allocator")
	}
	actor := host.Objs.NewObject(&server.ObjectType{})
	if actor == nil {
		t.Fatal("allocate test object")
	}
	actor.ScriptIDVal, actor.ObjClass, actor.ObjFlags = 21, object.ClassObstacle, object.FlagActive
	host.Objs.List = actor
	legacy.ClearScriptObjectCache_511E20()
	t.Cleanup(func() {
		legacy.ClearScriptObjectCache_511E20()
		host.Objs.List = nil
	})

	actor.WorldPosition = types.Ptf(math.Float32frombits(0xff812345), math.Float32frombits(0x80000000))
	actor.Elevation = math.Float32frombits(0x7fc12345)
	for _, tc := range []struct {
		builtin asm.Builtin
		want    uint32
	}{
		{asm.BuiltinGetObjectX, 0xff812345},
		{asm.BuiltinGetObjectY, 0x80000000},
		{asm.BuiltinGetObjectZ, 0x7fc12345},
	} {
		if got := runClassicMapTargetBuiltin(t, host, "ReadPosition", "", tc.builtin, 1, 21); got != tc.want {
			t.Errorf("builtin %d pushed %#08x, want %#08x", tc.builtin, got, tc.want)
		}
	}

	// GAME.EXE spills the shifted position to 0x44003FFF, immediately below
	// 513. The regular Go addition rounds this input to 513.
	actor.WorldPosition = types.Ptf(100, 200)
	runClassicMapTargetBuiltin(t, host, "MovePosition%room%1%1", "", asm.BuiltinMoveObject, 0,
		21, 0x43ffffff, 0x43ffffff)
	want := types.Ptf(math.Float32frombits(0x44003fff), math.Float32frombits(0x44003fff))
	if actor.WorldPosition != want || actor.NextPosition != want || actor.PreviousPosition != want {
		t.Errorf("MoveObject stored world/next/previous positions %v/%v/%v, want %v",
			actor.WorldPosition, actor.NextPosition, actor.PreviousPosition, want)
	}

	actor.Elevation = 1
	runClassicMapTargetBuiltin(t, host, "RaisePosition", "", asm.BuiltinRaise, 0, 21, math.Float32bits(12.75))
	runClassicMapTargetBuiltin(t, host, "UnorderedHeight", "", asm.BuiltinRaise, 0, 21, 0x7fc12345)
	if actor.Elevation != 12.75 {
		t.Errorf("Raise left elevation %v, want 12.75", actor.Elevation)
	}
}
