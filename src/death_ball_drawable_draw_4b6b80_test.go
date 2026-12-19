//go:build !server

package opennox

import (
	"image"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy"
)

func TestIsDrawableUpdateCallback49BD70(t *testing.T) {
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
			if !isDrawableUpdateCallback49BD70(tc.fn) {
				t.Fatalf("client update %p was not recognized", tc.fn)
			}
		})
	}
	if isDrawableUpdateCallback49BD70(nil) {
		t.Fatal("nil was recognized as a client update")
	}
	if isDrawableUpdateCallback49BD70(legacy.Get_nox_thing_pixie_draw()) {
		t.Fatal("Pixie draw callback was recognized as a client update")
	}
}

func TestRestoreDrawableDrawFunc4B6B80(t *testing.T) {
	fallback := client.ThingDrawDefault
	canonical := legacy.Get_nox_thing_pixie_draw()
	if fallback == nil || canonical == nil {
		t.Fatalf("draw callbacks are not initialized: fallback=%p canonical=%p", fallback, canonical)
	}
	vortexUpdate := legacy.Get_nox_xxx_updDrawVortexSource_4CC950()

	t.Run("update-only type", func(t *testing.T) {
		dr := &client.Drawable{DrawFuncPtr: vortexUpdate}
		if !restoreDrawableDrawFunc4B6B80(dr, &client.ObjectType{}, fallback) {
			t.Fatal("corrupted draw callback was not repaired")
		}
		if dr.DrawFuncPtr != nil {
			t.Fatalf("draw callback = %p, want nil", dr.DrawFuncPtr)
		}
	})

	t.Run("canonical draw", func(t *testing.T) {
		dr := &client.Drawable{DrawFuncPtr: vortexUpdate}
		typ := &client.ObjectType{DrawFunc: canonical}
		if !restoreDrawableDrawFunc4B6B80(dr, typ, fallback) {
			t.Fatal("corrupted draw callback was not repaired")
		}
		if dr.DrawFuncPtr != canonical {
			t.Fatalf("draw callback = %p, want canonical %p", dr.DrawFuncPtr, canonical)
		}
	})

	t.Run("missing type", func(t *testing.T) {
		dr := &client.Drawable{DrawFuncPtr: vortexUpdate}
		if !restoreDrawableDrawFunc4B6B80(dr, nil, fallback) {
			t.Fatal("corrupted draw callback was not repaired")
		}
		if dr.DrawFuncPtr != fallback {
			t.Fatalf("draw callback = %p, want fallback %p", dr.DrawFuncPtr, fallback)
		}
	})

	t.Run("corrupted canonical and fallback", func(t *testing.T) {
		dr := &client.Drawable{DrawFuncPtr: vortexUpdate}
		typ := &client.ObjectType{DrawFunc: legacy.Get_nox_xxx_updDrawColorlight_4CE390()}
		if !restoreDrawableDrawFunc4B6B80(dr, typ, vortexUpdate) {
			t.Fatal("corrupted draw callback was not repaired")
		}
		if dr.DrawFuncPtr != nil {
			t.Fatalf("draw callback = %p, want nil", dr.DrawFuncPtr)
		}
	})

	t.Run("valid draw unchanged", func(t *testing.T) {
		dr := &client.Drawable{DrawFuncPtr: canonical}
		if restoreDrawableDrawFunc4B6B80(dr, &client.ObjectType{}, fallback) {
			t.Fatal("valid draw callback was reported as repaired")
		}
		if dr.DrawFuncPtr != canonical {
			t.Fatalf("draw callback = %p, want original %p", dr.DrawFuncPtr, canonical)
		}
	})

	t.Run("unknown callback", func(t *testing.T) {
		unknownValue := 0
		dr := &client.Drawable{DrawFuncPtr: unsafe.Pointer(&unknownValue)}
		if !restoreDrawableDrawFunc4B6B80(dr, &client.ObjectType{DrawFunc: canonical}, fallback) {
			t.Fatal("unknown draw callback was not repaired")
		}
		if dr.DrawFuncPtr != canonical {
			t.Fatalf("draw callback = %p, want canonical %p", dr.DrawFuncPtr, canonical)
		}
	})

	t.Run("matches client update slot", func(t *testing.T) {
		unknownValue := 0
		unknown := unsafe.Pointer(&unknownValue)
		dr := &client.Drawable{DrawFuncPtr: unknown, ClientUpdateFuncPtr: unknown}
		if !restoreDrawableDrawFunc4B6B80(dr, &client.ObjectType{DrawFunc: canonical}, fallback) {
			t.Fatal("client-update alias was not repaired")
		}
		if dr.DrawFuncPtr != canonical {
			t.Fatalf("draw callback = %p, want canonical %p", dr.DrawFuncPtr, canonical)
		}
	})
}

