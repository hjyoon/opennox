//go:build !server

package opennox

import (
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/legacy"
)

func TestIsDrawableUpdateCallback(t *testing.T) {
	for _, tc := range []struct {
		name string
		fn   unsafe.Pointer
	}{
		{"death ball", legacy.Get_nox_xxx_updDrawDBall_4CDF80()},
		{"death ball fragment", legacy.Get_sub_4CE0A0()},
		{"death ball charge", legacy.Get_nox_xxx_updDrawDBallCharge_4CE0C0()},
		{"magic", legacy.Get_nox_xxx_updDrawMagic_4CDD80()},
		{"vortex source", legacy.Get_nox_xxx_updDrawVortexSource_4CC950()},
		{"meteor", legacy.Get_sub_4CCD00()},
		{"fist", legacy.Get_nox_xxx_updDrawFist_4CCDB0()},
		{"color light", legacy.Get_nox_xxx_updDrawColorlight_4CE390()},
		{"undead killer", legacy.Get_nox_xxx_updDrawUndeadKiller_4CCCF0()},
		{"monster generator", legacy.Get_nox_xxx_updDrawMonsterGen_4BC920()},
		{"cloud", legacy.Get_nox_xxx_updDrawCloud_4CE1D0()},
		{"small cloud", legacy.Get_sub_4CE360()},
		{"linear orb", legacy.Get_sub_4CA650()},
		{"charm", legacy.Get_sub_4CD400()},
		{"titan fireball", legacy.Get_sub_4CCE70()},
		{"strong fireball", legacy.Get_sub_4CD090()},
		{"fireball", legacy.Get_sub_4CD0C0()},
		{"weak fireball", legacy.Get_sub_4CD0F0()},
		{"pitiful fireball", legacy.Get_sub_4CD120()},
		{"heal", legacy.Get_sub_4CD450()},
		{"drain mana", legacy.Get_sub_4CD690()},
		{"mana bomb charge", legacy.Get_nox_xxx_updDrawManabombCharge_4CCAC0()},
		{"teleport wake", legacy.Get_nox_xxx_updDrawTeleportWake_4CD8D0()},
		{"sparkle trail", legacy.Get_nox_xxx_updDrawSparkleTrail_4CDBF0()},
		{"magic missile", legacy.Get_nox_xxx_updDrawMagicMissile_4CD9E0()},
		{"mana bomb orb", legacy.Get_sub_4CA720()},
		{"secondary cloud", legacy.Get_sub_4CE340()},
		{"predicted linear", legacy.Get_nox_xxx_sprite_4CA540()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.fn == nil {
				t.Fatal("callback pointer is nil")
			}
			if !isDrawableUpdateCallback(tc.fn) {
				t.Fatalf("client update %p was not recognized", tc.fn)
			}
		})
	}
	if isDrawableUpdateCallback(nil) {
		t.Fatal("nil was recognized as a client update")
	}
	if isDrawableUpdateCallback(legacy.Get_nox_thing_pixie_draw()) {
		t.Fatal("Pixie draw callback was recognized as a client update")
	}
}

func TestRepairDrawableDrawCallback(t *testing.T) {
	fallback := client.ThingDrawDefault
	canonical := legacy.Get_nox_thing_pixie_draw()
	if fallback == nil || canonical == nil {
		t.Fatalf("draw callbacks are not initialized: fallback=%p canonical=%p", fallback, canonical)
	}
	vortexUpdate := legacy.Get_nox_xxx_updDrawVortexSource_4CC950()

	t.Run("update-only type", func(t *testing.T) {
		dr := &client.Drawable{DrawFuncPtr: vortexUpdate}
		repairDrawableDrawCallback(dr, &client.ObjectType{}, fallback)
		if dr.DrawFuncPtr != nil {
			t.Fatalf("draw callback = %p, want nil", dr.DrawFuncPtr)
		}
	})

	t.Run("canonical draw", func(t *testing.T) {
		dr := &client.Drawable{DrawFuncPtr: vortexUpdate}
		typ := &client.ObjectType{DrawFunc: canonical}
		repairDrawableDrawCallback(dr, typ, fallback)
		if dr.DrawFuncPtr != canonical {
			t.Fatalf("draw callback = %p, want canonical %p", dr.DrawFuncPtr, canonical)
		}
	})

	t.Run("missing type", func(t *testing.T) {
		dr := &client.Drawable{DrawFuncPtr: vortexUpdate}
		repairDrawableDrawCallback(dr, nil, fallback)
		if dr.DrawFuncPtr != fallback {
			t.Fatalf("draw callback = %p, want fallback %p", dr.DrawFuncPtr, fallback)
		}
	})

	t.Run("corrupted canonical and fallback", func(t *testing.T) {
		dr := &client.Drawable{DrawFuncPtr: vortexUpdate}
		typ := &client.ObjectType{DrawFunc: legacy.Get_nox_xxx_updDrawColorlight_4CE390()}
		repairDrawableDrawCallback(dr, typ, vortexUpdate)
		if dr.DrawFuncPtr != nil {
			t.Fatalf("draw callback = %p, want nil", dr.DrawFuncPtr)
		}
	})

	t.Run("valid draw unchanged", func(t *testing.T) {
		dr := &client.Drawable{DrawFuncPtr: canonical}
		repairDrawableDrawCallback(dr, &client.ObjectType{}, fallback)
		if dr.DrawFuncPtr != canonical {
			t.Fatalf("draw callback = %p, want original %p", dr.DrawFuncPtr, canonical)
		}
	})

	t.Run("unknown callback", func(t *testing.T) {
		unknownValue := 0
		dr := &client.Drawable{DrawFuncPtr: unsafe.Pointer(&unknownValue)}
		repairDrawableDrawCallback(dr, &client.ObjectType{DrawFunc: canonical}, fallback)
		if dr.DrawFuncPtr != canonical {
			t.Fatalf("draw callback = %p, want canonical %p", dr.DrawFuncPtr, canonical)
		}
	})

	t.Run("matches client update slot", func(t *testing.T) {
		unknownValue := 0
		unknown := unsafe.Pointer(&unknownValue)
		dr := &client.Drawable{DrawFuncPtr: unknown, ClientUpdateFuncPtr: unknown}
		repairDrawableDrawCallback(dr, &client.ObjectType{DrawFunc: canonical}, fallback)
		if dr.DrawFuncPtr != canonical {
			t.Fatalf("draw callback = %p, want canonical %p", dr.DrawFuncPtr, canonical)
		}
	})
}

func TestRepairDrawableDrawCallbackKeepsEmptySlot(t *testing.T) {
	dr := &client.Drawable{}
	typ := &client.ObjectType{DrawFunc: legacy.Get_nox_thing_pixie_draw()}
	repairDrawableDrawCallback(dr, typ, client.ThingDrawDefault)
	if dr.DrawFuncPtr != nil {
		t.Fatalf("draw callback = %p, want intentionally empty slot", dr.DrawFuncPtr)
	}
}
