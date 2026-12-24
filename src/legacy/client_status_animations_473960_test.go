package legacy

import (
	"bytes"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestClientStatusAnimations473960ResetNativeCache(t *testing.T) {
	birds, freeBirds := alloc.NewHigh(ImageRef{RefKind: ImageRefAnimated})
	shield, freeShield := alloc.NewHigh(ImageRef{RefKind: ImageRefAnimated})
	t.Cleanup(freeBirds)
	t.Cleanup(freeShield)
	if unsafe.Sizeof(uintptr(0)) > 4 && (uintptr(birds.C()) <= 0xffffffff || uintptr(shield.C()) <= 0xffffffff) {
		t.Fatalf("expected native references above 4 GiB: %p/%p", birds, shield)
	}
	oldBirds, oldShield := confusionStatusAnimation_6E009C, sphericalShieldAnimation_6E00A0
	packed := memmap.Slice(0x5D4594, 1096452)[:16]
	before := bytes.Clone(packed)
	t.Cleanup(func() {
		confusionStatusAnimation_6E009C, sphericalShieldAnimation_6E00A0 = oldBirds, oldShield
		copy(packed, before)
	})
	for _, refs := range [][2]*ImageRef{{birds, shield}, {nil, shield}, {birds, nil}, {nil, nil}} {
		confusionStatusAnimation_6E009C, sphericalShieldAnimation_6E00A0 = refs[0], refs[1]
		for attempt := 0; attempt < 2; attempt++ {
			ClearClientStatusAnimations_473960() // Exercise repeated session cleanup.
			if got := ConfusionStatusAnimation_6E009C(); got != nil {
				t.Fatalf("first animation cache survives reset: %p", got)
			}
			if got := SphericalShieldAnimation_6E00A0(); got != nil {
				t.Fatalf("second animation cache survives reset: %p", got)
			}
			if !bytes.Equal(packed, before) {
				t.Fatal("animation cache reset changed the packed PE32 region")
			}
		}
	}
}
