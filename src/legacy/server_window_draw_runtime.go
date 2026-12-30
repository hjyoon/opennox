package legacy

import (
	"image"

	noxcolor "github.com/opennox/libs/color"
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

func drawServerEquipmentFilter_453350(win *gui.Window, draw *gui.WindowData) int {
	return drawServerTabBackground(win, draw)
}

func drawServerSpellFilter_453B80(win *gui.Window, draw *gui.WindowData) int {
	return drawServerTabBackground(win, draw)
}

func drawServerTabBackground(win *gui.Window, draw *gui.WindowData) int {
	if win == nil || draw == nil {
		return 0
	}
	pos := win.GlobalPos()
	x, y := int(int32(pos.X)), int(int32(pos.Y))
	if win.Flags.Has(gui.StatusImage) {
		render := GetClient().R2()
		render.DrawImageAt(render.GetBag().AsImage(draw.BgImageHnd), image.Pt(x, y))
	} else if draw.BgColorVal != noxcolor.Transparent32RGBA5551 {
		size := win.SizeVal
		GetClient().R2().DrawRectFilledAlpha(x, y, int(int32(size.X)), int(int32(size.Y)))
	}
	return 1
}

func drawServerRoster_456640(win *gui.Window, draw *gui.WindowData) int {
	if win == nil || draw == nil || serverWindows.players == nil {
		return 0
	}
	drawServerTabBackground(win, draw)
	if noxflags.HasGame(noxflags.GameHost) && !noxflags.HasGame(noxflags.GameClanLadder) && privateChatTeamsEnabled_40A740() == 0 {
		teams := serverWindows.players.ChildByID(serverRosterTeamListID)
		if teams == nil {
			return 1
		}
		// GAME.EXE reads the live roster after each selection callback.
		var selectedPlayers *int32
		if int32(ownedServerWindowEvent(teams, gui.EventListGetSelection, 0, 0)) >= 0 {
			players := serverWindows.players.ChildByID(serverRosterPlayerListID)
			selectedPlayers = (*int32)(alloc.PointerFromNativeWord(ownedServerWindowEvent(players, gui.EventListGetSelection, 0, 0)))
		}
		if assign := serverWindows.players.ChildByID(serverRosterAssignTeamID); assign != nil {
			assign.SetEnabled(selectedPlayers != nil && *selectedPlayers >= 0)
		}
	}
	teams := serverWindows.players.ChildByID(serverRosterTeamListID)
	if teams != nil && int32(ownedServerWindowEvent(teams, gui.EventListGetSelection, 0, 0)) < 0 {
		serverWindows.joinTeam.SetEnabled(false)
		serverWindows.renameTeam.SetEnabled(false)
	}
	return 1
}
