package legacy

import (
	"image"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/memmap"
)

const summonEffectTypeOffset_715164 = 0x715164 - 0x5D4594

type SummonCancelHooks4B7EE0 struct {
	TypeID       func(string) uint32
	First        func() *client.Drawable
	PointSpark   func(uint32, image.Point)
	DeleteChild  func(*client.Drawable)
	DeleteParent func(*client.Drawable)
}

// CancelClientSummonEffect_4B7EE0 follows the original drawable list and
// releases the first summon with the matching registered type and ID.
func CancelClientSummonEffect_4B7EE0(id uint16, hooks SummonCancelHooks4B7EE0) {
	parentType := memmap.PtrUint32(0x5D4594, summonEffectTypeOffset_715164)
	if *parentType == 0 {
		*parentType = hooks.TypeID("SummonEffect")
	}
	ResolveSummonBlueSparkType_715160(hooks.TypeID)
	for drawable := hooks.First(); drawable != nil; drawable = drawable.Next() {
		if drawable.TypeIDVal != *parentType || drawable.UnionSummon().ID != id {
			continue
		}
		hooks.PointSpark(worldWordStorage.summonBlueSparkTypeIndex_715160, drawable.WorldPosition)
		hooks.DeleteChild(drawable.UnionSummon().Child)
		hooks.DeleteParent(drawable)
		return
	}
}
