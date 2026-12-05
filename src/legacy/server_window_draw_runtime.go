package legacy

import (
	"image"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func configureServerListScrollbar(root, list *gui.Window, thumbID, upID, downID uint, slider, lit noxrender.ImageHandle) {
	if root == nil || list == nil {
		return
	}
	data := (*gui.ScrollListBoxData)(list.WidgetData)
	thumb, up, down := root.ChildByID(thumbID), root.ChildByID(upID), root.ChildByID(downID)
	if data == nil || thumb == nil || up == nil || down == nil {
		return
	}
	if button := thumb.LastChild(); button != nil {
		button.SizeVal = image.Pt(16, 10)
	}
	gui.SetChildButtonImages_4B5700(thumb, nil, nil, slider, lit, lit)
	thumb.DrawData().Window = list
	up.DrawData().Window = list
	down.DrawData().Window = list
	data.ScrollSlider, data.ScrollUpButton, data.ScrollDownButton = thumb.C(), up.C(), down.C()
}

func drawServerTabBackground(win *gui.Window, data *gui.WindowData, requireImage bool) int {
	pos := win.GlobalPos()
	x, y := int(int32(pos.X)), int(int32(pos.Y))
	if !win.Flags.Has(gui.StatusImage) {
		if data.BgColorVal != 0x80000000 {
			size := win.SizeVal
			GetClient().R2().DrawRectFilledAlpha(x, y, int(int32(size.X)), int(int32(size.Y)))
		}
	} else if !requireImage || data.BgImageHnd != nil {
		render := GetClient().R2()
		render.DrawImageAt(render.GetBag().AsImage(data.BgImageHnd), image.Pt(x, y))
	}
	return 1
}

func drawServerRoster_456640(win *gui.Window, draw *gui.WindowData) int {
	root := serverWindows.players
	if win == nil || draw == nil || root == nil {
		return 0
	}
	drawServerTabBackground(win, draw, true)
	if noxflags.HasGame(noxflags.GameHost) && !noxflags.HasGame(noxflags.GameClanLadder) && privateChatTeamsEnabled_40A740() == 0 {
		teams, assign := root.ChildByID(10502), root.ChildByID(10503)
		if teams == nil || assign == nil {
			return 1
		}
		if int32(ownedServerWindowEvent(teams, 16404, 0, 0)) < 0 {
			assign.SetEnabled(false)
		} else {
			players := root.ChildByID(10501)
			selected := (*int32)(alloc.PointerFromNativeWord(ownedServerWindowEvent(players, 16404, 0, 0)))
			assign.SetEnabled(selected != nil && *selected >= 0)
		}
	}
	teams := root.ChildByID(10502)
	if teams != nil && int32(ownedServerWindowEvent(teams, 16404, 0, 0)) < 0 {
		serverWindows.removeTeam.SetEnabled(false)
		serverWindows.renameTeam.SetEnabled(false)
	}
	return 1
}
