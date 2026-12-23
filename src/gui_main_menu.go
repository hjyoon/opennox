package opennox

import (
	"image"
	"image/color"
	"unsafe"

	"github.com/opennox/libs/client/keybind"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/input"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/mainmenu"
	"github.com/opennox/opennox/v1/legacy"
)

var (
	mainMenuWindow_713834          *gui.Window
	mainMenuTopAnimation_713840    *gui.Anim
	mainMenuBottomAnimation_71383C *gui.Anim
	mainMenuEyes                   = newMainMenuEyes()
	winCreditsNative               *gui.Window
	creditsStartTicks              uint64
)

type mainMenuEye struct {
	spec          mainmenu.EyeSpec
	image         *noxrender.Image
	hidden        bool
	phaseTicks    uint32
	blinkTicks    uint32
	blinkCooldown uint32
}

func newMainMenuEyes() []mainMenuEye {
	specs := mainmenu.EyeSpecs()
	eyes := make([]mainMenuEye, len(specs))
	for i, spec := range specs {
		eyes[i] = mainMenuEye{
			spec:          spec,
			hidden:        spec.Hidden,
			phaseTicks:    spec.InitialPhaseTicks,
			blinkTicks:    spec.InitialBlinkTicks,
			blinkCooldown: spec.InitialBlinkCooldown,
		}
	}
	return eyes
}

func loadMainMenuEyes() {
	for i := range mainMenuEyes {
		mainMenuEyes[i].image = loadNamedImage_42F970(mainMenuEyes[i].spec.Name)
	}
}

func drawMainMenuBackground_4A22A0(win *gui.Window, draw *gui.WindowData) int {
	// The original callback reads the sequence counter before drawing.
	_ = noxClient.GetInputSeq()
	pos := win.GlobalPos()
	if !win.GetFlags().Has(gui.StatusImage) {
		if draw.BgColorVal != 0x80000000 {
			noxClient.r.Data().SetColor2(draw.BackgroundColor())
			sz := win.Size()
			noxClient.r.DrawRectFilledOpaque(pos.X, pos.Y, sz.X, sz.Y, draw.BackgroundColor())
		}
	} else {
		pos = pos.Add(draw.ImagePoint())
		img := draw.BackgroundImage()
		if draw.StateFlags&2 != 0 {
			img = draw.HighlightImage()
		}
		if img != nil {
			noxClient.r.DrawImageAt(img, pos)
		}
	}

	if len(mainMenuEyes) != 0 && mainMenuEyes[0].image != nil {
		rand := noxClient.srv.Rand.Other.Int
		for i := range mainMenuEyes {
			eye := &mainMenuEyes[i]
			if eye.blinkCooldown != 0 {
				eye.blinkCooldown--
			}
			if eye.blinkTicks != 0 {
				eye.blinkTicks--
				eye.blinkCooldown = uint32(rand(60, 120))
			}
			oldPhase := eye.phaseTicks
			eye.phaseTicks--
			if oldPhase == 1 {
				if eye.hidden {
					eye.hidden = false
					eye.phaseTicks = uint32(rand(int(eye.spec.VisibleMin), int(eye.spec.VisibleMax)))
					eye.blinkCooldown = uint32(rand(60, 90))
				} else {
					eye.hidden = true
					eye.phaseTicks = uint32(rand(int(eye.spec.HiddenMin), int(eye.spec.HiddenMax)))
				}
			} else if !eye.hidden && eye.blinkCooldown == 0 && eye.blinkTicks == 0 && rand(0, 100) > 75 {
				eye.blinkTicks = uint32(rand(4, 8))
			}
		}
	}
	for i := range mainMenuEyes {
		eye := &mainMenuEyes[i]
		if !eye.hidden && eye.blinkTicks == 0 && eye.image != nil {
			noxClient.r.DrawImageAt(eye.image, image.Pt(eye.spec.X, eye.spec.Y))
		}
	}
	return 1
}

func handleMainBackgroundFocus_4A2490(window *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	switch ev.(type) {
	case gui.WindowFocus:
		return gui.RawEventResp(1)
	}
	return nil
}

