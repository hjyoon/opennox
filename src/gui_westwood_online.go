package opennox

import (
	"context"
	"errors"
	"strings"
	"time"
	"unsafe"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/strman"
	"github.com/opennox/xwis"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/netstr"
	"github.com/opennox/opennox/v1/legacy"
)

const (
	westwoodOnlineState = gui.StateID(1700)
	westwoodLoginName   = 1701
	westwoodPassword    = 1702
	westwoodSaveLogin   = 1703
	westwoodRegister    = 1705
	westwoodOnlineLogin = 1706
	westwoodLoginList   = 1708
	westwoodGuestLogin  = 1712
	westwoodSavedMask   = "********"
)

// Values of the original Westwood state word at 00565408.
const (
	westwoodPhaseLogin       = 1
	westwoodPhaseDirectory   = 2
	westwoodPhaseChatConnect = 3
	westwoodPhaseSignIn      = 5
	westwoodPhaseRegister    = 6
	westwoodPhaseChat        = 7
	westwoodPhaseGames       = 8
	westwoodPhaseDisconnect  = 9
	westwoodPhaseError       = 11
)

var (
	winWestwoodOnline                *westwoodOnlineScreen
	showWestwoodLoginCallback_44A560 unsafe.Pointer
)

type westwoodOnlineScreen struct {
	root                       *gui.Window
	anim                       *gui.Anim
	name, password, save, list *gui.Window
	dialog                     *gui.Window
	profiles                   westwoodProfiles
	profilePath                string
	selected                   westwoodProfile
	useSavedPassword           bool
	temporaryLogin             bool
	attempt                    *westwoodLoginAttempt
	listServers                func(context.Context) ([]xwis.LobbyServer, error)
	authenticate               westwoodAuthenticator
	registerAccount            func(context.Context, westwoodProfile) error
}

type westwoodAuthenticator func(context.Context, xwis.LobbyServer, westwoodProfile, int, westwoodChatOptions) westwoodLoginResult

type westwoodLoginResult struct {
	client       *xwis.Client
	ladderAddr   string
	gameServices xwis.WestwoodGameServices
	err          error
}

type westwoodLoginAttempt struct {
	cancel       context.CancelFunc
	directory    <-chan westwoodServerListResult
	serverList   *westwoodServerList
	result       <-chan westwoodLoginResult
	progress     *gui.Window
	legacyDialog *gui.Window
	presented    bool
	connect      func(xwis.LobbyServer)
	finish       func(westwoodLoginResult)
}

func init() {
	showWestwoodLoginCallback_44A560 = gui.RegisterGoAnimationProc(func() int32 {
		return int32(bool2int(showWestwoodOnline()))
	})
	gui.RegisterState(westwoodOnlineState, "Westwood Online", showWestwoodOnline)
}

