package opennox

import (
	"context"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/sound"
)

func (st *westwoodLobbyScreen) showWestwoodChatOptions_449280() {
	// GAME.EXE 00449280 opens wolopt.wnd and reads the three chat flags.
	const (
		filterID = 1991
		findID   = 1992
		pageID   = 1993
		okID     = 1994
		cancelID = 1995
		localeID = 1996
	)
	dialog := st.openDialog("wolopt.wnd", filterID, findID, pageID, okID, cancelID, localeID)
	if dialog == nil {
		return
	}
	centerWestwoodModalHorizontally(dialog, st.root.Size().X)
	dialog.SetInputProc(westwoodDialogKey(st.closeChatOptions))
	filter, find, page := dialog.ChildByID(filterID), dialog.ChildByID(findID), dialog.ChildByID(pageID)
	options := st.profiles.Chat
	filter.DrawData().SetStateFlags(4, options.Filter)
	find.DrawData().SetStateFlags(4, !options.HideFromFind)
	page.DrawData().SetStateFlags(4, !options.IgnorePages)
	closeLocale := func() {
		closeWestwoodModal(st.locale)
		st.locale = nil
		dialog.Focus()
	}
	dialog.SetMessageProc(func(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
		if st.locale != nil || hasModalDialog_44A4A0() {
			return nil
		}
		if ev, ok := ev.(*WindowControlActivated); ok {
			clientPlaySoundSpecial(sound.SoundButtonPress, 100)
			switch ev.Control.ID() {
			case okID:
				newOptions := westwoodChatOptions{
					Filter:       filter.DrawData().StateFlags&4 != 0,
					HideFromFind: find.DrawData().StateFlags&4 == 0,
					IgnorePages:  page.DrawData().StateFlags&4 == 0,
				}
				st.applyChatOptions(newOptions)
			case cancelID:
				st.closeChatOptions()
			case localeID:
				if st.request != nil {
					return nil
				}
				st.locale = openWestwoodCountryDialog_4B5770(closeLocale, st.applyChatLocale)
				if st.locale == nil {
					st.dialogMessage("Wol.c:Unknownerror")
				}
			}
		}
		return nil
	})
	dialog.Focus()
}

func (st *westwoodLobbyScreen) closeChatOptions() {
	st.closeDialog()
	st.root.ChildByID(westwoodLobbyEntry).Focus()
}

func (st *westwoodLobbyScreen) applyChatLocale(country int) {
	// GAME.EXE 0044945B sends the locale when the country picker closes.
	clientPlaySoundSpecial(sound.SoundButtonPress, 100)
	cli := st.client
	st.profiles.Country = country
	st.saveChatSettings()
	st.sendChatSettings(func(ctx context.Context) error {
		return setWestwoodChatLocale(ctx, cli, country)
	})
}

func (st *westwoodLobbyScreen) applyChatOptions(options westwoodChatOptions) {
	// GAME.EXE 004494A0 saves all three checkboxes and closes the options dialog.
	previous := st.profiles.Chat
	chat := st.chat
	st.profiles.Chat = options
	st.saveChatSettings()
	st.closeChatOptions()
	st.sendChatSettings(func(ctx context.Context) error {
		return chat.UpdateFindPage(ctx, !options.HideFromFind, !options.IgnorePages, !previous.IgnorePages)
	})
}

func (st *westwoodLobbyScreen) saveChatSettings() {
	if err := st.profiles.save(st.profilePath); err != nil {
		noxClient.Log.Warn("cannot save Westwood Online options", "err", err)
	}
}

func (st *westwoodLobbyScreen) sendChatSettings(send func(context.Context) error) {
	if request := st.request; request != nil {
		// A confirmed locale can still be in flight when the checkbox dialog closes.
		finish := request.finish
		request.finish = func(err error) {
			if finish != nil {
				finish(err)
			}
			if err == nil {
				st.sendChatSettings(send)
			}
		}
		return
	}
	if st.run("", func(ctx context.Context) westwoodLobbyResult {
		return westwoodLobbyResult{err: send(ctx)}
	}, func(err error) {
		if err != nil {
			st.dialogMessage("Wol.c:Connectionerror")
		}
	}) {
		// Confirmed settings outlive the dialog that edited them.
		st.request.dialog = nil
	}
}
