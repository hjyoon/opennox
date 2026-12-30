package legacy

import (
	"image"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
)

// drawDoor_4BC9E0 draws the direction frame, then any Quest lock overlay.
// GAME.EXE PE32 file offset 0x0BC9E0.
func drawDoor_4BC9E0(viewport *noxrender.Viewport, drawable *client.Drawable) int32 {
	frames := (*randomDrawRecord)(drawable.DrawData)
	if sprite, ok := frames.frameImage(uint32(drawable.AngleOrIdleState)); ok {
		drawSpriteWithWorldLight_4C4770(viewport, drawable, sprite)
	}
	overlay := drawable.UnionDoor()
	if noxflags.HasGame(noxflags.GameModeQuest) && overlay.LockOverlayState == 1 {
		drawQuestDoorLock_4BCA30(viewport, drawable, overlay)
	}
	return 1
}

// drawQuestDoorLock_4BCA30 caches and draws the lit lock for the door's angle.
// GAME.EXE PE32 file offset 0x0BCA30.
func drawQuestDoorLock_4BCA30(viewport *noxrender.Viewport, drawable *client.Drawable, overlay *client.DrawableUnionDoor) {
	// The Silver SE handle marks a populated per-door lock cache.
	if overlay.SilverLockSEImage == nil {
		overlay.SilverLockSWImage = Nox_xxx_gLoadImg("DoorLockSilverSW").C()
		overlay.SilverLockSEImage = Nox_xxx_gLoadImg("DoorLockSilverSE").C()
		overlay.GoldLockSWImage = Nox_xxx_gLoadImg("DoorLockGoldSW").C()
		overlay.GoldLockSEImage = Nox_xxx_gLoadImg("DoorLockGoldSE").C()
	}

	world := image.Pt(int(int32(drawable.WorldPosition.X)), int(int32(drawable.WorldPosition.Y)))
	screen := viewport.ToScreenPos(world)
	// GAME.EXE 004BCA95 and 004BCA98 apply the lock image's base anchor.
	lockX, lockY := int32(screen.X)-64, int32(screen.Y)-79
	light := GetClient().SampleWorldLight_469920(world)
	render := GetClient().R2()
	render.Data().SetColorMultiplication_4345F0(1)
	render.SetColorMultAndIntensityRGB(byte(light[0]), byte(light[1]), byte(light[2]))

	// 004BCAC2 reads the current direction after sampling light.
	var southwest bool
	switch drawable.AngleOrIdleState {
	case 0:
		lockX, lockY, southwest = lockX-15, lockY-20, true
	case 8:
		lockX, lockY = lockX+15, lockY-20
	case 16:
		lockX, lockY, southwest = lockX+8, lockY+2, true
	default:
		lockX, lockY = lockX-8, lockY+2
	}

	se, sw := overlay.GoldLockSEImage, overlay.GoldLockSWImage
	if overlay.LockKind == 1 {
		se, sw = overlay.SilverLockSEImage, overlay.SilverLockSWImage
	}
	sprite := se
	if southwest {
		sprite = sw
	}
	render.DrawImageAt(render.GetBag().AsImage(sprite), image.Pt(int(lockX), int(lockY)))
}
