package opennox

import (
	"testing"

	"github.com/opennox/libs/object"
	"github.com/opennox/noxscript/ns/asm"

	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestClassicScriptInventoryResolvesHolderBeforeItem(t *testing.T) {
	world := newClassicMapTargetTestServer(t)
	holder := &server.Object{ScriptIDVal: 21}
	item := &server.Object{ScriptIDVal: 22, InvHolder: holder}
	holder.InvFirstItem = item
	world.Objs.List = holder
	legacy.ClearScriptObjectCache_511E20()
	t.Cleanup(legacy.ClearScriptObjectCache_511E20)

	if got := runClassicMapTargetBuiltin(t, world, "HasItem", "", asm.BuiltinHasItem, 1, 21, 22); got != 1 {
		t.Fatalf("HasItem = %d, want 1", got)
	}
	// The original caches the holder first. Fifteen later insertions leave
	// the item as the only cached object from the call.
	for id := int32(100); id < 115; id++ {
		legacy.CacheScriptObject_511D70(&server.Object{ScriptIDVal: id})
	}
	if legacy.FindCachedScriptObject_511C50(21) != nil || legacy.FindCachedScriptObject_511C50(22) != item {
		t.Fatal("HasItem did not promote the item after the holder")
	}

	legacy.ClearScriptObjectCache_511E20()
	if got := runClassicMapTargetBuiltin(t, world, "MissingHolder", "", asm.BuiltinHasItem, 1, 999, 22); got != 0 {
		t.Fatalf("HasItem with a missing holder = %d, want 0", got)
	}
	if legacy.FindCachedScriptObject_511C50(22) != item {
		t.Fatal("HasItem skipped the item lookup when the holder was missing")
	}
}

func TestClassicScriptInventoryReturnsLinkedScriptIDs(t *testing.T) {
	world := newClassicMapTargetTestServer(t)
	holder := &server.Object{ScriptIDVal: 21}
	firstID, nextID := uint32(0x8131aa5b), uint32(0x938025fc)
	next := &server.Object{ScriptIDVal: int32(nextID), ObjFlags: object.FlagDestroyed, InvHolder: holder}
	first := &server.Object{ScriptIDVal: int32(firstID), InvNextItem: next, InvHolder: holder}
	loose := &server.Object{ScriptIDVal: 22}
	holder.InvFirstItem, holder.ObjNext = first, loose
	world.Objs.List = holder
	legacy.ClearScriptObjectCache_511E20()
	t.Cleanup(legacy.ClearScriptObjectCache_511E20)

	if got := runClassicMapTargetBuiltin(t, world, "InventoryHead", "", asm.BuiltinGetLastItem, 1, 21); got != firstID {
		t.Fatalf("GetLastItem = %#08x, want %#08x", got, firstID)
	}
	if got := runClassicMapTargetBuiltin(t, world, "InventoryNext", "", asm.BuiltinGetPreviousItem, 1, firstID); got != nextID {
		t.Fatalf("GetPreviousItem = %#08x, want %#08x", got, nextID)
	}
	holder.ObjFlags = object.FlagDestroyed
	if got := runClassicMapTargetBuiltin(t, world, "ItemHolder", "", asm.BuiltinGetHolder, 1, firstID); got != 21 {
		t.Fatalf("GetHolder = %#08x, want 21", got)
	}
	if got := runClassicMapTargetBuiltin(t, world, "DetachedItem", "", asm.BuiltinGetHolder, 1, 22); got != 0 {
		t.Fatalf("GetHolder for a detached item = %#08x, want 0", got)
	}
}