func showWestwoodOnline() bool {
	directLaunch := noxflags.HasGame(noxflags.GameWOLDirectLaunch)
	if directLaunch {
		// GAME.EXE 0044A56A–0044A578 restores the login's mode before showing it.
		noxflags.SetGame(noxflags.GameLobbySession)
		legacy.SetConnectionMode_43AF50(1)
	}
	changeWOLState_41E300(westwoodPhaseLogin)
	if directLaunch {
		closeWestwoodLobby()
		if st := winWestwoodOnline; st != nil {
			st.root.SetEnabled(true)
			st.enableLoginControls_44A57D()
			return finishDirectWestwoodLogin_44A8F6()
		}
	}
	// GAME.EXE 44A560 slides the stock login window down from above the screen.
	root := nox_new_window_from_file("wolapi.wnd", nil)
	if root == nil {
		return false
	}
	st := &westwoodOnlineScreen{
		root:            root,
		name:            root.ChildByID(westwoodLoginName),
		password:        root.ChildByID(westwoodPassword),
		save:            root.ChildByID(westwoodSaveLogin),
		list:            root.ChildByID(westwoodLoginList),
		profilePath:     westwoodProfilesPath(),
		listServers:     xwis.ListLobbyServers,
		authenticate:    authenticateWestwoodLogin,
		registerAccount: registerWestwoodAccount,
	}
	login := root.ChildByID(westwoodOnlineLogin)
	// GAME.EXE 0044A560 opens the login without looking up Register (1705).
	if st.name == nil || st.password == nil || st.save == nil || st.list == nil || login == nil || root.ShowModal() != 0 {
		root.Destroy()
		return false
	}
	pos, size := login.Offs(), login.Size()
	draw := *login.DrawData()
	draw.Window = root
	draw.SetTooltip(strMan, "")
	// Use the wide stock button from wolopt.wnd so Original fits on one line.
	const guestWidth = 95
	highlight := loadNamedImage_42F970("UIButtonXlgLit")
	draw.SetBackgroundImage(loadNamedImage_42F970("UIButtonXlg"))
	draw.SetDisabledImage(loadNamedImage_42F970("UIButtonXlgDis"))
	draw.SetHighlightImage(highlight)
	draw.SetSelectedImage(highlight)
	guest := gui.NewButtonRaw(root.GUI(), root, login.GetFlags(), pos.X+(size.X-guestWidth)/2, pos.Y+30, guestWidth, size.Y, &draw)
	guest.SetID(westwoodGuestLogin)
	guest.SetLocalizedText(func() string { return noxClient.language.text("Guest Login", "게스트 로그인") })
	st.profiles, _ = loadWestwoodProfiles(st.profilePath)
	westwoodScrollbar(root, st.list, 1710, 1711, 1709)
	st.refreshLogins()
	root.SetMessageProc(st.handleWestwoodLoginWindowEvent_44AB30)
	root.SetInputProc(st.key)
	st.bindLoginEntries()
	root.AddCleanup(st.release)
	st.anim = createMenuSlideAnimation_43C5B0(root, 0, 0, 0, -480, 0, 20, 0, -40)
	st.anim.StateID = westwoodOnlineState
	winWestwoodOnline = st
	noxClient.GameAddStateCode(westwoodOnlineState)
	st.enableLoginControls_44A57D()
	return !directLaunch || finishDirectWestwoodLogin_44A8F6()
}

func (st *westwoodOnlineScreen) enableLoginControls_44A57D() {
	// OptsBack.wnd draws above the login panel. GAME.EXE 44A560 enables
	// the shared buttons and then disables Options for this screen.
	setOptionsBackEnabled_4A1BE0(1)
	setOptionsButtonEnabled_4A1A40(0)
	setBackButtonLabel_4A19F0("OptsBack.wnd:Back")
	// GAME.EXE 0044A9BE hands focus to Login Name when no dialog covers it.
	if !hasModalDialog_44A4A0() {
		st.name.Focus()
	}
}

// GAME.EXE 0044A8F6 logs the lost connection before ending a direct launch.
func finishDirectWestwoodLogin_44A8F6() bool {
	if !legacy.WOLConnectionLostNotice_69F0D4() {
		return true
	}
	netstr.Log.Println(strMan.GetStringInFile("WolDisc.c:LostConnection", "wollogin.c"))
	setMenuOrHostLoopEnabled_43DDD0(0)
	nox_game_exit_xxx_43DE60()
	return false
}

// returnToWestwoodLogin_43C260 targets the login state before shutdown
// changes the WOL connection state. The visible outgoing panel starts its
// slide before the menu history is trimmed.
func (c *Client) returnToWestwoodLogin_43C260() {
	if c == nil {
		return
	}
	current := c.GameGetStateCode()
	if current == gui.StateNone {
		return
	}
	animation := gui.FindAnimForStateID(current)
	if current == client.StateServerList && noxWorldNative != nil {
		animation = noxWorldNative.anim
	}
	showAfterBrowserClose := false
	if animation != nil {
		switch {
		case current == westwoodOnlineState:
			showWestwoodOnline()
		case noxWorldNative != nil && noxWorldNative.anim == animation && animation.State() == gui.AnimOutDone:
			closeNoxWorldMenu()
			showAfterBrowserClose = true
		default:
			startWestwoodLoginReturn_43C2A7(current, animation)
		}
	}
	if !c.GamePopStateUntil(westwoodOnlineState) {
		// Direct launch may outlive the login's menu history in OpenNox.
		if !c.GamePopStateUntil(client.StateMainMenu) {
			c.GamePopStateUntil(gui.StateNone)
			c.GameAddStateCode(client.StateMainMenu)
		}
		c.GameAddStateCode(westwoodOnlineState)
	}
	if showAfterBrowserClose {
		showWestwoodOnline()
	}
}