func initializeOptionsBackWindow_4A1A60() bool {
	win := newWindowFromFile(noxClient.GUI, "OptsBack.wnd", handleOptionsBackEvent_4A1AA0)
	optionsBackWindow_713830 = win
	if win == nil {
		return false
	}
	win.SetInputProc(handleMenuEscape_4A18E0)
	return true
}

func handleOptionsBackEvent_4A1AA0(window *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	switch ev := ev.(type) {
	case *WindowControlMouseEnter:
		clientPlaySoundSpecial(sound.SoundShellSelect, 100)
		return gui.RawEventResp(1)
	case *WindowControlActivated:
		if gui.AnimGlobalState() != gui.AnimOut && gui.AnimGlobalState() != gui.AnimIn || soloQuestSelected_4D6F30() {
			buttonOffset := ev.Control.ID() - 151
			if buttonOffset != 0 {
				if buttonOffset == 1 {
					if noxClient.GameGetStateCode() == client.StateMainMenu {
						quitMessage := strMan.GetStringInFile("GUIQuit.c:ReallyQuitMessage", "C:\\NoxPost\\src\\client\\shell\\OptsBack.c")
						quitTitle := strMan.GetStringInFile("GUIQuit.c:ReallyQuitTitle", "C:\\NoxPost\\src\\client\\shell\\OptsBack.c")
						NewDialogWindow(optionsBackWindow_713830, quitTitle, quitMessage, 56, confirmMainMenuQuit_4A19D0, nil)
					} else {
						if noxClient.GameGetStateCode() == westwoodOnlineState {
							backFromWestwoodOnline()
							return gui.RawEventResp(1)
						}
						if soloQuestSelected_4D6F30() {
							setSoloQuestMenuRequest_4D6F90(2)
						}
						if noxClient.GameGetStateCode() == client.StateOptions {
							closeOptionsNative()
							clientPlaySoundSpecial(sound.SoundShellClick, 100)
							return gui.RawEventResp(1)
						}
						if noxClient.GameGetStateCode() == client.StateColorSelect {
							legacy.SetColorSelectionUseDefaults_4A7A60(1)
						}
						noxClient.returnToPreviousMenu_43C1E0()
					}
				}
			} else {
				if noxClient.GameGetStateCode() == client.StateColorSelect {
					legacy.SetColorSelectionUseDefaults_4A7A60(0)
				}
				noxClient.openOptionsAfterSlideOut_43C220()
			}
			clientPlaySoundSpecial(sound.SoundShellClick, 100)
			return nil
		}
		return gui.RawEventResp(1)
	}
	return nil
}

func (c *Client) loadMainMenuBackground_4A2210() int {
	menuShellActive_69B5B0 = 1
	gui.MainBg = newWindowFromFile(c.GUI, "MainBG.wnd", handleMainBackgroundFocus_4A2490)
	if !initializeOptionsBackWindow_4A1A60() {
		return 0
	}
	background := gui.MainBg.ChildByID(98)
	background.SetInputProc(handleMenuEscape_4A18E0)
	background.SetDraw(drawMainMenuBackground_4A22A0)
	loadMainMenuEyes()
	gui.FocusMainBg()
	return 1
}

func startMainMenuSlideOut_4A1D40() int {
	mainMenuTopAnimation_713840.SetState(gui.AnimOut)
	mainMenuBottomAnimation_71383C.SetState(gui.AnimOut)
	gui.SetAnimGlobalState(gui.AnimOut)
	clientPlaySoundSpecial(sound.SoundShellSlideOut, 100)
	return 1
}

func finishBriefingFadeIn_44E320() {
	c := noxClient
	legacy.BriefingWindow_69F498().Capture(false)
	c.GUI.Focus(nil)
	legacy.BriefingWindow_69F498().Hide()
	finishBriefingPlayback_450580()
	legacy.MusicModule.EndMusicOverride_43DDA0()
	legacy.SetWorldDrawSuppressed_85B7C4(0)
	if legacy.BriefingMode_450570() == legacy.BriefingModeCredits {
		if menuShellActive_69B5B0 == 1 {
			legacy.CloseBriefingWindow_4505E0()
			showMainMenuWindows_4A2500()
			clearEndingCampaignIndex_578E00()
		}
	} else if memmap.Uint8(0x5D4594, legacy.QuestBriefingPageFlagsOffset_69F96C)&0x5 != 0 {
		legacy.Nox_client_lockScreenBriefing_450160(254, 1, 2)
		return
	}
	fadeDuration := int(nox_client_getIntroScreenDuration_44E3B0())
	c.r.FadeOutScreen(fadeDuration, true, func() {
		finishBriefingPlayback_450580()
		legacy.SetBriefingActive_69F4B0(0)
		setCoopPaused_413A00(0)
	})
}

