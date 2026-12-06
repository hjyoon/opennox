package opennox

import (
	"bytes"
	"fmt"
	"slices"
	"sync/atomic"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/noxscript/ns/asm"

	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type classicScriptDamageCall struct {
	target, owner, attackingObject *server.Object
	amount                         int32
	damageType                     object.DamageType
}

type classicScriptDamageFixture struct {
	engine        *Server
	objects       map[string]*server.Object
	calls         []classicScriptDamageCall
	onFirstDamage func()
}

var classicScriptDamageFixtureNumber atomic.Uint32

func newClassicScriptDamageFixture(t *testing.T) *classicScriptDamageFixture {
	t.Helper()
	f := &classicScriptDamageFixture{
		engine:  newClassicMapTargetTestServer(t),
		objects: make(map[string]*server.Object),
	}
	registerClassicMapTargetTestGroups(t, f.engine, []classicMapTargetTestGroup{
		{77, server.MapGroupGroups, "Mixed", []uint32{13, 8, 0x80000001, 11}},
		{8, server.MapGroupObjects, "Repeated", []uint32{41, 88, 42, 41}},
		{11, server.MapGroupObjects, "Second", []uint32{42}},
		{13, server.MapGroupWaypoints, "Waypoints", []uint32{41}},
		{16, server.MapGroupGroups, "Empty", nil},
		{17, server.MapGroupObjects, "First", []uint32{41}},
		{0x80000001, server.MapGroupWalls, "Walls", []uint32{11}},
		{0x80000002, server.MapGroupObjects, "HighIndex", []uint32{42}},
	})
	callback := unsafe.Pointer(new(byte))
	server.RegisterObjectDamageGo(fmt.Sprintf("ClassicScriptDamageFixture%d", classicScriptDamageFixtureNumber.Add(1)), callback,
		func(target, owner, attackingObject *server.Object, amount int32, kind object.DamageType) bool {
			f.calls = append(f.calls, classicScriptDamageCall{target, owner, attackingObject, amount, kind})
			if len(f.calls) == 1 && f.onFirstDamage != nil {
				f.onFirstDamage()
			}
			return false
		})
	var previous *server.Object
	for _, item := range []struct {
		name     string
		extent   uint32
		scriptID int32
		class    object.Class
	}{
		{"destroyed", 41, 90, 0},
		{"first", 41, 21, 0},
		{"second", 42, 22, 0},
		{"collision", 999, 77, 0},
		{"proxy", 91, 223, 0},
		{"owner", 92, 224, 0},
		{"player", 93, 225, object.ClassPlayer},
		{"other_player", 94, 226, object.ClassPlayer},
	} {
		unit, free := alloc.NewHigh(server.Object{})
		t.Cleanup(free)
		unit.Extent, unit.ScriptIDVal, unit.ObjClass = item.extent, item.scriptID, item.class
		unit.Damage = callback
		f.objects[item.name] = unit
		if previous == nil {
			f.engine.Objs.List = unit
		} else {
			previous.ObjNext = unit
		}
		previous = unit
	}
	f.objects["destroyed"].ObjFlags = object.FlagDestroyed
	f.objects["proxy"].ObjOwner = f.objects["owner"]
	f.objects["owner"].ObjOwner = f.objects["player"]
	f.objects["player"].ObjOwner = f.objects["other_player"]
	t.Cleanup(legacy.ClearScriptObjectCache_511E20)
	return f
}

func (f *classicScriptDamageFixture) run(t *testing.T, builtin asm.Builtin, target uint32, source, amount int32, kind uint32) {
	t.Helper()
	legacy.ClearScriptObjectCache_511E20()
	f.calls = f.calls[:0]
	raw := classicBuiltinTestProgram("ScriptDamageProbe", "", builtin, 0, target, uint32(source), uint32(amount), kind)
	vm := &f.engine.Server.NoxScriptVM
	if err := vm.ReadScript(bytes.NewReader(raw)); err != nil {
		t.Fatal(err)
	}
	const sentinel uint32 = 0xaabbccdd
	vm.PushU32(sentinel)
	if err := vm.CallByIndex(0, f.objects["proxy"], f.objects["destroyed"]); err != nil {
		t.Fatal(err)
	}
	if depth, word := vm.OperandStackDepth(), vm.PopU32(); depth != 1 || word != sentinel {
		t.Fatalf("stack depth and word = %d/%#08x, want 1/%#08x", depth, word, sentinel)
	}
}

func (f *classicScriptDamageFixture) expect(t *testing.T, targets []string, owner, attackingObject string, amount int32, kind uint32) {
	t.Helper()
	want := make([]classicScriptDamageCall, 0, len(targets))
	for _, target := range targets {
		want = append(want, classicScriptDamageCall{f.objects[target], f.objects[owner], f.objects[attackingObject], amount, object.DamageType(int32(kind))})
	}
	if !slices.Equal(f.calls, want) {
		t.Fatalf("damage callbacks = %+v, want %+v", f.calls, want)
	}
}

func TestClassicScriptGroupDamage513010WalksObjectMembers(t *testing.T) {
	f := newClassicScriptDamageFixture(t)
	for _, tc := range []struct {
		group           uint32
		source, amount  int32
		targets         []string
		owner, attacker string
	}{
		{77, -1, 17, []string{"first", "second", "first", "second"}, "player", "proxy"},
		{77, -2, 17, []string{"first", "second", "first", "second"}, "", ""},
		{77, -1, 0, nil, "", ""},
		{77, -1, -2147483648, nil, "", ""},
		{16, -1, 17, nil, "", ""},
		{1200, -1, 17, nil, "", ""},
		{0x80000001, -1, 17, nil, "", ""},
		{0x80000002, -1, 17, []string{"second"}, "player", "proxy"},
	} {
		f.run(t, asm.BuiltinGroupDamage, tc.group, tc.source, tc.amount, 5)
		f.expect(t, tc.targets, tc.owner, tc.attacker, tc.amount, 5)
	}
}

func TestClassicScriptGroupDamage513010ObservesCallbackMutations(t *testing.T) {
	f := newClassicScriptDamageFixture(t)
	owner, player, otherPlayer := f.objects["owner"], f.objects["player"], f.objects["other_player"]
	first, second, proxy := f.objects["first"], f.objects["second"], f.objects["proxy"]
	f.onFirstDamage = func() { owner.ObjOwner = otherPlayer }
	f.run(t, asm.BuiltinGroupDamage, 77, -1, 17, 5)
	want := []classicScriptDamageCall{
		{first, player, proxy, 17, 5},
		{second, otherPlayer, proxy, 17, 5},
		{first, otherPlayer, proxy, 17, 5},
		{second, otherPlayer, proxy, 17, 5},
	}
	if !slices.Equal(f.calls, want) {
		t.Fatalf("damage callbacks after the ownership change = %+v, want %+v", f.calls, want)
	}

	owner.ObjOwner = player
	f.onFirstDamage = func() { second.ObjFlags |= object.FlagDestroyed }
	f.run(t, asm.BuiltinGroupDamage, 77, -1, 17, 5)
	f.expect(t, []string{"first", "first"}, "player", "proxy", 17, 5)
}

func TestClassicScriptDamage512F80ResolvesTargetBeforeSource(t *testing.T) {
	f := newClassicScriptDamageFixture(t)
	f.run(t, asm.BuiltinDamage, 21, 223, 2147483647, 0x87654321)
	f.expect(t, []string{"first"}, "player", "proxy", 2147483647, 0x87654321)

	f.run(t, asm.BuiltinDamage, 1200, 223, 17, 5)
	f.expect(t, nil, "", "", 17, 5)
	// Removing the source from the world exposes an eager lookup through the
	// real script object cache.
	collision, proxy := f.objects["collision"], f.objects["proxy"]
	collision.ObjNext = proxy.ObjNext
	if got := f.engine.noxScript.ScriptToObject(int(proxy.ScriptIDVal)); got != nil {
		t.Fatalf("missing destination cached attacking object %p", got)
	}
}

func TestClassicScriptDamageRetainsDamageTrue(t *testing.T) {
	f := newClassicScriptDamageFixture(t)
	oldServer := noxServer
	noxServer = f.engine
	t.Cleanup(func() { noxServer = oldServer })
	first, second, collision := f.objects["first"], f.objects["second"], f.objects["collision"]
	for _, unit := range []*server.Object{first, second, collision} {
		unit.HealthData = &server.HealthData{Cur: 100, Max: 100}
	}
	trueDamage := uint32(0xffffffff)
	f.run(t, asm.BuiltinDamage, 21, -1, 7, trueDamage)
	if first.HealthData.Cur != 93 {
		t.Fatalf("direct true damage left %d HP, want 93", first.HealthData.Cur)
	}
	f.run(t, asm.BuiltinGroupDamage, 77, -1, 7, trueDamage)
	if got := [3]uint16{first.HealthData.Cur, second.HealthData.Cur, collision.HealthData.Cur}; got != [3]uint16{79, 86, 100} {
		t.Fatalf("group true damage left %v HP, want [79 86 100]", got)
	}
	f.expect(t, nil, "", "", 7, trueDamage)
}
