package opennox

import (
	"context"
	"errors"
	"image"
	"net"
	"sort"
	"strconv"
	"time"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/strman"
	"github.com/opennox/xwis"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy"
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

// The profile's zero value represents an unset country. Unknown sends locale 0.
const westwoodCountryUnknown = len(westwoodCountryIDs) + 2

type westwoodCountry struct {
	id   int
	name string
}

func (st *westwoodOnlineScreen) withCountry(next func()) {
	if st.profiles.Country > 0 {
		next()
		return
	}
	st.dialog = openWestwoodCountryDialog_4B5770(st.closeAccountDialog, func(country int) {
		clientPlaySoundSpecial(sound.SoundShellClick, 100)
		st.profiles.Country = country
		st.saveProfiles()
		next()
	})
	if st.dialog == nil {
		st.message(st.root, "Wol.c:Unknownerror")
	}
}

// openWestwoodCountryDialog_4B5770 centers locale.wnd and fills its country list.
func openWestwoodCountryDialog_4B5770(close func(), choose func(int)) *gui.Window {
	const localeFile = "locale.c"
	dialog := newWestwoodModal("locale.wnd", 1981, 1985)
	if dialog == nil {
		return nil
	}
	list := dialog.ChildByID(1981)
	dialog.SetPos(image.Pt(245, 163))
	westwoodScrollbar(dialog, list, 1983, 1984, 1982)
	countries := make([]westwoodCountry, 0, len(westwoodCountryIDs)+2)
	for i, id := range westwoodCountryIDs {
		countries = append(countries, westwoodCountry{i + 2, strMan.GetStringInFile("locale.c:"+id, localeFile)})
	}
	sort.SliceStable(countries, func(i, j int) bool { return countries[i].name < countries[j].name })
	countries = append(countries,
		westwoodCountry{1, strMan.GetStringInFile("locale.c:Other", localeFile)},
		westwoodCountry{westwoodCountryUnknown, strMan.GetStringInFile("locale.c:Unknown", localeFile)},
	)
	// locale.wnd provides 26 slots for a 27-entry directory.
	gui.ReserveScrollListBoxRows(list, uint16(len(countries)))
	for _, country := range countries {
		gui.AddScrollListBoxLine(list, country.name)
	}
	list.DispatchWindowMessage(gui.AsWindowEvent(gui.EventListSetSelection, 0, 0))
	dialog.SetInputProc(westwoodDialogKey(close))
	dialog.SetMessageProc(func(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
		if ev, ok := ev.(*WindowControlActivated); ok {
			if ev.Control.ID() == 1985 {
				i := gui.EventRespInt(list.DispatchWindowMessage(gui.AsWindowEvent(gui.EventListGetSelection, 0, 0)))
				if i >= 0 && i < len(countries) {
					close()
					choose(countries[i].id)
				}
			}
		}
		return nil
	})
	dialog.Focus()
	return dialog
}

const (
	registrationOK          = 1752
	registrationBack        = 1753
	registrationMessagePane = 1754
	registrationAgePane     = 1755
	registrationAccountPane = 1756
	registrationMonth       = 1758
	registrationDay         = 1759
	registrationYear        = 1760
	registrationEmail       = 1761
	registrationName        = 1762
	registrationPassword    = 1763
	registrationVerify      = 1764
	registrationParentEmail = 1765
	registrationNewsletter  = 1766
	registrationShareInfo   = 1767
	registrationMessage     = 1768
)

// Registration stages in GAME.EXE 00468649 and 004684C0.
type westwoodRegistrationStage uint8

const (
	registrationAge westwoodRegistrationStage = iota
	registrationAccount
	registrationAgeError
	registrationAccountError
	registrationConsent
	registrationComplete
)

type westwoodRegistration struct {
	online           *westwoodOnlineScreen
	window           *gui.Window
	stage            westwoodRegistrationStage
	needsParentEmail bool
}

func (st *westwoodOnlineScreen) showWestwoodRegistration_4683B0() {
	// GAME.EXE 0044AD5E opens the right-hand registration panel at 004683B0.
	window := newWestwoodModal("wolreg.wnd", registrationOK, registrationBack,
		registrationMessagePane, registrationAgePane, registrationAccountPane, registrationMessage,
		registrationEmail, registrationMonth, registrationDay, registrationYear,
		registrationName, registrationPassword, registrationVerify, registrationParentEmail,
		registrationNewsletter, registrationShareInfo)
	if window == nil {
		st.message(st.root, "Wol.c:Unknownerror")
		return
	}
	reg := &westwoodRegistration{online: st, window: window}
	st.dialog = window
	changeWOLState_41E300(westwoodPhaseRegister)
	legacy.SetWOLServiceCallsDisabled_5D707C(0)
	st.root.SetEnabled(false)
	setOptionsBackEnabled_4A1BE0(0)

	window.SetInputProc(reg.handleWestwoodRegistrationKey_468480)
	window.SetMessageProc(reg.handleWestwoodRegistrationEvent_4685D0)
	window.ChildByID(registrationAgePane).SetMessageProc(reg.handleWestwoodRegistrationEvent_4685D0)
	window.ChildByID(registrationAccountPane).SetMessageProc(reg.handleWestwoodRegistrationEvent_4685D0)
	for _, id := range []uint{registrationNewsletter, registrationShareInfo} {
		check := window.ChildByID(id).DrawData()
		check.SetStateFlags(4, true)
		check.SetTooltip(strMan, noxClient.language.text(
			"Preference for the former Westwood Online service.",
			"이전 Westwood Online 서비스의 설정입니다."))
	}
	for _, id := range []uint{registrationEmail, registrationMonth, registrationDay, registrationYear, registrationParentEmail} {
		window.ChildByID(id).DrawData().SetTooltip(strMan, noxClient.language.text(
			"Used in this form only.",
			"이 등록 화면에서만 사용합니다."))
	}
	email, month := window.ChildByID(registrationEmail), window.ChildByID(registrationMonth)
	day, year := window.ChildByID(registrationDay), window.ChildByID(registrationYear)
	email.SetInputProc(westwoodEntryKeys(month))
	month.SetInputProc(westwoodEntryKeys(day))
	day.SetInputProc(westwoodEntryKeys(year))
	year.SetInputProc(westwoodEntryKeys(email))
	name, password := window.ChildByID(registrationName), window.ChildByID(registrationPassword)
	verify, parent := window.ChildByID(registrationVerify), window.ChildByID(registrationParentEmail)
	name.SetInputProc(westwoodEntryKeys(password))
	password.SetInputProc(westwoodEntryKeys(verify))
	parent.SetInputProc(westwoodEntryKeys(name))
	reg.setStage(registrationAge)
}

// GAME.EXE 004685D0 dispatches OK and Back within wolreg.wnd.
func (reg *westwoodRegistration) handleWestwoodRegistrationEvent_4685D0(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	switch ev := ev.(type) {
	case gui.WindowFocus:
		return gui.RawEventResp(1)
	case *WindowControlMouseEnter:
		clientPlaySoundSpecial(sound.SoundShellSelect, 100)
		return gui.RawEventResp(1)
	case *WindowControlActivated:
		if reg.online.attempt != nil || hasModalDialog_44A4A0() {
			return nil
		}
		clientPlaySoundSpecial(sound.SoundShellClick, 100)
		switch ev.Control.ID() {
		case registrationBack:
			reg.backWestwoodRegistrationStage_4684C0()
		case registrationOK:
			switch reg.stage {
			case registrationAge:
				reg.submitAge()
			case registrationAccount:
				reg.submitAccount()
			case registrationComplete:
				reg.close()
			}
		}
		return gui.RawEventResp(1)
	}
	return nil
}

func (reg *westwoodRegistration) handleWestwoodRegistrationKey_468480(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	if key, ok := ev.(gui.WindowKeyPress); ok && key.Key == keybind.KeyEsc {
		if key.Pressed && !hasModalDialog_44A4A0() {
			clientPlaySoundSpecial(sound.SoundPermanentFizzle, 100) // GAME.EXE 004684A2.
			reg.backWestwoodRegistrationStage_4684C0()
		}
		return gui.RawEventResp(1)
	}
	return nil
}

func (reg *westwoodRegistration) backWestwoodRegistrationStage_4684C0() {
	if reg.online.attempt != nil {
		// A canceled registration reply must not complete a later attempt.
		reg.online.closeLoginAttempt()
		reg.window.SetEnabled(true)
	}
	switch reg.stage {
	case registrationAge, registrationConsent:
		reg.close()
	case registrationAccount, registrationAgeError:
		reg.setStage(registrationAge)
	case registrationAccountError:
		reg.setStage(registrationAccount)
	}
}

func (reg *westwoodRegistration) close() {
	st := reg.online
	changeWOLState_41E300(westwoodPhaseSignIn)
	st.closeAccountDialog()
	if reg.stage == registrationComplete {
		// GAME.EXE 004687F8 reloads the Login screen with the saved account.
		st.restoreLogin()
		return
	}
	st.root.SetEnabled(true)
	setOptionsBackEnabled_4A1BE0(1)
	// The consent screen's Back branch at 00468591 enables both shared
	// buttons. Back from the birthdate form disables Options at 00468506.
	setOptionsButtonEnabled_4A1A40(bool2int(reg.stage == registrationConsent))
	st.name.Focus()
}

func (reg *westwoodRegistration) setStage(stage westwoodRegistrationStage) {
	reg.stage = stage
	win := reg.window
	win.ChildByID(registrationAgePane).SetHidden(stage != registrationAge)
	win.ChildByID(registrationAccountPane).SetHidden(stage != registrationAccount)
	win.ChildByID(registrationMessagePane).SetHidden(stage == registrationAge || stage == registrationAccount)
	win.ChildByID(registrationOK).SetEnabled(stage != registrationConsent)
	// GAME.EXE 00468EFB removes Back on the successful confirmation.
	win.ChildByID(registrationBack).SetHidden(stage == registrationComplete)
	switch stage {
	case registrationAge:
		win.ChildByID(registrationEmail).Focus()
	case registrationAccount:
		name, parent := win.ChildByID(registrationName), win.ChildByID(registrationParentEmail)
		parent.SetHidden(!reg.needsParentEmail)
		next := name
		if reg.needsParentEmail {
			next = parent
		}
		win.ChildByID(registrationVerify).SetInputProc(westwoodEntryKeys(next))
		name.Focus()
	default:
		win.Focus()
	}
}

// GAME.EXE 00468840 displays validation and server responses in the same panel.
func (reg *westwoodRegistration) showWestwoodRegistrationMessage_468840(stage westwoodRegistrationStage, text func() string) {
	reg.window.ChildByID(registrationMessage).SetLocalizedText(text)
	reg.setStage(stage)
}

func westwoodRegistrationError(id strman.ID) string {
	return strMan.GetStringInFile(id, "wolreg.c") + " " + strMan.GetStringInFile("TryAgain", "wolreg.c")
}

func westwoodRegistrationResponseID(err error) strman.ID {
	var netError net.Error
	switch {
	case errors.Is(err, xwis.ErrLoginRejected):
		return westwoodLoginErrorID(err)
	case errors.As(err, &netError) && netError.Timeout():
		return "Wolstate.c:Timeout"
	default:
		return "Wolstate.c:NetError"
	}
}

func (reg *westwoodRegistration) submitAge() {
	win := reg.window
	age, fieldError := validateWestwoodBirthdate(time.Now(),
		gui.EntryFieldValue(win.ChildByID(registrationEmail)),
		gui.EntryFieldValue(win.ChildByID(registrationMonth)),
		gui.EntryFieldValue(win.ChildByID(registrationDay)),
		gui.EntryFieldValue(win.ChildByID(registrationYear)))
	switch {
	case fieldError != "":
		reg.showWestwoodRegistrationMessage_468840(registrationAgeError, func() string { return westwoodRegistrationError(fieldError) })
	case age < 13:
		// The former consent service at GAME.EXE 004687A5 has no XWIS equivalent.
		reg.showWestwoodRegistrationMessage_468840(registrationConsent, func() string {
			return noxClient.language.text(
				"Westwood Online's parental consent service is unavailable. Press Back to return to Login.",
				"Westwood Online 보호자 동의 서비스를 이용할 수 없습니다. 뒤로 가기를 눌러 로그인 화면으로 돌아가세요.")
		})
	default:
		reg.needsParentEmail = age < 18
		reg.setStage(registrationAccount)
	}
}

// GAME.EXE 00468BB0 checks the year length, email and date fields before
// requesting an age check. XWIS only uses the nickname and password token.
func validateWestwoodBirthdate(now time.Time, email, month, day, year string) (int, strman.ID) {
	const invalidDate = "Wolreg.c:ErrAge"
	if len(year) != 4 {
		return 0, invalidDate
	}
	if email == "" {
		return 0, "Wolreg.c:ErrEmail"
	}
	m, _ := strconv.Atoi(month)
	d, _ := strconv.Atoi(day)
	y, _ := strconv.Atoi(year)
	birth := time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.UTC)
	if y < 1 || int(birth.Month()) != m || birth.Day() != d {
		return 0, invalidDate
	}
	age := now.Year() - y
	if now.Month() < birth.Month() || (now.Month() == birth.Month() && now.Day() < d) {
		age--
	}
	if age < 0 {
		return 0, invalidDate
	}
	return age, ""
}

