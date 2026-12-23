package opennox

import (
	"image"
	"slices"
	"strings"

	noxcolor "github.com/opennox/libs/color"

	"github.com/opennox/opennox/v1/client/gui"
)

func (st *westwoodLobbyScreen) openRosterMenu_447E22(row uintptr, pos image.Point) {
	if st.rosterMenu != nil || st.chat == nil || row >= uintptr(len(st.users)) {
		return
	}
	name := st.users[row].name
	bounds := image.Rectangle{Min: st.root.GlobalPos(), Max: st.root.GlobalPos().Add(st.root.Size())}
	size := image.Pt(112, 24)
	x := min(max(pos.X-size.X/2, bounds.Min.X), max(bounds.Min.X, bounds.Max.X-size.X))
	y := min(max(pos.Y-size.Y/2, bounds.Min.Y), max(bounds.Min.Y, bounds.Max.Y-size.Y))
	g := st.root.GUI()
	menu := g.NewWindowRaw(nil, gui.StatusEnabled|gui.StatusAbove|gui.StatusNoFocus, x, y, size.X, size.Y, nil)
	if menu == nil {
		return
	}
	draw := gui.WindowData{
		Style: gui.StylePushButton, Window: menu,
		BgColorVal: noxcolor.Black.Color32(), EnColorVal: noxcolor.Gray2.Color32(),
		HlColorVal: noxcolor.White.Color32(), SelColorVal: noxcolor.Gray1.Color32(),
		TextColorVal: noxcolor.White.Color32(),
	}
	draw.SetText(westwoodChatText("WolChat.c:ignoreaction"))
	button := gui.NewButtonRaw(g, menu, gui.StatusEnabled|gui.StatusNoFocus, 0, 0, size.X, size.Y, &draw)
	if button == nil || menu.ShowModal() != 0 {
		menu.Destroy()
		return
	}
	st.rosterMenu = menu
	menu.AddCleanup(func() {
		if st.rosterMenu == menu {
			st.rosterMenu = nil
		}
	})
	menu.SetMessageProc(func(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
		if click, ok := event.(*WindowControlActivated); ok && click.Control == button {
			st.closeRosterMenu()
			st.toggleRosterIgnore_446AE0(name)
			return gui.RawEventResp(1)
		}
		return nil
	})
}

func (st *westwoodLobbyScreen) dismissRosterMenuOutside(pos image.Point) {
	if menu := st.rosterMenu; menu != nil {
		topLeft := menu.GlobalPos()
		if !pos.In(image.Rectangle{Min: topLeft, Max: topLeft.Add(menu.Size())}) {
			st.closeRosterMenu()
		}
	}
}

func (st *westwoodLobbyScreen) closeRosterMenu() {
	if menu := st.rosterMenu; menu != nil {
		st.rosterMenu = nil
		menu.Destroy()
		if st.root != nil {
			st.root.ChildByID(westwoodLobbyEntry).Focus()
		}
	}
}

func (st *westwoodLobbyScreen) toggleRosterIgnore_446AE0(name string) {
	if strings.EqualFold(name, st.profile.Name) {
		st.addChatLine(westwoodChatText("WolChat.c:cantignore"), westwoodNoticeColor)
		return
	}
	if st.chat != nil && slices.ContainsFunc(st.users, func(user westwoodRosterMember) bool { return strings.EqualFold(user.name, name) }) {
		st.chat.ToggleIgnore(name)
		st.updateChat()
	}
}
