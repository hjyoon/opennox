package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
)

func TestHUDVisibilityUsesChangesFromWindowCallbacks_437100(t *testing.T) {
	g := gui.NewHigh(nil)
	t.Cleanup(g.DestroyAll)
	meter := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 10, 10, nil)
	quickbar := g.NewWindowRaw(nil, gui.StatusEnabled, 10, 0, 10, 10, nil)
	weapon := g.NewWindowRaw(nil, gui.StatusHidden, 20, 0, 10, 10, nil)
	applied := memmap.PtrInt32(0x5D4594, ClientHUDVisibilityAppliedOffset_69A5CC)
	expanded := memmap.PtrUint32(0x5D4594, QuickbarExpandedOffset_6D4918)
	oldApplied, oldExpanded := *applied, *expanded
	oldMeter, oldQuickbar, oldWeapon := clientMeterRoot, quickbarControlStorage.title, inventoryWindowOwner.weaponHUD
	oldRenderGUI, oldFPS, oldCancel, oldHooks := Nox_client_getRenderGUI, UpdateFPSCounterVisibility_4706C0,
		CancelInventoryAndSpellDrag_478000, game2QuickbarTestHooks
	oldNoRendering := noxflags.HasEngine(noxflags.EngineNoRendering)
	t.Cleanup(func() {
		*applied, *expanded = oldApplied, oldExpanded
		clientMeterRoot, quickbarControlStorage.title, inventoryWindowOwner.weaponHUD = oldMeter, oldQuickbar, oldWeapon
		Nox_client_getRenderGUI, UpdateFPSCounterVisibility_4706C0 = oldRenderGUI, oldFPS
		CancelInventoryAndSpellDrag_478000, game2QuickbarTestHooks = oldCancel, oldHooks
		if oldNoRendering {
			noxflags.SetEngine(noxflags.EngineNoRendering)
		}
	})
	clientMeterRoot, quickbarControlStorage.title, inventoryWindowOwner.weaponHUD = meter, quickbar, weapon
	noxflags.UnsetEngine(noxflags.EngineNoRendering)
	*applied, *expanded = 1, 0
	requested, fps := 0, -1
	cancelled := false
	Nox_client_getRenderGUI = func() int { return requested }
	UpdateFPSCounterVisibility_4706C0 = func(show int) { fps = show }
	CancelInventoryAndSpellDrag_478000 = func() int {
		cancelled = true
		return 0
	}
	game2QuickbarTestHooks = &game2QuickbarHooks{Hidden: func(window unsafe.Pointer, hidden int32) int32 {
		if window == quickbar.C() {
			quickbar.SetHidden(hidden != 0)
			requested = 1
		}
		return 0
	}}

	SyncClientHUDVisibility_437100()
	if !meter.Flags.IsHidden() || !quickbar.Flags.IsHidden() || weapon.Flags.IsHidden() || fps != 1 || cancelled || *applied != 0 {
		t.Fatalf("HUD visibility didn't follow the callback change: meter=%v quickbar=%v weapon=%v fps=%d cancelled=%t applied=%d",
			meter.Flags, quickbar.Flags, weapon.Flags, fps, cancelled, *applied)
	}
}
