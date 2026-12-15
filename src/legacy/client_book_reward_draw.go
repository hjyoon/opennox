package legacy

import (
	"image"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func burstBookReward(color, x, y int32) {
	for range 50 {
		interval := commonRandomIntMinMax(3, 6)
		radius := commonRandomIntMinMax(2, 5)
		vy := commonRandomIntMinMax(-10, -1)
		vx := commonRandomIntMinMax(-10, 10)
		dy := commonRandomIntMinMax(0, 30)
		dx := commonRandomIntMinMax(0, 30)
		createScreenParticle_431540(color, x+dx, y+dy, vx, vy, 1, byte(radius), byte(interval), 2, 1)
	}
	Nox_xxx_clientPlaySoundSpecial_452D80(795, 100)
	clientBookStateStorage.rewardStartTick_6D3E0C = 0
}

// GAME.EXE 0045D716 and 0045CA96 (PE32 0x05D716 and 0x05CA96) choose by width.
func bookRewardSpeedForWidth(width int32) float32 {
	switch {
	case width >= 1000:
		return 10
	case width >= 750:
		return 8
	default:
		return 6
	}
}

func advanceBookReward(position *types.Pointf) {
	velocity := &clientBookStateStorage.rewardVelocity
	position.X += velocity.X
	position.Y += velocity.Y
	route := bookRewardRoute_6D3E20()
	if float64(position.X) >= float64(route.target.x) && float64(position.Y) >= float64(route.target.y) {
		completeBookReward()
		return
	}
	segment := memmap.PtrUint32(0x5D4594, bookRewardPathSegmentOffset_6D3DF8)
	if !(position.X > bookRewardPathPoint_6D3E30(uintptr(*segment)+1).X) {
		return
	}
	*segment++
	if int32(*segment) >= int32(route.segmentCount) {
		completeBookReward()
		return
	}
	current, next := bookRewardPathPoint_6D3E30(uintptr(*segment)), bookRewardPathPoint_6D3E30(uintptr(*segment)+1)
	velocity.X = float32(next.X - current.X)
	velocity.Y = float32(next.Y - current.Y)
	server.NormalizeVector509F20(velocity)
	speed := bookRewardSpeedForWidth(clientDisplayStorageNative.width)
	velocity.X *= speed
	velocity.Y *= speed
}

func drawBookReward(win *gui.Window, _ *gui.WindowData) int {
	color := int32(0)
	if clientBookStateStorage.rewardAbility != 0 {
		color = 3
	}
	if clientBookStateStorage.rewardActive == 0 {
		return 1
	}
	if mark := uint32(clientBookStateStorage.rewardStartTick_6D3E0C); mark != 0 &&
		uint32(GetClient().GetInputSeq())-mark < 2*gameFPS() {
		return 1
	}
	pos := win.GlobalPos()
	x, y := int32(pos.X), int32(pos.Y)
	if clientBookStateStorage.rewardStartTick_6D3E0C != 0 {
		burstBookReward(color, x, y)
	}
	for range 2 {
		interval := commonRandomIntMinMax(2, 4)
		radius := commonRandomIntMinMax(1, 2)
		dy := commonRandomIntMinMax(0, 30)
		dx := commonRandomIntMinMax(0, 30)
		createScreenParticle_431540(color, x+dx, y+dy, 0, 0, 0, byte(radius), byte(interval), 1, 1)
	}
	spell := int32(clientBookStateStorage.rewardID)
	var icon noxrender.ImageHandle
	if clientBookStateStorage.rewardAbility == 1 {
		icon = AbilityIcon_425310(int(spell), 0)
	} else {
		icon = noxrender.ImageHandle(Nox_xxx_spellIcon_424A90(int(spell)))
	}
	render := GetClient().R2()
	render.DrawImageAt(render.GetBag().AsImage(icon), pos)
	position := &clientBookStateStorage.rewardPosition
	advanceBookReward(position)
	posY := server.X87TruncateSignedDWORD419A70(position.Y)
	posX := server.X87TruncateSignedDWORD419A70(position.X)
	win.SetPos(image.Pt(int(posX), int(posY)))
	return 1
}