func showMainMenuWindows_4A2500() {
	setEnableFrameLimit(true)
	gui.MainBg.Show()
	mainMenuWindow_713834.Show()
	gui.FocusMainBg()
}

func hideMainMenuWindows_4A2530() {
	setEnableFrameLimit(false)
	gui.MainBg.Hide()
	mainMenuWindow_713834.Hide()
}

func showCreditsNative() bool {
	if winCreditsNative != nil && !winCreditsNative.GetFlags().Has(gui.StatusDestroyed) {
		winCreditsNative.ShowModal()
		winCreditsNative.Capture(true)
		winCreditsNative.Focus()
		return true
	}

	root := nox_new_window_from_file("Briefing.wnd", creditsWindowProc)
	if root == nil {
		return false
	}
	textWin := root.ChildByID(1010)
	if textWin == nil {
		root.Destroy()
		return false
	}

	credits := strMan.GetStringInFile("Nox:Credits", "C:\\NoxPost\\src\\client\\Gui\\GUIBrief.c")
	if credits == "" {
		credits = "NOX\n\nCredits"
	}
	textWin.DispatchWindowMessage(&gui.StaticTextSetText{Str: credits, Val: -1})
	const textWidth = 520
	textSize := noxClient.r.GetStringSizeWrapped(textWin.DrawData().Font(), credits, textWidth)
	if textSize.Y < noxClient.r.FontHeight(textWin.DrawData().Font()) {
		textSize.Y = noxClient.r.FontHeight(textWin.DrawData().Font())
	}
	textWin.SizeVal = image.Pt(textWidth, textSize.Y)
	textWin.SetPos(image.Pt((640-textWidth)/2, 480))
	textWin.SetDraw(drawCreditsNative)

	root.Flags &^= gui.StatusImage | gui.StatusNoFocus
	root.DrawData().SetBackgroundImage(nil)
	root.DrawData().SetBackgroundColor(color.Black)
	root.SetInputProc(creditsWindowProc)
	root.SetMessageProc(creditsWindowProc)
	if root.ShowModal() != 0 || !root.Capture(true) {
		root.Destroy()
		return false
	}

	winCreditsNative = root
	creditsStartTicks = platformTicks()
	root.Focus()
	legacy.MusicModule.BeginMusicOverride_43DD70(24, 50)
	hideMainMenuWindows_4A2530()
	return true
}

func drawCreditsNative(win *gui.Window, draw *gui.WindowData) int {
	elapsed := platformTicks() - creditsStartTicks
	y := 480 - int(elapsed/30)
	win.SetPos(image.Pt((640-win.Size().X)/2, y))
	return gui.StaticTextDrawNoImage(win, draw)
}

func creditsWindowProc(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	switch ev := ev.(type) {
	case gui.WindowFocus:
		return gui.RawEventResp(1)
	case gui.WindowKeyPress:
		if ev.Pressed {
			closeCreditsNative()
		}
		return gui.RawEventResp(1)
	case *gui.WindowMouseState:
		if ev.State == input.NOX_MOUSE_LEFT_DOWN || ev.State == input.NOX_MOUSE_RIGHT_DOWN {
			closeCreditsNative()
		}
		return gui.RawEventResp(1)
	}
	return nil
}

func closeCreditsNative() {
	if winCreditsNative == nil {
		return
	}
	winCreditsNative.Capture(false)
	winCreditsNative.Destroy()
	winCreditsNative = nil
	creditsStartTicks = 0
	legacy.MusicModule.EndMusicOverride_43DDA0()
	showMainMenuWindows_4A2500()
	gui.SetAnimGlobalState(gui.AnimInDone)
}

func finishMainMenuSlideOut_4A1D80() int {
	ani := *mainMenuTopAnimation_713840 // copy
	mainMenuTopAnimation_713840.Free()
	mainMenuTopAnimation_713840 = nil
	mainMenuBottomAnimation_71383C.Free()
	mainMenuBottomAnimation_71383C = nil
	mainMenuWindow_713834.Destroy()
	mainMenuWindow_713834 = nil
	ani.RunAfterSlideOut()
	return 1
}

