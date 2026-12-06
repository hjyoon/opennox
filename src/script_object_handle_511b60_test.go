package opennox

import (
	"testing"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

type scriptObjectWordHandle uint64

func (h scriptObjectWordHandle) ScriptID() int    { return int(h) }
func (h scriptObjectWordHandle) ObjScriptID() int { return int(h) }

func TestScriptObjectHandleUsesPE32WordBeforeLookup(t *testing.T) {
	legacy.ClearScriptObjectCache_511E20()
	t.Cleanup(legacy.ClearScriptObjectCache_511E20)

	s := &Server{Server: new(server.Server)}
	s.Server.NoxScriptVM.Init(s.Server)
	s.noxScript.Init(s)

	wideID := uint32(0x89abcdef)
	item := &server.Object{ScriptIDVal: int32(wideID)}
	worldObject := &server.Object{ScriptIDVal: 21, InvFirstItem: item}
	caller := &server.Object{ScriptIDVal: 22}
	trigger := &server.Object{ScriptIDVal: 23}
	s.Objs.List = worldObject

	check := func(rawScriptID scriptObjectWordHandle, want *server.Object) {
		t.Helper()
		query := s.noxScriptP()
		got := query.asObj(query.ObjectByHandle(rawScriptID))
		if got != want {
			t.Errorf("script handle %#x resolved %p, want %p", uint64(rawScriptID), got, want)
		}
	}
	callback := s.Server.NoxScriptVM.AsFuncIndex("script handle width", func() {
		check(scriptObjectWordHandle(wideID), item)
		if got := s.noxScript.ScriptToObject(int(int32(wideID))); got != item {
			t.Errorf("signed handle resolved %p, want %p", got, item)
		}
		check(scriptObjectWordHandle(wideID), item)
		check(0x200000015, worldObject)
		check(0xffffffff, caller)
		check(0xfffffffe, trigger)
		trigger.ObjFlags |= object.FlagDestroyed
		check(0xfffffffe, nil)
	})
	if err := s.Server.NoxScriptVM.CallByIndex(callback, caller, trigger); err != nil {
		t.Fatal(err)
	}
}