func startWestwoodLoginReturn_43C2A7(current gui.StateID, animation *gui.Anim) {
	if st := noxWorldNative; st != nil && st.anim == animation {
		st.startSlideOut_438370(func() {
			closeNoxWorldMenu()
			showWestwoodOnline()
		})
		return
	}
	if st := winWestwoodLobby; st != nil && st.anim == animation {
		st.startSlideOut(func() { showWestwoodOnline() })
		return
	}
	if animation.SlideOutStartCallback == nil {
		return
	}
	animation.StartSlideOut()
	if gui.FindAnimForStateID(current) == animation {
		animation.AfterSlideOutCallback = showWestwoodLoginCallback_44A560
	}
}

func (st *westwoodOnlineScreen) handleWestwoodLoginWindowEvent_44AB30(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	if st.anim.State() != gui.AnimInDone || st.dialog != nil || st.attempt != nil || hasModalDialog_44A4A0() {
		return nil
	}
	switch ev := ev.(type) {
	case *WindowControlMouseEnter:
		clientPlaySoundSpecial(sound.SoundShellSelect, 100)
		return gui.RawEventResp(1)
	case *WindowControlActivated:
		switch ev.Control.ID() {
		case westwoodRegister:
			st.showWestwoodRegistration_4683B0()
		case westwoodOnlineLogin:
			st.login()
		case westwoodGuestLogin:
			st.loginAsGuest()
		case westwoodSaveLogin:
			// The checkbox toggles its bit after notifying its owner.
			if st.save.DrawData().StateFlags&4 != 0 && st.selected.Name != "" && !st.temporaryLogin {
				st.profiles.remember(st.selected, false)
				st.saveProfiles()
				st.refreshLogins()
			}
		default:
			return nil
		}
		clientPlaySoundSpecial(sound.SoundShellClick, 100)
		return gui.RawEventResp(1)
	case *WindowListSelection:
		if ev.List == st.list && ev.RowIndex < uintptr(len(st.profiles.Saved)) {
			profile := st.profiles.Saved[ev.RowIndex]
			st.profiles.Selected = profile.Name
			st.fillLogin(profile, true)
			return gui.RawEventResp(1)
		}
	}
	return nil
}

func (st *westwoodOnlineScreen) key(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	if key, ok := ev.(gui.WindowKeyPress); ok && key.Key == keybind.KeyEsc {
		if key.Pressed && !hasModalDialog_44A4A0() {
			backFromWestwoodOnline()
		}
		return gui.RawEventResp(1)
	}
	return nil
}

func (st *westwoodOnlineScreen) bindLoginEntries() {
	st.name.SetInputProc(westwoodEntryKeys(st.password))
	st.password.SetInputProc(st.handleWestwoodSavedPasswordEditEvent_44AAD0)
}

func (st *westwoodOnlineScreen) handleWestwoodSavedPasswordEditEvent_44AAD0(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	if ev.EventCode() == gui.EventKeyPress && st.useSavedPassword {
		gui.SetEntryFieldValue(win, "")
		st.selected.Token = ""
		st.useSavedPassword = false
	}
	return westwoodEntryKeys(st.name)(win, ev)
}

func westwoodEntryKeys(next *gui.Window) gui.WindowFunc {
	return func(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
		if key, ok := ev.(gui.WindowKeyPress); ok && key.Key == keybind.KeyTab {
			if key.Pressed {
				next.Focus()
			}
			return gui.RawEventResp(1)
		}
		return gui.EntryFieldProc(win, ev)
	}
}

func (st *westwoodOnlineScreen) refreshLogins() {
	st.list.DispatchWindowMessage(gui.AsWindowEvent(0x400F, 0, 0))
	for i, profile := range st.profiles.Saved {
		gui.AddScrollListBoxLine(st.list, profile.Name)
		if !st.temporaryLogin && strings.EqualFold(profile.Name, st.profiles.Selected) {
			st.list.DispatchWindowMessage(gui.AsWindowEvent(0x4013, uintptr(i), 0))
			st.fillLogin(profile, true)
		}
	}
}

