package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

var serverAccessProcC, serverAccessDrawC unsafe.Pointer

func openServerAccess(parent *gui.Window) *gui.Window {
	s := serverAccessWindows
	if s.root != nil {
		return nil
	}
	language := int(GetServer().S().Strings().Lang())
	render := GetClient().R2()
	if int32(render.FontHeight(render.GetFonts().AsFont(nil))) > 10 {
		language = 2
	}
	resource := alloc.GoString((*byte)(*memmap.PtrPtr(0x587000, uintptr(127824+4*language))))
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
		root.SetFunc94C(serverAccessProcC)
	}
	render.SetTabWidth(100)
	root.SetParent(parent)
	s.wnd_10102 = root.ChildByID(10102)
	s.wnd_10103 = root.ChildByID(10103)
	s.wnd_10104 = root.ChildByID(10104)
	s.wnd_10105 = root.ChildByID(10105)
	s.wnd_10109 = root.ChildByID(10109)
	s.wnd_10111 = root.ChildByID(10111)
	s.wnd_10112 = root.ChildByID(10112)
	s.wnd_10113 = root.ChildByID(10113)
	s.wnd_10123 = root.ChildByID(10123)
	s.wnd_10125 = root.ChildByID(10125)
	s.wnd_10126 = root.ChildByID(10126)
	s.wnd_10127 = root.ChildByID(10127)
	s.wnd_10128 = root.ChildByID(10128)
	s.wnd_10129 = root.ChildByID(10129)
	s.wnd_10130 = root.ChildByID(10130)
	s.wnd_10131 = root.ChildByID(10131)
	s.wnd_10132 = root.ChildByID(10132)
	s.wnd_10133 = root.ChildByID(10133)
	s.wnd_10200 = root.ChildByID(10200)
	slider, lit := Nox_xxx_gLoadImg("UISlider").C(), Nox_xxx_gLoadImg("UISliderLit").C()
	configureServerListScrollbar(root, s.wnd_10109, 10190, 10188, 10189, slider, lit)
	configureServerListScrollbar(root, s.wnd_10105, 10187, 10185, 10186, slider, lit)
	configureServerListScrollbar(root, s.wnd_10200, 10203, 10201, 10202, slider, lit)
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
