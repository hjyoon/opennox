package legacy

import (
	"image"
	"unsafe"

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

func advanceBookReward(x, y *float32) {
	velocity := &clientBookStateStorage.rewardVelocity
	*x += velocity[0]
	*y += velocity[1]
	if float64(*x) >= float64(memmap.Int32(0x5D4594, bookRewardTargetXOffset_6D3E20)) &&
		float64(*y) >= float64(memmap.Int32(0x5D4594, bookRewardTargetYOffset_6D3E24)) {
		completeBookReward()
		return
	}
	segment := memmap.PtrUint32(0x5D4594, bookRewardPathSegmentOffset_6D3DF8)
	offset := 8 * uintptr(*segment)
	if !(*x > float32(memmap.Float32(0x5D4594, bookRewardPathPointsOffset_6D3E30+8+offset))) {
		return
	}
	*segment++
	if int32(*segment) >= memmap.Int32(0x5D4594, bookRewardPathLengthOffset_6D3E2C) {
		completeBookReward()
		return
	}
	offset = 8 * uintptr(*segment)
	velocity[0] = float32(memmap.Float32(0x5D4594, bookRewardPathPointsOffset_6D3E30+8+offset) - memmap.Float32(0x5D4594, bookRewardPathPointsOffset_6D3E30+offset))
	velocity[1] = float32(memmap.Float32(0x5D4594, bookRewardPathPointsOffset_6D3E30+12+offset) - memmap.Float32(0x5D4594, bookRewardPathPointsOffset_6D3E30+4+offset))
	server.NormalizeVector509F20((*types.Pointf)(unsafe.Pointer(velocity)))
	speed := float32(10)
	if clientDisplayStorageNative.width < 1000 {
		speed = 8
		if clientDisplayStorageNative.width < 750 {
			speed = 6
		}
	}
	velocity[0] *= speed
	velocity[1] *= speed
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
	px := (*float32)(unsafe.Pointer(&clientBookStateStorage.rewardXBits))
	py := (*float32)(unsafe.Pointer(&clientBookStateStorage.rewardYBits))
	advanceBookReward(px, py)
	posY := server.X87TruncateSignedDWORD419A70(*py)
	posX := server.X87TruncateSignedDWORD419A70(*px)
	win.SetPos(image.Pt(int(posX), int(posY)))
	return 1
}