func setMainMenuLoadingTextHiddenLegacy_4A24C0(hidden int) int {
	setMainMenuLoadingTextHidden_4A24C0(hidden != 0)
	return 1
}

func setMainMenuLoadingTextHidden_4A24C0(hidden bool) {
	loadingText := gui.MainBg.ChildByID(99)
	if hidden {
		loadingText.Hide()
	} else {
		loadingText.Show()
	}
	if !hidden {
		legacy.SetMouseSparksDisabled_43E8C0(1)
	}
}

func showMainMenuLegacy_4A1C00() int {
	if showMainMenu_4A1C00() {
		return 1
	}
	return 0
}
func showMainMenu_4A1C00() bool {
	closeWestwoodLobby()
	setSoloQuestSelection_4D6F40(false)
	setSoloQuestMenuRequest_4D6F90(0)
	noxClient.GameAddStateCode(client.StateMainMenu)
	menuWin := newWindowFromFile(noxClient.GUI, "MainMenu.wnd", handleMainMenuEvent_4A1DC0)
	if menuWin == nil {
		return false
	}
	mainMenuWindow_713834 = menuWin
	menuWin.SetInputProc(handleMenuEscape_4A18E0)
	topMenu := menuWin.ChildByID(110)
	topMenu.SetMessageProc(handleMainMenuEvent_4A1DC0)
	mainMenuTopAnimation_713840 = createMenuSlideAnimation_43C5B0(topMenu, 0, 0, 0, -270, 0, 20, 0, -40)
	if mainMenuTopAnimation_713840 == nil {
		return false
	}
	mainMenuTopAnimation_713840.StateID = client.StateMainMenu
	_ = startMainMenuSlideOut_4A1D40
	mainMenuTopAnimation_713840.SlideOutStartCallback = legacy.MainMenuSlideOutStartCallback_4A1D40()
	_ = finishMainMenuSlideOut_4A1D80
	mainMenuTopAnimation_713840.SlideOutDoneCallback = legacy.MainMenuSlideOutDoneCallback_4A1D80()
	bottomMenu := menuWin.ChildByID(120)
	bottomMenu.SetMessageProc(handleMainMenuEvent_4A1DC0)
	mainMenuBottomAnimation_71383C = createMenuSlideAnimation_43C5B0(bottomMenu, 0, 270, 0, 510, 0, -20, 0, 40)
	if mainMenuBottomAnimation_71383C == nil {
		return false
	}
	setBackButtonLabel_4A19F0("OptsBack.wnd:Quit")
	freeGameBalanceAndMonsterList_4D1650()
	playCampaignEndingMovie_578CD0()
	legacy.QueueMusicTrack_43D9B0(25, 100)
	if noxflags.HasGame(noxflags.GameWOLDirectLaunch) {
		mpBtn := menuWin.ChildByID(112)
		menuWin.DispatchWindowMessage(&WindowControlActivated{Control: mpBtn})
	}
	return true
}

func setMenuAnimationState_43BE40(state int) {
	gui.SetAnimGlobalState(gui.AnimState(state))
}

func menuAnimationState_43BE30() int {
	return int(gui.AnimGlobalState())
}

func confirmMainMenuQuit_4A19D0() {
	setMenuOrHostLoopEnabled_43DDD0(0)
	menuShellActive_69B5B0 = 0
}

func handleLegacyMenuEscape_4A18E0(window *gui.Window, event, first, second int) int {
	res := handleMenuEscape_4A18E0(window, gui.AsWindowEvent(event, uintptr(first), uintptr(second)))
	return gui.EventRespInt(res)
}