func (st *westwoodOnlineScreen) fillLogin(profile westwoodProfile, saved bool) {
	st.selected = profile
	st.useSavedPassword = true
	st.temporaryLogin = !saved
	gui.SetEntryFieldValue(st.name, profile.Name)
	gui.SetEntryFieldValue(st.password, westwoodSavedMask)
	st.save.DrawData().SetStateFlags(4, saved)
}

func (st *westwoodOnlineScreen) saveProfiles() {
	if err := st.profiles.save(st.profilePath); err != nil {
		noxClient.Log.Warn("cannot save Westwood Online logins", "err", err)
	}
}

func (st *westwoodOnlineScreen) loginProfile() (westwoodProfile, bool) {
	name, password := gui.EntryFieldValue(st.name), gui.EntryFieldValue(st.password)
	if st.useSavedPassword {
		return st.selected, strings.EqualFold(name, st.selected.Name)
	}
	token, ok := xwis.PasswordToken(password)
	return westwoodProfile{Name: name, Token: token}, ok && xwis.ValidLoginName(name)
}

func (st *westwoodOnlineScreen) login() {
	profile, ok := st.loginProfile()
	if !ok {
		st.message(st.root, "Wol.c:InvalidPass")
		return
	}
	save := st.save.DrawData().StateFlags&4 != 0
	st.withCountry(func() {
		st.startLogin(profile, "", func(result westwoodLoginResult) {
			if st.profiles.remember(profile, save) {
				st.saveProfiles()
			}
			st.enterLobby(profile, result)
		})
	})
}

func (st *westwoodOnlineScreen) loginAsGuest() {
	profile := westwoodProfile{Name: xwis.NewGuestLogin()}
	st.startLogin(profile, xwis.DefaultAddress, func(result westwoodLoginResult) {
		st.enterLobby(profile, result)
	})
}

func (st *westwoodOnlineScreen) enterLobby(profile westwoodProfile, session westwoodLoginResult) {
	cli := session.client
	transferred := false
	if !st.slideOut(func() {
		transferred = true
		if !openWestwoodLobby(profile, st.profiles, st.profilePath, session) {
			closeWestwoodAccount(cli)
			showWestwoodOnline()
		}
	}) {
		closeWestwoodAccount(cli)
		return
	}
	st.root.AddCleanup(func() {
		if !transferred {
			closeWestwoodAccount(cli)
		}
	})
}

func (st *westwoodOnlineScreen) message(parent *gui.Window, id strman.ID) {
	NewDialogWindow(parent, strMan.GetStringInFile("Notice", "wollogin.c"),
		strMan.GetStringInFile(id, "wollogin.c"), gui.DialogOKButton|gui.DialogCloseOnResponse, nil, nil)
}

func (st *westwoodOnlineScreen) startLogin(profile westwoodProfile, address string, done func(westwoodLoginResult)) {
	if st.attempt != nil {
		return
	}
	attempt := &westwoodLoginAttempt{}
	showProgressDialog := func(id strman.ID) {
		NewDialogWindow(st.root, "", strMan.GetStringInFile(id, "wollogin.c"),
			gui.DialogCancelButton|gui.DialogCloseOnResponse, nil, st.cancelLogin)
		attempt.legacyDialog = activeModalDialog_69F0A4
		attempt.legacyDialog.SetInputProc(func(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
			if handled := st.handleWestwoodLoginProgressKey_467F70(win, ev); handled != nil {
				return handled
			}
			return handleModalDialogKey_449BE0(win, ev)
		})
		attempt.legacyDialog.Focus()
	}
	st.attempt = attempt
	// GAME.EXE 0044AF2A–0044AF43 leaves both panes visible and disables their controls.
	legacy.SetWOLServiceCallsDisabled_5D707C(0)
	st.root.SetEnabled(false)
	setOptionsBackEnabled_4A1BE0(0)
	attempt.connect = func(server xwis.LobbyServer) {
		changeWOLState_41E300(westwoodPhaseSignIn)
		if attempt.progress != nil {
			showWestwoodProgressStage(attempt.progress.ChildByID(westwoodProgressConnecting))
			attempt.progress.Focus()
			attempt.presented = false
		} else {
			showProgressDialog("WolProg.wnd:Connecting")
		}
		authenticate, country, options := st.authenticate, st.profiles.Country, st.profiles.Chat
		attempt.cancel, attempt.result = requestWestwoodLogin(func(ctx context.Context) westwoodLoginResult {
			return authenticate(ctx, server, profile, country, options)
		})
	}
	attempt.finish = func(result westwoodLoginResult) {
		if result.err != nil {
			st.showConnectionError(result.err)
			return
		}
		// GAME.EXE 0040CAE6 returns to the chat phase and starts the slide out.
		changeWOLState_41E300(westwoodPhaseChat)
		done(result)
	}
	if address != "" {
		attempt.progress = st.showWestwoodLoginProgress_467F30(false)
		attempt.connect(xwis.LobbyServer{Addr: address})
		return
	}
	// GAME.EXE 0044AF0E enters the directory phase before 0041DBE4 opens servlist.wnd.
	changeWOLState_41E300(westwoodPhaseDirectory)
	attempt.progress = st.showWestwoodLoginProgress_467F30(true)
	if attempt.progress == nil {
		showProgressDialog("WolProg.wnd:Checkingforupdates")
	}
	attempt.cancel, attempt.directory = requestWestwoodServerList(st.listServers)
}

