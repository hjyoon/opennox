package legacy

import (
	"bytes"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestClientStatusAnimations473930NativeCache(t *testing.T) {
	birds, freeBirds := alloc.NewHigh(ImageRef{RefKind: ImageRefAnimated})
	shield, freeShield := alloc.NewHigh(ImageRef{RefKind: ImageRefAnimated})
	t.Cleanup(freeBirds)
	t.Cleanup(freeShield)
	if unsafe.Sizeof(uintptr(0)) > 4 && (uintptr(birds.C()) <= 0xffffffff || uintptr(shield.C()) <= 0xffffffff) {
		t.Fatalf("expected native animation references above 4 GiB: %p/%p", birds, shield)
	}
	oldLoad := Nox_xxx_gLoadAnim
	oldBirds, oldShield := confusionStatusAnimation_6E009C, sphericalShieldAnimation_6E00A0
	packed := memmap.Slice(0x5D4594, 1096452)[:16]
	before := bytes.Clone(packed)
	t.Cleanup(func() {
		Nox_xxx_gLoadAnim = oldLoad
		confusionStatusAnimation_6E009C, sphericalShieldAnimation_6E00A0 = oldBirds, oldShield
		copy(packed, before)
	})
	for _, refs := range [][2]*ImageRef{{birds, shield}, {shield, birds}, {nil, shield}, {birds, nil}, {nil, nil}} {
		var calls []string
		var publishedBeforeSecondLoad *ImageRef
		Nox_xxx_gLoadAnim = func(name string) *ImageRef {
			calls = append(calls, name)
			if name == "ConfusedBirdies" {
				return refs[0]
			}
			publishedBeforeSecondLoad = ConfusionStatusAnimation_6E009C()
			return refs[1]
		}
		LoadClientStatusAnimations_473930() // Exercise the startup entry used by both runtimes.
		gotBirds, gotShield := ConfusionStatusAnimation_6E009C(), SphericalShieldAnimation_6E00A0()
		if !slices.Equal(calls, []string{"ConfusedBirdies", "SphericalShieldAnim"}) {
			t.Fatalf("startup load order = %v", calls)
		}
		if gotBirds != refs[0] || gotShield != refs[1] || publishedBeforeSecondLoad != refs[0] {
			t.Fatalf("native caches = %p/%p, first published=%p; want %p/%p", gotBirds, gotShield, publishedBeforeSecondLoad, refs[0], refs[1])
		}
		if !bytes.Equal(packed, before) {
			t.Fatal("animation cache load changed the packed PE32 region")
		}
	}
}
