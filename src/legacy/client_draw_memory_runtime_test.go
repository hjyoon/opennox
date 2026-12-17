package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestPlayerDrawCleanupUsesEquipmentOwners_44C7B0(t *testing.T) {
	newFrames := func() *noxrender.ImageHandle {
		frames, _ := alloc.New(noxrender.ImageHandle(nil))
		t.Cleanup(func() { alloc.TryFreePtr(unsafe.Pointer(frames)) })
		return frames
	}
	newPart := func() *client.PlayerEquipAnimation {
		part, _ := alloc.New(client.PlayerEquipAnimation{})
		t.Cleanup(func() { alloc.TryFreePtr(unsafe.Pointer(part)) })
		return part
	}
	data, _ := alloc.New(client.PlayerDrawData{})
	t.Cleanup(func() { alloc.TryFreePtr(unsafe.Pointer(data)) })
	animation := &data.Anim[len(data.Anim)-1]
	baseFrames, centerFrames := newFrames(), newFrames()
	animation.Base.Frames[0] = baseFrames
	animation.Naked, animation.Armor[0], animation.Weapon[0] = newPart(), newPart(), newPart()
	naked, armor, weapon := animation.Naked, animation.Armor[0], animation.Weapon[0]
	nakedFrames, armorFrames, weaponFrames := newFrames(), newFrames(), newFrames()
	naked.Frames[0], armor.Frames[5], weapon.Frames[8] = nakedFrames, armorFrames, weaponFrames
	weapon.Frames[4] = centerFrames

	FreeDrawDataByKind_44C650(unsafe.Pointer(data), 6)
	for _, ptr := range []unsafe.Pointer{
		unsafe.Pointer(data), unsafe.Pointer(naked), unsafe.Pointer(armor), unsafe.Pointer(weapon),
		unsafe.Pointer(nakedFrames), unsafe.Pointer(armorFrames), unsafe.Pointer(weaponFrames),
	} {
		if _, live := alloc.AllocationSize(ptr); live {
			t.Errorf("owned draw storage %p was left allocated", ptr)
		}
	}
	if _, live := alloc.AllocationSize(unsafe.Pointer(baseFrames)); !live {
		t.Error("the embedded player animation does not own frame images")
	}
	if _, live := alloc.AllocationSize(unsafe.Pointer(centerFrames)); !live {
		t.Error("the center direction slot was treated as an equipment frame owner")
	}
}
