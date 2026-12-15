package legacy

import "github.com/opennox/opennox/v1/server"

func completeBookReward() {
	kind := uintptr(bookRewardRoute_6D3E20().kind)
	state := clientBookStateStorage
	quickbarInsertBook45DBE0(kind, int32(state.rewardID), int32(state.rewardSlot))
	DismissBookReward_45D810()
}

// FinishBookRewardAnimation_45D870 sends the reward to the quickbar.
// GAME.EXE PE32 file offset 0x05D870.
func FinishBookRewardAnimation_45D870() {
	state := clientBookStateStorage
	if state.rewardActive == 0 {
		return
	}
	color := 0
	if state.rewardAbility == 1 {
		color = 3
	}
	x := server.X87TruncateSignedDWORD419A70(state.rewardPosition.X)
	y := server.X87TruncateSignedDWORD419A70(state.rewardPosition.Y)
	target := &bookRewardRoute_6D3E20().target
	dx := (target.x - x) / 50
	dy := (target.y - y) / 50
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
