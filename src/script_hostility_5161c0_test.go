package opennox

import (
	"testing"

	"github.com/opennox/noxscript/ns/asm"

	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestClassicScriptHostility5161C0(t *testing.T) {
	host := newClassicMapTargetTestServer(t)
	attacker := &server.Object{TypeInd: 1, ScriptIDVal: 22}
	observer := &server.Object{TypeInd: 1, ScriptIDVal: 21, ObjNext: attacker}
	host.Objs.List = observer
	legacy.ClearScriptObjectCache_511E20()
	t.Cleanup(legacy.ClearScriptObjectCache_511E20)

	if got := runClassicMapTargetBuiltin(t, host, "AttackedBy", "", asm.BuiltinIsAttackedBy, 1, 21, 22); got != 1 {
		t.Fatalf("IsAttackedBy = %d, want 1", got)
	}
	for id := int32(100); id < 115; id++ {
		legacy.CacheScriptObject_511D70(&server.Object{ScriptIDVal: id})
	}
	if legacy.FindCachedScriptObject_511C50(21) != nil || legacy.FindCachedScriptObject_511C50(22) != attacker {
		t.Fatal("IsAttackedBy did not promote the attacker after the observer")
	}

	legacy.ClearScriptObjectCache_511E20()
	if got := runClassicMapTargetBuiltin(t, host, "MissingObserver", "", asm.BuiltinIsAttackedBy, 1, 99, 22); got != 0 {
		t.Fatalf("IsAttackedBy with a missing observer = %d, want 0", got)
	}
	if legacy.FindCachedScriptObject_511C50(22) != attacker {
		t.Fatal("IsAttackedBy skipped the attacker lookup when the observer was missing")
	}
}
