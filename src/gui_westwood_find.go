package opennox

import (
	"context"
	"errors"
	"strings"

	"github.com/opennox/libs/strman"
	"github.com/opennox/xwis"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/sound"
)

func (st *westwoodLobbyScreen) showFindPage() {
	// GAME.EXE 448730 opens wolfind.wnd with separate Find and Page views.
	const (
		findTab = 1931
		pageTab = 1932
		user    = 1933
		rooms   = 1934
		msg     = 1935
		goBtn   = 1936
		done    = 1937
		help    = 1938
		label   = 1939
	)
	dialog := st.openDialog("wolfind.wnd", findTab, pageTab, user, rooms, msg, goBtn, done, help, label)
	if dialog == nil {
		return
	}
	name, message := dialog.ChildByID(user), dialog.ChildByID(msg)
	list, action := dialog.ChildByID(rooms), dialog.ChildByID(goBtn)
	setText := func(id uint, text strman.ID, args ...any) {
		dialog.ChildByID(id).DispatchWindowMessage(&gui.StaticTextSetText{Str: westwoodChatText(text, args...), Val: -1})
	}
	var page bool
	var found string
	setMode := func(usePage bool) {
		st.cancelDialogRequest()
		page, found = usePage, ""
		list.DispatchWindowMessage(gui.AsWindowEvent(0x400F, 0, 0))
		list.Hide()
		message.Hide()
		if page {
			message.Show()
			setText(help, "WolFind.wnd:pageTitle")
			setText(label, "WolFind.wnd:Msg")
			action.DrawData().SetText(westwoodChatText("WolFind.wnd:GoPage"))
		} else {
			list.Show()
			setText(help, "WolFind.wnd:Title")
			setText(label, "WolFind.wnd:Loc")
			action.DrawData().SetText(westwoodChatText("WolFind.wnd:GoFind"))
		}
		name.Focus()
	}
	submit := func() {
		if st.request != nil {
			return
		}
		nick := strings.TrimSpace(gui.EntryFieldValue(name))
		text := strings.TrimSpace(gui.EntryFieldValue(message))
		sending := page
		if !xwis.ValidLoginName(nick) || sending && nick == "0" {
			setText(help, "Woldlgs.c:InvalidUser")
			return
		}
		if sending && text == "" {
			setText(help, "Woldlgs.c:InvalidMessage")
			return
		}
		found = ""
		list.DispatchWindowMessage(gui.AsWindowEvent(0x400F, 0, 0))
		if sending {
			setText(help, "Woldlgs.c:Paging", nick)
		} else {
			setText(help, "Woldlgs.c:Searching", nick)
		}
		var room string
		chat := st.chat
		st.run("", func(ctx context.Context) westwoodLobbyResult {
			if sending {
				return westwoodLobbyResult{err: chat.Page(ctx, nick, text)}
			}
			var err error
			room, err = chat.FindUser(ctx, nick)
			return westwoodLobbyResult{err: err}
		}, func(err error) {
			switch {
			case errors.Is(err, xwis.ErrChatUserUnavailable):
				setText(help, "Woldlgs.c:UserNotOn")
			case err != nil:
				setText(help, "Wolstate.c:UnknownResponse")
			case sending:
				setText(help, "Woldlgs.c:PageSuccess")
			default:
				for _, candidate := range st.rooms {
					if strings.EqualFold(candidate.ID, room) {
						gui.AddScrollListBoxLine(list, westwoodRoomName(candidate))
						found = candidate.ID
						setText(help, "Woldlgs.c:FindSuccess")
						return
					}
				}
				setText(help, "Woldlgs.c:UserNotOn")
			}
		})
	}
	dialog.SetMessageProc(func(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
		switch ev := ev.(type) {
		case *WindowControlMouseEnter:
			clientPlaySoundSpecial(sound.SoundShellSelect, 100)
		case *WindowControlActivated:
			clientPlaySoundSpecial(sound.SoundShellClick, 100)
			switch ev.Control.ID() {
			case findTab:
				setMode(false)
			case pageTab:
				setMode(true)
			case goBtn:
				submit()
			case done:
				st.closeDialog()
			}
		case *WindowListSelection:
			if ev.List == list && ev.RowIndex == 0 && found != "" {
				if strings.EqualFold(found, st.channel) {
					setText(help, "Woldlgs.c:AlreadyInChannel")
				} else {
					st.closeDialog()
					st.join(found)
				}
			}
		default:
			if ev.EventCode() == gui.EventEntryCommit {
				submit()
				return gui.RawEventResp(1)
			}
		}
		return nil
	})
	setMode(false)
}
