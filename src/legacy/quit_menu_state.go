package legacy

import "github.com/opennox/opennox/v1/client/gui"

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
