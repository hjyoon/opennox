package opennox

import (
	"testing"

	"github.com/opennox/noxscript/ns/asm"

	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestClassicScriptObjectDecayUsesOwningServer(t *testing.T) {
	world := newClassicMapTargetTestServer(t)
	other := &Server{Server: new(server.Server)}
	previousGetServer := legacy.GetServer
	legacy.GetServer = func() legacy.Server { return other }
	t.Cleanup(func() { legacy.GetServer = previousGetServer })
	legacy.ClearScriptObjectCache_511E20()
	t.Cleanup(legacy.ClearScriptObjectCache_511E20)
	t.Cleanup(world.DecayDestroy5117B0)
	t.Cleanup(other.DecayDestroy5117B0)

	world.SetFrame(35)
	other.SetFrame(500)
	target := &server.Object{ScriptIDVal: 21}
	world.Objs.List = target
	runClassicMapTargetBuiltin(t, world, "Schedule", "", asm.BuiltinDeleteObjectTimer, 0, 21, 5)
	if target.StateFrame != 40 {
		t.Fatalf("scheduled deletion at frame %d, want owning server frame 40", target.StateFrame)
	}
	other.DecayTick511750(func(unit *server.Object) {
		t.Errorf("other server attempted to delete script object %p", unit)
	})
	world.SetFrame(39)
	world.DecayTick511750(func(unit *server.Object) {
		t.Errorf("deleted %p before its deadline", unit)
	})
	world.SetFrame(40)
	var expired []*server.Object
	world.DecayTick511750(func(unit *server.Object) { expired = append(expired, unit) })
	if len(expired) != 1 || expired[0] != target {
		t.Fatalf("expired objects = %p, want %p at frame 40", expired, target)
	}
}
