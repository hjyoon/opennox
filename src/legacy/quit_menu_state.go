package legacy

import (
	"image"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
)

const escapeMenuStringsFile = `C:\NoxPost\src\client\Gui\guiquit.c`

var quitMenuWindow *gui.Window

func Set_nox_wnd_quitMenu_825760(win *gui.Window) {
	quitMenuWindow = win
	win.AddCleanup(func() {
		if quitMenuWindow == win {
			quitMenuWindow = nil
		}
	})
}

func Nox_gui_xxx_check_446360() int {
	if win := quitMenuWindow; win != nil {
		return int((^uint32(windowFlags46ADA0(win)) >> 4) & 1)
	}
	return 0
}

func quitMenuCanAutoSave445830() bool {
	local := AsDrawableP(*memmap.PtrPtr(0x852978, 8))
	return local != nil && local.ObjFlags&0x8000 == 0
}

func setEscapeMenuText(win *gui.Window, text *uint16) {
	win.Func94(gui.AsWindowPointerEvent(16385, unsafe.Pointer(text), 0))
}

func showEscapeSolo(menu *gui.Window) {
	setEscapeMenuText(menu.ChildByID(9003), loadLocalizedString("SoloSaveLabel", escapeMenuStringsFile))
	for _, id := range [...]uint{9001, 9002} {
		menu.ChildByID(id).Show()
	}
	for _, id := range [...]uint{9007, 9008, 9009} {
		menu.ChildByID(id).Hide()
	}
	if team := menu.ChildByID(9009); team != nil {
		p := team.Offs()
		menu.ChildByID(9004).SetPos(image.Pt(int(int32(p.X)), int(int32(p.Y))))
	}
	Sub_413A00(1)
	menu.SetSize(image.Pt(220, 285))
}

func showEscapeMultiplayer(menu *gui.Window) {
	setEscapeMenuText(menu.ChildByID(9003), loadLocalizedString("MultiplayerSaveLabel", escapeMenuStringsFile))
	for _, id := range [...]uint{9001, 9002} {
		menu.ChildByID(id).Hide()
	}
	vote := menu.ChildByID(9007)
	vote.Show()
	vote.SetEnabled(true)
	menu.ChildByID(9008).Show()

	if team := menu.ChildByID(9009); team != nil {
		team.Show()
		setEscapeMenuText(team, (*uint16)(memmap.PtrOff(0x5D4594, 825772)))
		team.SetEnabled(!noxflags.HasGame(noxflags.GameFlag15|noxflags.GameFlag16) && uint8(GetServer().S().Teams.Count()) != 0)
		p := team.Offs()
		menu.ChildByID(9004).SetPos(image.Pt(int(int32(p.X)), int(int32(p.Y)+45)))
	}

	menu.SetSize(image.Pt(220, 330))
	if noxflags.HasGame(noxflags.GameModeQuest) {
		vote.SetEnabled(false)
		menu.ChildByID(9003).SetEnabled(false)
	}
	if noxflags.HasEngine(noxflags.EngineNoRendering) {
		vote.SetEnabled(false)
		menu.ChildByID(9005).SetEnabled(false)
		menu.ChildByID(9003).SetEnabled(false)
	}
}

func Sub_445C20() {
	if windowFlags46ADA0(quitMenuWindow)&int32(gui.StatusHidden) == 0 {
		Sub_445C40()
	}
}

func Sub_445C40() {
	menu := quitMenuWindow
	if menu == nil {
		return
	}
	if !menu.GetFlags().IsHidden() {
		menu.GUI().Focus(nil)
		menu.Capture(false)
		menu.Hide()
		menu.Flags &^= gui.StatusEnabled
		Sub_413A00(0)
		return
	}
	if local := AsDrawableP(*memmap.PtrPtr(0x852978, 8)); local != nil && noxflags.HasGame(noxflags.GameModeCoop) {
		switch local.AnimInd {
		case 1, 2, 51:
			return
		}
	}
	if Sub_45D9B0() == 1 || checkPauseNative413A50() == 1 {
		return
	}
	Nox_xxx_clientPlaySoundSpecial_452D80(921, 100)
	menu.ShowModal()
	menu.Flags |= gui.StatusEnabled
	menu.Capture(true)
	if noxflags.HasGame(noxflags.GameModeCoop) {
		showEscapeSolo(menu)
	} else {
		showEscapeMultiplayer(menu)
	}
}