// GAME.EXE 00468890 validates the fields before submitting a nickname.
func (reg *westwoodRegistration) submitAccount() {
	win := reg.window
	name := gui.EntryFieldValue(win.ChildByID(registrationName))
	password := gui.EntryFieldValue(win.ChildByID(registrationPassword))
	token, validPassword := xwis.PasswordToken(password)
	var fieldError strman.ID
	switch {
	case !xwis.ValidLoginName(name):
		fieldError = "Wolreg.c:ErrNoNick"
	case name[0] >= '1' && name[0] <= '9': // GAME.EXE 00468A00
		fieldError = "Wolreg.c:ErrNickFirstLetter"
	case !validPassword:
		fieldError = "Wolreg.c:ErrPasswordLength"
	case password != gui.EntryFieldValue(win.ChildByID(registrationVerify)):
		fieldError = "Wolreg.c:ErrPassDontMatch"
	case reg.needsParentEmail && gui.EntryFieldValue(win.ChildByID(registrationParentEmail)) == "":
		fieldError = "Wolreg.c:ErrNeedParentsEmail"
	}
	if fieldError != "" {
		reg.showWestwoodRegistrationMessage_468840(registrationAccountError, func() string { return westwoodRegistrationError(fieldError) })
		return
	}
	profile := westwoodProfile{Name: name, Token: token}
	win.SetEnabled(false)
	win.Focus()
	registerAccount := reg.online.registerAccount
	cancel, result := requestWestwoodLogin(func(ctx context.Context) westwoodLoginResult {
		return westwoodLoginResult{err: registerAccount(ctx, profile)}
	})
	reg.online.attempt = &westwoodLoginAttempt{
		cancel: cancel,
		result: result,
		finish: func(result westwoodLoginResult) {
			win.SetEnabled(true)
			if result.err != nil {
				id := westwoodRegistrationResponseID(result.err)
				reg.showWestwoodRegistrationMessage_468840(registrationAccountError, func() string {
					return strMan.GetStringInFile(id, "wolreg.c")
				})
				return
			}
			// The original success callback at 0040DDD1 saves the login before OK.
			if reg.online.profiles.remember(profile, true) {
				reg.online.temporaryLogin = false
				reg.online.saveProfiles()
			} else {
				// 0041FCA0 uses slot 129 when all visible slots are occupied.
				reg.online.fillLogin(profile, false)
			}
			reg.showWestwoodRegistrationMessage_468840(registrationComplete, func() string {
				return noxClient.language.text(
					"XWIS accepted your login name and password.",
					"XWIS가 로그인 이름과 비밀번호를 확인했습니다.")
			})
		},
	}
}

func registerWestwoodAccount(ctx context.Context, profile westwoodProfile) error {
	// XWIS accepts a new nickname through the account login handshake.
	cli, err := xwis.NewAccountClient(ctx, profile.Name, profile.Token)
	if cli != nil {
		_ = cli.Close()
	}
	return err
}

func (st *westwoodOnlineScreen) closeAccountDialog() {
	closeWestwoodModal(st.dialog)
	st.dialog = nil
	gui.FocusMainBg()
}
