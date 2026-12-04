package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const (
	serverAccessResourceNamesOffset_5A6350 = 127824 // GAME.EXE 0x4541FC looks up the access window file by language.
)

var serverAccessProcC, serverAccessDrawC unsafe.Pointer

func openServerAccess_4541D0(parent *gui.Window) *gui.Window {
	s := serverAccessWindows
	if s.root != nil {
		return nil
	}
	language := int(GetServer().S().Strings().Lang())
	render := GetClient().R2()
	if int32(render.FontHeight(render.GetFonts().AsFont(nil))) > 10 {
		language = 2
	}
	resource := alloc.GoString((*byte)(*memmap.PtrPtr(0x587000, uintptr(serverAccessResourceNamesOffset_5A6350+4*language))))
	initializer := serverAccessEvent
	if serverAccessProcC != nil {
		initializer = gui.WrapFuncC(serverAccessProcC)
	}
	root := Nox_new_window_from_file(resource, initializer)
	s.root = root
	if root == nil {
		return nil
	}
	if serverAccessProcC != nil {
		root.SetMessageProcC(serverAccessProcC)
	}
	render.SetTabWidth(100)
	root.SetParent(parent)
	s.closedCheckbox_6D39A4 = root.ChildByID(10102)
	s.privateCheckbox_6D39A8 = root.ChildByID(10103)
	s.passwordEntry_6D39C8 = root.ChildByID(10104)
	s.bannedUsers_6D39AC = root.ChildByID(10105)
	s.allowedUsers_6D39B0 = root.ChildByID(10109)
	s.accessNameEntry_6D39B8 = root.ChildByID(10111)
	s.addUserButton_6D39BC = root.ChildByID(10112)
	s.removeUserButton_6D39C0 = root.ChildByID(10113)
	s.restrictedClasses_6D39C4 = root.ChildByID(10123)
	s.minExperienceCheckbox_6D39CC = root.ChildByID(10125)
	s.minExperienceEntry_6D39DC = root.ChildByID(10126)
	s.maxExperienceCheckbox_6D39D0 = root.ChildByID(10127)
	s.maxExperienceEntry_6D39E0 = root.ChildByID(10128)
	s.minPingCheckbox_6D39D4 = root.ChildByID(10129)
	s.minPingEntry_6D39E4 = root.ChildByID(10130)
	s.maxPingCheckbox_6D39D8 = root.ChildByID(10131)
	s.maxPingEntry_6D39E8 = root.ChildByID(10132)
	s.maxPlayersEntry_6D39EC = root.ChildByID(10133)
	s.connectedUsers_6D39B4 = root.ChildByID(10200)
	slider, lit := Nox_xxx_gLoadImg("UISlider").C(), Nox_xxx_gLoadImg("UISliderLit").C()
	configureServerListScrollbar(root, s.allowedUsers_6D39B0, 10190, 10188, 10189, slider, lit)
	configureServerListScrollbar(root, s.bannedUsers_6D39AC, 10187, 10185, 10186, slider, lit)
	configureServerListScrollbar(root, s.connectedUsers_6D39B4, 10203, 10201, 10202, slider, lit)
	initializeServerAccessSettings()
	sizeServerAccessClassList()
	if noxflags.HasGame(noxflags.GameHost) {
		if serverAccessDrawC != nil {
			root.SetDrawC(serverAccessDrawC)
		} else {
			root.SetDraw(drawServerAccessTab)
		}
	}
	return s.root
}