func TestSparkleDrawColors4B6770(t *testing.T) {
	tests := []struct {
		name       string
		fn         unsafe.Pointer
		roll       int
		wantBright uint16
		wantDim    uint16
	}{
		{"magic bright", legacy.Get_nox_thing_magic_sparkle_draw(), 5, uint16(manaBombOrbBright4B6B80), uint16(blueSparkBright4B6880)},
		{"magic dim", legacy.Get_nox_thing_magic_sparkle_draw(), 4, uint16(blueSparkBright4B6880), uint16(blueSparkDim4B6880)},
		{"pixie bright", legacy.Get_nox_thing_pixie_dust_draw(), 5, uint16(manaBombOrbBright4B6B80), uint16(pixieSparkBright4B6770)},
		{"pixie dim", legacy.Get_nox_thing_pixie_dust_draw(), 4, uint16(pixieSparkBright4B6770), uint16(pixieSparkDim4B6770)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			bright, dim, ok := sparkleDrawColors4B6770(tc.fn, func(min, max int) int {
				calls++
				if min != 0 || max != 10 {
					t.Fatalf("random range = (%d, %d)", min, max)
				}
				return tc.roll
			})
			if !ok || uint16(bright) != tc.wantBright || uint16(dim) != tc.wantDim || calls != 1 {
				t.Fatalf("colors = %#x/%#x, ok=%t, calls=%d", bright, dim, ok, calls)
			}
		})
	}
	calls := 0
	if _, _, ok := sparkleDrawColors4B6770(nil, func(int, int) int {
		calls++
		return 0
	}); ok || calls != 0 {
		t.Fatalf("unknown callback matched or consumed randomness: ok=%t, calls=%d", ok, calls)
	}
}

func TestSparkleLifetime4B6770HighAddress(t *testing.T) {
	dr := &client.Drawable{}
	if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(unsafe.Pointer(dr)) <= uintptr(^uint32(0)) {
		t.Skipf("allocator returned a low address: %p", dr)
	}
	effect := dr.UnionSpark()
	effect.StartFrame = 100
	effect.ExpireFrame = 125
	remaining, duration, alive := sparkleLifetime4B6770(dr, 100)
	if remaining != 24 || duration != 25 || !alive {
		t.Fatalf("first frame lifetime = (%d, %d, %t)", remaining, duration, alive)
	}
	remaining, duration, alive = sparkleLifetime4B6770(dr, 124)
	if remaining != 1 || duration != 25 || !alive {
		t.Fatalf("last live frame lifetime = (%d, %d, %t)", remaining, duration, alive)
	}
	remaining, duration, alive = sparkleLifetime4B6770(dr, 125)
	if remaining != 0 || duration != 25 || alive {
		t.Fatalf("expired lifetime = (%d, %d, %t)", remaining, duration, alive)
	}
	effect.StartFrame = 200
	effect.ExpireFrame = 200
	if _, _, alive := sparkleLifetime4B6770(dr, 199); alive {
		t.Fatal("zero-duration sparkle reported alive")
	}
}

func TestPixieDrawState4B6E80HighAddress(t *testing.T) {
	dr := &client.Drawable{
		WorldPosition:     image.Pt(130, 250),
		PreviousPositionX: 90,
		PreviousPositionY: 245,
		Elevation:         10,
		SpriteZOffset:     5,
	}
	if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(unsafe.Pointer(dr)) <= uintptr(^uint32(0)) {
		t.Skipf("allocator returned a low address: %p", dr)
	}
	advancePixieZ4B6E80(dr, 49)
	if dr.Elevation != 9 {
		t.Fatalf("descending Z = %d, want 9", dr.Elevation)
	}
	advancePixieZ4B6E80(dr, 50)
	if dr.Elevation != 10 {
		t.Fatalf("ascending Z = %d, want 10", dr.Elevation)
	}
	vp := &noxrender.Viewport{
		Screen: image.Rect(10, 20, 650, 500),
		World:  image.Rect(100, 200, 740, 680),
	}
	point, tail := pixieDrawPoints4B6E80(dr, vp)
	if point != image.Pt(40, 55) || tail != image.Pt(20, 55) {
		t.Fatalf("pixie points = %v -> %v, want (40,55) -> (20,55)", point, tail)
	}
	dr.Elevation = 0
	advancePixieZ4B6E80(dr, 0)
	if dr.Elevation != 0 {
		t.Fatalf("minimum Z changed to %d", dr.Elevation)
	}
	dr.Elevation = 35
	advancePixieZ4B6E80(dr, 100)
	if dr.Elevation != 35 {
		t.Fatalf("maximum Z changed to %d", dr.Elevation)
	}
}
