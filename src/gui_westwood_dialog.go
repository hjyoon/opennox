package opennox

import (
	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client/gui"
)

func newWestwoodModal(file string, controls ...uint) *gui.Window {
	dialog := nox_new_window_from_file(file, nil)
	if dialog == nil {
		return nil
	}
	for _, id := range controls {
		if dialog.ChildByID(id) == nil {
			dialog.Destroy()
			return nil
		}
	}
	if dialog.ShowModal() != 0 || dialog.StackPush() != 0 {
		dialog.Destroy()
		return nil
	}
	return dialog
}

func closeWestwoodModal(dialog *gui.Window) {
	dialog.StackPop()
	dialog.Destroy()
}

func centerWestwoodModalHorizontally(dialog *gui.Window, width int) {
	pos := dialog.Offs()
	pos.X = (width - dialog.Size().X) / 2
	dialog.SetPos(pos)
}

func westwoodDialogKey(close func()) gui.WindowFunc {
	return func(_ *gui.Window, e gui.WindowEvent) gui.WindowEventResp {
		if key, ok := e.(gui.WindowKeyPress); ok && key.Key == keybind.KeyEsc {
			if key.Pressed && !hasModalDialog_44A4A0() {
				close()
			}
			return gui.RawEventResp(1)
		}
		return nil
	}
}

func (st *westwoodLobbyScreen) openDialog(file string, controls ...uint) *gui.Window {
	if st.dialog != nil || st.request != nil {
		return nil
	}
	st.closeWestwoodRosterMenu_448380()
	dialog := newWestwoodModal(file, controls...)
	if dialog == nil {
		st.dialogMessage("Wol.c:Unknownerror")
		return nil
	}
	st.dialog = dialog
	dialog.SetInputProc(westwoodDialogKey(st.closeDialog))
	return dialog
}

func (st *westwoodLobbyScreen) cancelDialogRequest() {
	if st.request != nil && st.request.dialog == st.dialog {
		st.cancelRequest()
	}
}

func (st *westwoodLobbyScreen) closeDialog() {
	if st.dialog == nil {
		return
	}
	st.cancelDialogRequest()
	findPage := st.findPage
	if findPage != nil {
		findPage.cancelRequests()
		st.findPage = nil
	}
	if st.locale != nil {
		closeWestwoodModal(st.locale)
		st.locale = nil
	}
	closeWestwoodModal(st.dialog)
	st.dialog = nil
	if findPage != nil {
		st.root.ChildByID(westwoodLobbyEntry).Focus()
	} else {
		gui.FocusMainBg()
	}
}

func (st *westwoodLobbyScreen) dialogMessage(id strman.ID) {
	parent := st.dialog
	if parent == nil {
		parent = st.root
	}
	NewDialogWindow(parent, strMan.GetStringInFile("Notice", "wollogin.c"), westwoodChatText(id),
		gui.DialogOKButton|gui.DialogCloseOnResponse, nil, nil)
}