func handleMenuEscape_4A18E0(window *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	if legacy.BriefingActive_450560() != 0 {
		return gui.RawEventResp(1)
	}
	switch ev := ev.(type) {
	case gui.WindowKeyPress:
		if ev.Key != keybind.KeyEsc {
			return nil
		}
		_, transition := ev.EventArgsC()
		if uint32(transition) != gui.KeyPressWord {
			return gui.RawEventResp(1)
		}
		if gui.AnimGlobalState() != gui.AnimInDone {
			if soloQuestSelected_4D6F30() {
				setSoloQuestMenuRequest_4D6F90(2)
			}
			return gui.RawEventResp(1)
		}
		if !hasModalDialog_44A4A0() {
			if noxClient.GameGetStateCode() == client.StateServerList {
				backFromServerBrowser_4373A0()
			} else if noxClient.GameGetStateCode() == westwoodOnlineState {
				backFromWestwoodOnline()
			} else if noxClient.GameGetStateCode() == westwoodLobbyState {
				backFromWestwoodLobby()
			} else if noxClient.GameGetStateCode() == client.StateMainMenu {
				quitMessage := strMan.GetStringInFile("GUIQuit.c:ReallyQuitMessage", "C:\\NoxPost\\src\\client\\shell\\OptsBack.c")
				quitTitle := strMan.GetStringInFile("GUIQuit.c:ReallyQuitTitle", "C:\\NoxPost\\src\\client\\shell\\OptsBack.c")
				NewDialogWindow(optionsBackWindow_713830, quitTitle, quitMessage, 56, confirmMainMenuQuit_4A19D0, nil)
			} else {
				if noxClient.GameGetStateCode() == client.StateColorSelect {
					legacy.SetColorSelectionUseDefaults_4A7A60(1)
				}
				noxClient.returnToPreviousMenu_43C1E0()
			}
			if soloQuestSelected_4D6F30() {
				setSoloQuestMenuRequest_4D6F90(2)
			}
			return gui.RawEventResp(1)
		}
	}
	return nil
}

func freeGameBalanceAndMonsterList_4D1650() {
	noxServer.Balance.Free()
	legacy.FreeMonsterDefinitions_5174F0()
}

