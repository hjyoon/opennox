package opennox

import (
	"testing"
	"unsafe"

	"github.com/opennox/noxscript/ns/asm"

	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/noxscript"
)

type objectLookupBuiltinVM struct {
	noxScript
	suffix string
}

func (vm *objectLookupBuiltinVM) NameSuff() string { return vm.suffix }

func TestScriptObjectLookupUsesOwningServerAndMapSuffix(t *testing.T) {
	own := &Server{Server: new(server.Server)}
	other := &Server{Server: new(server.Server)}
	createTarget := func(name string, scriptID int32) *server.Object {
		storedName, freeName := alloc.CString(name)
		t.Cleanup(freeName)
		return &server.Object{IDPtr: unsafe.Pointer(storedName), ScriptIDVal: scriptID}
	}
	originalID := uint32(0x80000000)
	target := createTarget("Vault:Gate%7", int32(originalID))
	own.Objs.List = &server.Object{InvFirstItem: target}
	other.Objs.List = createTarget("Vault:Gate%7", 42)
	savedGetServer := legacy.GetServer
	legacy.GetServer = func() legacy.Server { return other }
	t.Cleanup(func() { legacy.GetServer = savedGetServer })

	if got := own.NoxScript().Object("Vault:Gate%7"); got == nil {
		t.Error("object lookup on owning server returned nil")
	} else if gotID := uint32(got.ScriptID()); gotID != originalID {
		t.Errorf("object lookup on owning server = %#x, want %#x", gotID, originalID)
	}
	for _, check := range []struct {
		query, suffix string
		want          uint32
	}{
		{"Gate\x00ignored", "%7", originalID},
		{"Vault:Gate\x00ignored", "%7\x00ignored", originalID},
		{"vault:Gate", "%7", 0},
	} {
		vm := &objectLookupBuiltinVM{suffix: check.suffix}
		vm.Init(own)
		vm.PushU32(0x11223344)
		vm.PushString(check.query)
		if status, registered := noxscript.CallBuiltin(vm, asm.BuiltinObject); !registered || status != 0 {
			t.Fatalf("classic Object dispatch = %d/%t", status, registered)
		}
		if scriptID := vm.PopU32(); scriptID != check.want {
			t.Errorf("Object(%q) with suffix %q pushed %#x, want %#x", check.query, check.suffix, scriptID, check.want)
		}
		if previous := vm.PopU32(); previous != 0x11223344 {
			t.Errorf("Object(%q) changed the previous stack word to %#x", check.query, previous)
		}
	}
}
