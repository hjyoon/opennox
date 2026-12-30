package legacy

import (
	"image"
	"strconv"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

const (
	inventoryImageBase          = 0
	inventoryImageIdentifyBase  = 1
	inventoryImageSharedKeyMode = 24

	inventoryExtraLivesBoundsOffset_6D4A68 = 0x6D4A68 - 0x5D4594
	inventorySharedKeyBoundsOffset_6D4A78  = 0x6D4A78 - 0x5D4594
	inventoryExtraLivesCountOffset_6D4B30  = 0x6D4B30 - 0x5D4594
)

// drawInventoryWindow_463430 draws the tray and advances its slide animation.
// GAME.EXE PE32 file offset 0x063430.
func drawInventoryWindow_463430(win *gui.Window) int {
	if parent := win.Parent(); parent != nil {
		parent.SetPos(image.Pt(0, int(int32(legacyWords.inventoryTrayOffsetY_5A83F8))))
	}
	at := win.GlobalPos()
	x, y := int32(at.X), int32(at.Y)
	render := GetClient().R2()
	render.FontHeight(nil)
	clientInventoryDrawStatusIcons(render, x+10, y+234)
	if Nox_client_inventoryAnimationState() != 0 {
		if y+163 > 0 {
			left, top := x+254, y+13
			saveRenderClip_49F7F0()
			applyCurrentRenderClip_49F6F0(left, top, 260, 150)
			switch memmap.Uint8(0x5D4594, inventoryJournalPanelOffset_6D4AA1) {
			case 0:
				drawInventoryTray(left, top)
			case 1:
				drawClientJournal_469D40(left, top, int32(legacyWords.inventoryPanelScrollY_6D7C04))
			}
			restoreRenderClip_49F860()
		}
		if inventoryOwner.interactionMode_6D4A9C == inventoryIdentifyMode {
			drawInventoryIdentify_4627F0(int(x), int(y))
			drawInventoryImage(render, inventoryImageIdentifyBase, x, y)
		} else {
			switch memmap.Uint8(0x5D4594, inventoryStatsPanelOffset_6D4AA2) {
			case 0:
				drawInventoryPlayerDoll(x, y)
				drawInventoryImage(render, inventoryImageBase, x, y)
			case 1:
				drawInventoryStats_463880(int(x), int(y))
				drawInventoryImage(render, inventoryImageIdentifyBase, x, y)
			}
			drawInventoryPlayerTitle_4636BB(render, x, y)
		}
	}
	advanceInventoryTraySlide_46370E()
	if inventoryTrayOpenOrOpening_467C80() && Nox_xxx_playerAnimCheck_4372B0() != 0 {
		CloseInventoryTray_467C10()
	}
	return 1
}

// drawInventoryPlayerTitle_4636BB draws the original WCHAR caption in a
// 196-pixel-wide box. GAME.EXE PE32 file offset 0x0636BB.
func drawInventoryPlayerTitle_4636BB(render Render2, x, y int32) {
	render.Data().SetTextColorPacked(clientRenderColors.white)
	title := memmap.PtrUint16(0x5D4594, inventoryPlayerTitleOffset_6D7C50)
	drawWrappedTextNative_43FAF0(render, nil, title, wrappedTextRect(x+13, y+17, 196, 0), noxrender.TextPlain)
}

func clientInventoryDrawStatusIcons(render Render2, x, y int32) {
	draw := func(handle noxrender.ImageHandle, x, y int32) {
		render.DrawImageAt(render.GetBag().AsImage(handle), image.Pt(int(x), int(y)))
	}
	for i := range 30 {
		if memmap.Uint32(0x5D4594, inventoryPlayerEnchantmentsOffset_6D7C20)&(uint32(1)<<i) != 0 {
			icon := Nox_xxx_spellIcon_424A90(int(server.EnchantID(i).Spell()))
			draw(noxrender.ImageHandle(icon), x, y)
			x += 35
		}
	}
	for i := range 6 {
		mask := byte(1) << i
		if ClientItemEnchantments_467430()&mask != 0 {
			draw(noxrender.ImageHandle(itemEnchantmentIconCall413420(mask)), x, y)
			x += 35
		}
	}
	if !noxflags.HasGame(noxflags.GameModeQuest) {
		return
	}
	if inventoryExtraLives != nil {
		x, y = x+6, y+5
		frames := inventoryExtraLives.Animation().Images()
		if len(frames) != 0 {
			draw(frames[gameFrame()%uint32(len(frames))], x-58, y-53)
		}
		text := "X " + strconv.Itoa(int(memmap.Int32(0x5D4594, inventoryExtraLivesCountOffset_6D4B30)))
		render.Data().SetTextColorPacked(memmap.Uint32(0x852978, defaultPaleYellowColorOffset_852978))
		render.DrawString(render.GetFonts().AsFont(inventorySmallFont_6D8068), text, image.Pt(int(x+20), int(y+9)))
		*memmap.PtrT[[4]int32](0x5D4594, inventoryExtraLivesBoundsOffset_6D4A68) = [4]int32{x - 30, y - 20, x + 30, y + 20}
	}
	if serverKeySharingMode_4BFD30() != 0 {
		x, y = x+66, y+5
		drawInventoryImage(render, inventoryImageSharedKeyMode, x-64, y-58)
		*memmap.PtrT[[4]int32](0x5D4594, inventorySharedKeyBoundsOffset_6D4A78) = [4]int32{x - 30, y - 20, x + 30, y + 20}
	}
}