func handleMainMenuEvent_4A1DC0(window *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	switch ev := ev.(type) {
	case *WindowControlMouseEnter:
		clientPlaySoundSpecial(sound.SoundShellSelect, 100)
		return gui.RawEventResp(1)
	case *WindowControlActivated:
		if mainMenuTopAnimation_713840.State() != gui.AnimInDone && !noxflags.HasGame(noxflags.GameWOLDirectLaunch) {
			clientPlaySoundSpecial(sound.SoundShellClick, 100)
			return gui.RawEventResp(1)
		}
		switch ev.Control.ID() {
		case 111: // Solo campaign button
			noxServer.Announce = false
			if hasSoloCampaignMaps_40ABD0() {
				noxflags.SetGame(noxflags.GameModeCoop)
				noxflags.UnsetGame(noxflags.GameOnline)
				noxflags.UnsetGame(noxflags.GameNotQuest)
				noxServer.ai.setSoundFadeCutoff_501AC0(0)
				noxflags.UnsetEngine(noxflags.EngineAdmin | noxflags.EngineGodMode)
				setSoloQuestSelection_4D6F40(false)
				setSoloQuestMenuRequest_4D6F90(0)
				noxServer.setQuestModeSelection_4D6F60(0)
				legacy.SetQuestJoinSelection_4D6F80(0)
				legacy.SetFloatingPlayerTubesVisible_470AA0(0)
				legacy.SetQuickbarRestorePending_461440(0)
				startMainMenuSlideOut_4A1D40()
				legacy.Nox_xxx_cliSetMinimapZoom_472520(1110)
				if loadServerStartupData_4D1630() == 0 {
					setMenuOrHostLoopEnabled_43DDD0(0)
					menuShellActive_69B5B0 = 0
					return nil
				}
				if legacy.Nox_client_countSaveFiles_4DC550() != 0 {
					legacy.SetCharacterSelectionExtraPop_4A7A70(1)
					_ = showCharacterSelectionLegacy_4A4DB0
					mainMenuTopAnimation_713840.AfterSlideOutCallback = unsafe.Pointer(legacy.Get_nox_game_showSelChar_4A4DB0())
				} else {
					legacy.SetCharacterSelectionExtraPop_4A7A70(0)
					mainMenuTopAnimation_713840.AfterSlideOutCallback = unsafe.Pointer(legacy.Get_nox_game_showSelClass_4A4840())
				}
				clientPlaySoundSpecial(sound.SoundShellClick, 100)
			} else {
				warningText := strMan.GetStringInFile("caution", "mainmenu.c")
				warningTitle := strMan.GetStringInFile("solo", "mainmenu.c")
				NewDialogWindow(mainMenuWindow_713834, warningTitle, warningText, gui.DialogOKButton|gui.DialogCloseOnResponse, nil, nil)
				setModalDialogFont_44A360(1)
				restoreModalDialog_44A4B0()
				clientPlaySoundSpecial(sound.SoundShellClick, 100)
			}
			return gui.RawEventResp(1)
		case 112: // Multiplayer button
			// prepare to start a server
			startMainMenuSlideOut_4A1D40()
			noxflags.SetEngine(noxflags.EngineAdmin)
			noxflags.UnsetEngine(noxflags.EngineGodMode)
			noxflags.SetGame(noxflags.GameOnline)
			noxflags.SetGame(noxflags.GameNotQuest)
			noxflags.UnsetGame(noxflags.GameModeCoop)
			legacy.SetQuickbarRestorePending_461440(0)
			setSoloQuestSelection_4D6F40(false)
			setSoloQuestMenuRequest_4D6F90(0)
			noxServer.setQuestModeSelection_4D6F60(0)
			legacy.SetQuestJoinSelection_4D6F80(0)
			if minimapVisible_473670() == 0 {
				toggleMinimap_473610()
			}
			legacy.SetFloatingPlayerTubesVisible_470AA0(0)
			legacy.Nox_xxx_cliSetMinimapZoom_472520(2300)
			if loadServerStartupData_4D1630() == 0 {
				setMenuOrHostLoopEnabled_43DDD0(0)
				menuShellActive_69B5B0 = 0
				return nil
			}
			mainMenuTopAnimation_713840.AfterSlideOutCallback = legacy.GetNoxGameShowConnection4AA270()
			legacy.ResetInternetGameFlag_43AF50()
			clientPlaySoundSpecial(sound.SoundShellClick, 100)
		case 121:
			path, ok := findMovieFile_4CB230("intro.vqa")
			if !ok {
				clientPlaySoundSpecial(sound.SoundShellClick, 100)
				break
			}
			startMainMenuSlideOut_4A1D40()
			queueMovieFile_4B0300(path)
			setMovieCompletionCallback_4B0640(func() {
				noxClient.GameStateSwitch()
			})
			mainMenuTopAnimation_713840.AfterSlideOutCallback = legacy.DrawGeneralCallback_4A2200()
			clientPlaySoundSpecial(sound.SoundShellClick, 100)
			return gui.RawEventResp(1)
		case 122:
			showCreditsNative()
			ev.Control.DrawData().StateFlags &= 0xFFFFFFFD
			clientPlaySoundSpecial(sound.SoundShellClick, 100)
		case 131: // Solo Quest
			noxServer.Announce = false
			startMainMenuSlideOut_4A1D40()
			noxflags.SetEngine(noxflags.EngineAdmin)
			noxflags.UnsetEngine(noxflags.EngineGodMode)
			noxflags.SetGame(noxflags.GameOnline)
			noxflags.SetGame(noxflags.GameNotQuest)
			noxflags.UnsetGame(noxflags.GameModeCoop)
			setSoloQuestSelection_4D6F40(true)
			setSoloQuestMenuRequest_4D6F90(1)
			noxServer.nox_game_setQuestStage_4E3CD0(0)
			legacy.SetQuestMapTransitionReady_4D7440(0)
			legacy.Nox_xxx_cliSetMinimapZoom_472520(2300)
			if minimapVisible_473670() == 0 {
				toggleMinimap_473610()
			}
			legacy.SetQuickbarRestorePending_461440(0)
			if loadServerStartupData_4D1630() == 0 {
				setMenuOrHostLoopEnabled_43DDD0(0)
				menuShellActive_69B5B0 = 0
				return nil
			}
			mainMenuTopAnimation_713840.AfterSlideOutCallback = legacy.GetNoxGameShowConnection4AA270()
			legacy.ResetInternetGameFlag_43AF50()
			clientPlaySoundSpecial(sound.SoundShellClick, 100)
		default:
			clientPlaySoundSpecial(sound.SoundShellClick, 100)
		}
		return gui.RawEventResp(1)
	default:
		return nil
	}
}
