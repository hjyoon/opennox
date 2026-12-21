//go:build cgo

package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
)

func TestCursorDragLegacyExports(t *testing.T) {
	g := gui.New(nil)
	t.Cleanup(g.DestroyAll)
	front := &cursorDragTestClient{core: client.Client{GUI: g}}
	oldClient, oldRoot, oldItem := GetClient, inventoryOwner.root, clientInventoryDragged
	t.Cleanup(func() {
		GetClient, inventoryOwner.root = oldClient, oldRoot
		setInventoryDragged(oldItem)
	})
	GetClient = func() Client { return front }
	inventoryOwner.root = nil
	setInventoryDragged(nil)
	item := &client.Drawable{}
	nox_xxx_cursorSetDraggedItem_477690((*nox_drawable)(item.C()))
	if front.core.DraggedItem_477680() != item {
		t.Fatal("C item setter did not retain the original pointer")
	}
	nox_xxx_cursorResetDraggedItem_4776A0()
	if front.core.DraggedItem_477680() != nil {
		t.Fatal("C item reset did not clear the pointer")
	}
	nox_xxx_bookSaveSpellForDragDrop_477640(-1, -2)
	if id, source := front.core.DraggedSpellID(), nox_xxx_bookGetSpellDnDType_477670(); id != 0xffffffff || source != -2 {
		t.Fatalf("C drag state = %08x/%d", id, source)
	}
	nox_xxx_bookSpellDnDclear_477660()
	if id, source := front.core.DraggedSpellID(), nox_xxx_bookGetSpellDnDType_477670(); id != 0 || source != 0 {
		t.Fatalf("C spell clear left %08x/%d", id, source)
	}
	if result := sub_467CD0(); result != 0 {
		t.Fatalf("C inventory cancel with no dragged item returned %d", result)
	}
	window := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 10, 10, nil)
	if !window.Capture(true) {
		t.Fatal("failed to set GUI capture")
	}
	nox_xxx_bookSaveSpellForDragDrop_477640(27, 2)
	if result := sub_478000(); result != 0 || g.Captured() != nil || front.core.DraggedSpellID() != 0 || nox_xxx_bookGetSpellDnDType_477670() != 0 {
		t.Fatalf("C cancellation returned %d and left capture or spell drag active", result)
	}
}
