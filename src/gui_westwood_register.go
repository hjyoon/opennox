package opennox

import (
	"image"
	"sort"

	"github.com/opennox/libs/strman"
	"github.com/opennox/xwis"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/sound"
)

func westwoodScrollbar(root, list *gui.Window, upID, downID, sliderID uint) {
	up, down, slider := root.ChildByID(upID), root.ChildByID(downID), root.ChildByID(sliderID)
	if up == nil || down == nil || slider == nil || slider.LastChild() == nil {
		return
	}
	thumb := slider.LastChild()
	_ = thumb.SetSize(image.Pt(16, 10))
	normal, highlight := loadNamedImage_42F970("UISlider"), loadNamedImage_42F970("UISliderLit")
	gui.SetChildButtonImages_4B5700(slider, nil, nil, normal.C(), highlight.C(), highlight.C())
	gui.AttachScrollListBoxControls(list, up, down, slider)
}

var westwoodCountryIDs = [...]strman.ID{
	"USA", "Canada", "UK", "Germany", "France", "Spain", "Netherlands", "Belgium", "Austria",
	"Switzerland", "Italy", "Denmark", "Sweden", "Norway", "Finland", "Israel", "SouthAfrica",
	"Japan", "SouthKorea", "China", "Singapore", "Taiwan", "Malaysia", "Australia", "NewZealand",
}

type westwoodCountry struct {
	id   int
	name string
}

func (st *westwoodOnlineScreen) withCountry(next func()) {
	if st.profiles.Country > 0 {
		next()
		return
	}
	st.dialog = newWestwoodCountryDialog(st.closeAccountDialog, func(country int) {
		st.profiles.Country = country
		st.saveProfiles()
		next()
	})
	if st.dialog == nil {
		st.message(st.root, "Wol.c:Unknownerror")
	}
}

func newWestwoodCountryDialog(close func(), choose func(int)) *gui.Window {
	// GAME.EXE 4B5770 centers locale.wnd and fills it with localized names.
	const localeFile = "locale.c"
	dialog := newWestwoodModal("locale.wnd", 1981, 1985)
	if dialog == nil {
		return nil
	}
	list := dialog.ChildByID(1981)
	dialog.SetPos(image.Pt(245, 163))
	westwoodScrollbar(dialog, list, 1983, 1984, 1982)
	var countries []westwoodCountry
	for i, id := range westwoodCountryIDs {
		countries = append(countries, westwoodCountry{i + 2, strMan.GetStringInFile("locale.c:"+id, localeFile)})
	}
	sort.SliceStable(countries, func(i, j int) bool { return countries[i].name < countries[j].name })
	countries = append(countries, westwoodCountry{1, strMan.GetStringInFile("locale.c:Other", localeFile)})
	for _, country := range countries {
		gui.AddScrollListBoxLine(list, country.name)
	}
	list.DispatchWindowMessage(gui.AsWindowEvent(0x4013, 0, 0))
	dialog.SetInputProc(westwoodDialogKey(close))
	dialog.SetMessageProc(func(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
		switch ev := ev.(type) {
		case *WindowControlMouseEnter:
			clientPlaySoundSpecial(sound.SoundShellSelect, 100)
		case *WindowControlActivated:
			if ev.Control.ID() == 1985 {
				i := gui.EventRespInt(list.DispatchWindowMessage(gui.AsWindowEvent(0x4014, 0, 0)))
				if i >= 0 && i < len(countries) {
					clientPlaySoundSpecial(sound.SoundShellClick, 100)
					close()
					choose(countries[i].id)
				}
			}
		}
		return nil
	})
	list.Focus()
	return dialog
}

func (st *westwoodOnlineScreen) showRegistration() {
	const (
		regOK       = 1752
		regBack     = 1753
		regAge      = 1755
		regAccount  = 1756
		regName     = 1762
		regPassword = 1763
		regVerify   = 1764
	)
	dialog := nox_new_window_from_file("wolreg.wnd", nil)
	if dialog == nil {
		st.message(st.root, "Wol.c:Unknownerror")
		return
	}
	name, password, verify := dialog.ChildByID(regName), dialog.ChildByID(regPassword), dialog.ChildByID(regVerify)
	if name == nil || password == nil || verify == nil || dialog.ShowModal() != 0 || dialog.StackPush() != 0 {
		dialog.Destroy()
		st.message(st.root, "Wol.c:Unknownerror")
		return
	}
	// XWIS creates a Nox nickname on first successful login. Use the stock
	// nickname form, with no email, date-of-birth or marketing fields.
	dialog.ChildByID(regAge).Hide()
	dialog.ChildByID(regAccount).Show()
	dialog.ChildByID(1766).Hide()
	dialog.ChildByID(1767).Hide()
	gui.SetEntryFieldValue(name, gui.EntryFieldValue(st.name))
	name.SetInputProc(westwoodEntryKeys(password))
	password.SetInputProc(westwoodEntryKeys(verify))
	verify.SetInputProc(westwoodEntryKeys(name))
	st.dialog = dialog
	dialog.SetInputProc(st.key)
	dialog.SetMessageProc(func(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
		if st.attempt != nil || hasModalDialog_44A4A0() {
			return nil
		}
		switch ev := ev.(type) {
		case *WindowControlMouseEnter:
			clientPlaySoundSpecial(sound.SoundShellSelect, 100)
		case *WindowControlActivated:
			switch ev.Control.ID() {
			case regBack:
				st.closeAccountDialog()
			case regOK:
				nick := gui.EntryFieldValue(name)
				cleartext := gui.EntryFieldValue(password)
				token, ok := xwis.PasswordToken(cleartext)
				switch {
				case !xwis.ValidLoginName(nick):
					st.message(dialog, "Wolreg.c:ErrNoNick")
				case !(nick[0] >= 'a' && nick[0] <= 'z' || nick[0] >= 'A' && nick[0] <= 'Z'):
					st.message(dialog, "Wolreg.c:ErrNickFirstLetter")
				case !ok:
					st.message(dialog, "Wolreg.c:ErrPasswordLength")
				case cleartext != gui.EntryFieldValue(verify):
					st.message(dialog, "Wolreg.c:ErrPassDontMatch")
				default:
					profile := westwoodProfile{Name: nick, Token: token}
					st.startLogin(dialog, profile, func(result westwoodLoginResult) {
						closeWestwoodAccount(result.client)
						st.closeAccountDialog()
						st.selectLogin(profile)
						st.save.DrawData().SetStateFlags(4, false)
					})
				}
			default:
				return nil
			}
			clientPlaySoundSpecial(sound.SoundShellClick, 100)
		}
		return nil
	})
	name.Focus()
}

func (st *westwoodOnlineScreen) closeAccountDialog() {
	closeWestwoodModal(st.dialog)
	st.dialog = nil
	gui.FocusMainBg()
}
