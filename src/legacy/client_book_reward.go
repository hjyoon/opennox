package legacy

import (
	"math"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func completeBookReward() {
	kind := uintptr(memmap.Uint32(0x5D4594, bookRewardKindOffset_6D3E28))
	state := clientBookStateStorage
	quickbarInsertBook45DBE0(kind, int32(state.rewardID), int32(state.rewardSlot))
	DismissBookReward_45D810()
}

func FinishBookRewardAnimation_45D870() {
	state := clientBookStateStorage
	if state.rewardActive == 0 {
		return
	}
	color := 0
	if state.rewardAbility == 1 {
		color = 3
	}
	x := server.X87TruncateSignedDWORD419A70(math.Float32frombits(state.rewardXBits))
	y := server.X87TruncateSignedDWORD419A70(math.Float32frombits(state.rewardYBits))
	dx := (memmap.Int32(0x5D4594, bookRewardTargetXOffset_6D3E20) - x) / 50
	dy := (memmap.Int32(0x5D4594, bookRewardTargetYOffset_6D3E24) - y) / 50
	for range 50 {
		radius := commonRandomIntMinMax(3, 4)
		particleY := y - commonRandomIntMinMax(0, 30)
		particleX := x + commonRandomIntMinMax(0, 30)
		createScreenParticle_431540(int32(color), particleX, particleY, 0, 0, 1, byte(radius), 0, 0, 1)
		x += dx
		y += dy
	}
	completeBookReward()
}
