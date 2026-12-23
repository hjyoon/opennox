package opennox

import (
	"context"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/sound"
)

func (st *westwoodLobbyScreen) showOptions() {
	// GAME.EXE 449280 opens wolopt.wnd and reads the three chat flags.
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
	centerWestwoodModal(dialog)
	filter, find, page := dialog.ChildByID(filterID), dialog.ChildByID(findID), dialog.ChildByID(pageID)
	options := st.profiles.Chat
	filter.DrawData().SetStateFlags(4, options.Filter)
	find.DrawData().SetStateFlags(4, !options.HideFromFind)
	page.DrawData().SetStateFlags(4, !options.IgnorePages)
	country := st.profiles.Country
	closeLocale := func() {
		closeWestwoodModal(st.locale)
		st.locale = nil
		dialog.Focus()
	}
	dialog.SetMessageProc(func(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
		if st.locale != nil || hasModalDialog_44A4A0() {
			return nil
		}
		switch ev := ev.(type) {
		case *WindowControlMouseEnter:
			clientPlaySoundSpecial(sound.SoundShellSelect, 100)
		case *WindowControlActivated:
			clientPlaySoundSpecial(sound.SoundShellClick, 100)
			switch ev.Control.ID() {
			case okID:
				newOptions := westwoodChatOptions{
					Filter:       filter.DrawData().StateFlags&4 != 0,
					HideFromFind: find.DrawData().StateFlags&4 == 0,
					IgnorePages:  page.DrawData().StateFlags&4 == 0,
				}
				st.applyOptions(country, newOptions)
			case cancelID:
				st.closeDialog()
			case localeID:
				if st.request != nil {
					return nil
				}
				st.locale = newWestwoodCountryDialog(closeLocale, func(id int) { country = id })
				if st.locale == nil {
					st.dialogMessage("Wol.c:Unknownerror")
				}
			}
		}
		return nil
	})
	dialog.Focus()
}

func (st *westwoodLobbyScreen) applyOptions(country int, options westwoodChatOptions) {
	if st.request != nil {
		return
	}
	if country == st.profiles.Country && options == st.profiles.Chat {
		st.closeDialog()
		return
	}
	cli := st.client
	locale := 0
	if country != st.profiles.Country {
		locale = country
	}
	st.run("", func(ctx context.Context) westwoodLobbyResult {
		return westwoodLobbyResult{err: setWestwoodChatOptions(ctx, cli, locale, options)}
	}, func(err error) {
		if err != nil {
			st.dialogMessage("Wol.c:Connectionerror")
			return
		}
		st.profiles.Country, st.profiles.Chat = country, options
		if err := st.profiles.save(st.profilePath); err != nil {
			noxClient.Log.Warn("cannot save Westwood Online options", "err", err)
		}
		st.closeDialog()
	})
}