func (st *westwoodOnlineScreen) chooseLoginServer(attempt *westwoodLoginAttempt, result westwoodServerListResult) {
	attempt.cancel()
	attempt.cancel, attempt.directory = nil, nil
	attempt.closeLegacyDialog()
	if result.err != nil {
		st.finishLogin(westwoodLoginResult{err: result.err})
		return
	}
	attempt.serverList = newWestwoodServerList_449530(st.cancelLogin, func(server xwis.LobbyServer) {
		closeWestwoodModal(attempt.serverList.window)
		attempt.serverList = nil
		attempt.connect(server)
	})
	if attempt.serverList == nil {
		st.cancelLogin()
		st.message(st.root, "Wol.c:Unknownerror")
		return
	}
	attempt.serverList.fill(result.servers)
}

func (attempt *westwoodLoginAttempt) closeLegacyDialog() {
	if attempt.legacyDialog != nil && attempt.legacyDialog == activeModalDialog_69F0A4 {
		dismissActiveDialog_44A400()
	}
	attempt.legacyDialog = nil
}

func (st *westwoodOnlineScreen) cancelLogin() {
	if st.attempt == nil {
		return
	}
	st.closeLoginAttempt()
	st.restoreLogin()
	disableWOLServiceCalls_40E0A0()
}

// restoreLogin re-enables the existing Login pane after 00468020 or 0041E1B0.
func (st *westwoodOnlineScreen) restoreLogin() {
	changeWOLState_41E300(westwoodPhaseLogin)
	st.root.SetEnabled(true)
	st.save.DrawData().SetStateFlags(4, false)
	st.refreshLogins()
	st.enableLoginControls_44A57D()
}

func (st *westwoodOnlineScreen) showConnectionError(err error) {
	changeWOLState_41E300(westwoodPhaseError)
	// GAME.EXE 0044AFB0 attaches authentication rejection to Login. The
	// network status path at 0041D3DC opens the same error without an owner.
	var owner *gui.Window
	if errors.Is(err, xwis.ErrLoginRejected) {
		owner = st.root
	}
	NewDialogWindow(owner, westwoodChatText("Wol.c:WolApierror"), westwoodChatText(westwoodLoginErrorID(err)),
		gui.DialogOKButton|gui.DialogCloseOnResponse, nil, nil)
	st.restoreLogin()
}

func (st *westwoodOnlineScreen) closeLoginAttempt() {
	attempt := st.attempt
	if attempt == nil {
		return
	}
	st.attempt = nil
	if attempt.cancel != nil {
		attempt.cancel()
	}
	if attempt.serverList != nil {
		closeWestwoodModal(attempt.serverList.window)
	}
	attempt.closeLegacyDialog()
	closeWestwoodModal(attempt.progress)
}

func (st *westwoodOnlineScreen) pollLogin() {
	if st == nil || st.attempt == nil {
		return
	}
	attempt := st.attempt
	if attempt.progress != nil && !attempt.presented {
		attempt.presented = true
		return
	}
	select {
	case result := <-attempt.directory:
		st.chooseLoginServer(attempt, result)
	case result := <-attempt.result:
		st.finishLogin(result)
	default:
	}
}

func (st *westwoodOnlineScreen) finishLogin(result westwoodLoginResult) {
	finish := st.attempt.finish
	st.closeLoginAttempt()
	finish(result)
}

func requestWestwoodLogin(request func(context.Context) westwoodLoginResult) (context.CancelFunc, <-chan westwoodLoginResult) {
	ctx, cancel := context.WithCancel(context.Background())
	result := make(chan westwoodLoginResult)
	go func() {
		attemptCtx, stop := context.WithTimeout(ctx, 12*time.Second)
		reply := request(attemptCtx)
		stop()
		select {
		case result <- reply:
		case <-ctx.Done():
			if reply.client != nil {
				_ = reply.client.Close()
			}
		}
	}()
	return cancel, result
}

func authenticateWestwoodLogin(ctx context.Context, server xwis.LobbyServer, profile westwoodProfile, country int, options westwoodChatOptions) westwoodLoginResult {
	var cli *xwis.Client
	var err error
	if profile.Token == "" {
		cli, err = xwis.NewGuestLobbyClient(ctx, server.Addr, profile.Name)
	} else {
		cli, err = xwis.NewAccountClientWithAddress(ctx, server.Addr, profile.Name, profile.Token)
	}
	if err != nil {
		return westwoodLoginResult{err: err}
	}
	if err := setWestwoodChatOptions(ctx, cli, country, options); err != nil {
		_ = cli.Close()
		return westwoodLoginResult{err: err}
	}
	return westwoodLoginResult{client: cli, ladderAddr: server.LadderAddr, gameServices: server.GameServices}
}

func setWestwoodChatOptions(ctx context.Context, cli *xwis.Client, country int, options westwoodChatOptions) error {
	if err := setWestwoodChatLocale(ctx, cli, country); err != nil {
		return err
	}
	return cli.Chat().SetFindPage(ctx, !options.HideFromFind, !options.IgnorePages)
}

func setWestwoodChatLocale(ctx context.Context, cli *xwis.Client, country int) error {
	if country == westwoodCountryUnknown {
		return cli.SetLocale(ctx, 0)
	}
	if country > 0 && country <= len(westwoodCountryIDs)+1 {
		return cli.SetLocale(ctx, country)
	}
	return nil
}

func closeWestwoodAccount(cli *xwis.Client) {
	if cli != nil {
		go func() { _ = cli.Close() }()
	}
}

func (st *westwoodOnlineScreen) release() {
	st.closeLoginAttempt()
	closeWestwoodModal(st.dialog)
	st.dialog = nil
	st.anim.Free()
	st.anim = nil
	if winWestwoodOnline == st {
		winWestwoodOnline = nil
	}
}

func (st *westwoodOnlineScreen) slideOut(next func()) bool {
	if st == nil || st.anim.State() != gui.AnimInDone {
		return false
	}
	st.anim.SetState(gui.AnimOut)
	gui.SetAnimGlobalState(gui.AnimOut)
	st.anim.SetDoneOut(func() {
		st.release()
		st.root.Destroy()
		next()
	})
	legacy.Nox_xxx_clientPlaySoundSpecial_452D80(sound.SoundShellSlideOut, 100)
	return true
}

func backFromWestwoodOnline() {
	st := winWestwoodOnline
	if st == nil || hasModalDialog_44A4A0() {
		return
	}
	if st.dialog != nil {
		st.dialog.DispatchInputEvent(gui.WindowKeyPress{Key: keybind.KeyEsc, Pressed: true})
		return
	}
	if st.attempt != nil {
		st.cancelLogin()
		return
	}
	if st.slideOut(func() {
		if !noxClient.GameStateSwitch() {
			noxClient.GamePopStateUntil(client.StateMainMenu)
			showMainMenuLegacy_4A1C00()
		}
	}) {
		// GAME.EXE 0043C20F pops the login before its slide has finished.
		noxClient.GamePopState()
	}
}

func openWestwoodOnlineServers() {
	changeWOLState_41E300(westwoodPhaseGames)
	legacy.SetConnectionMode_43AF50(0)
	noxServer.Announce = true
	if showServerBrowser_4379F0() == 0 && !noxClient.GameStateSwitch() {
		noxClient.GamePopStateUntil(client.StateMainMenu)
		showMainMenuLegacy_4A1C00()
	}
}
