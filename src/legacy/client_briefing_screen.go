package legacy

import (
	"fmt"
	"image"
	"unsafe"

	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const briefingStringsFile = `C:\NoxPost\src\client\Gui\GUIBrief.c`

const (
	questBriefingPageScore        = 0x01
	questBriefingPageStage        = 0x02
	questBriefingPageInstructions = 0x04
)

const (
	// GAME.EXE 00450587 sets this word after stopping the briefing narration.
	BriefingReadyToFinishOffset_69F97C = 832488
	// GAME.EXE 00450525 and 0045052A store both clock words.
	BriefingPlaybackStartedAtOffset_69F4D0 = 0x69F4D0 - 0x5D4594
	// GAME.EXE 0044E630 checks this word before accepting briefing input.
	briefingInputEnabledOffset_69F4A4 = 831248

	briefingScrollStopYOffset_69F4C4    = 831280 // GAME.EXE 0045045B stores the resting text Y.
	briefingPanelXOffset_69F4C8         = 831284 // GAME.EXE 0044E57F stores the horizontal panel origin.
	briefingPanelYOffset_69F4CC         = 831288 // GAME.EXE 0044E597 stores the vertical panel origin.
	questWinStageOffset_69F490          = 831228 // GAME.EXE 0045079E stores the stage in the score packet.
	questWinTotalSecretsOffset_69F8F8   = 832356 // GAME.EXE 00450794 stores the total secrets in the score packet.
	questBriefingImageOffset_69F960     = 832460 // GAME.EXE 00450AE5 stores the stage briefing image.
	questBriefingTextOffset_69F964      = 832464 // GAME.EXE 00450AF4 stores the stage briefing text.
	questBriefingStageOffset_69F968     = 832468 // GAME.EXE 00450B04 stores the stage number for the briefing.
	QuestBriefingPageFlagsOffset_69F96C = 832472 // GAME.EXE 0044E73B reads the Quest page flags for drawing.
)

type game2BriefingHooks struct {
	Thing        func(int32) unsafe.Pointer
	Image        func(string) unsafe.Pointer
	DeleteSprite func(unsafe.Pointer) int32
}

var game2BriefingTestHooks *game2BriefingHooks

var briefingWindowCallbacks struct {
	focus, input, draw, drawDone unsafe.Pointer
}

func loadBriefingImage(name string) unsafe.Pointer {
	if h := game2BriefingTestHooks; h != nil && h.Image != nil {
		return h.Image(name)
	}
	return unsafe.Pointer(Nox_xxx_gLoadImg(name).C())
}

func loadBriefingTextVariant(key string, offset uintptr) *uint16 {
	variant, _ := GetServer().S().Strings().GetVariantInFile(strman.ID(key), briefingStringsFile)
	text := alloc.InternCString16(variant.Str)
	*memmap.PtrPtr(0x5D4594, offset) = unsafe.Pointer(text)
	*memmap.PtrPtr(0x5D4594, offset+4) = unsafe.Pointer(alloc.InternCString(variant.Str2))
	return text
}

func loadChapterBriefing(name string, offset uintptr, sound uint32, loadArt bool) {
	if loadArt {
		*memmap.PtrPtr(0x5D4594, offset) = loadBriefingImage(name)
	}
	loadBriefingTextVariant("Briefing:"+name, offset+4)
	if loadArt {
		*memmap.PtrUint32(0x5D4594, offset+12) = sound
	}
}

func loadBriefingResources(loadArt bool) *uint16 {
	for chapter := 1; chapter <= 11; chapter++ {
		for class := range 3 {
			className := alloc.GoString((*byte)(*memmap.PtrPtr(0x587000, 122944+4*uintptr(class))))
			sound := uint32(chapter + 2)
			switch chapter {
			case 1:
				sound = 1
			case 2:
				sound = [...]uint32{4, 2, 3}[class]
			}
			offset := 831300 + 32*uintptr(11*class+chapter-1)
			loadChapterBriefing(fmt.Sprintf("%sChapterBegin%d", className, chapter), offset, sound, loadArt)
			loadChapterBriefing(fmt.Sprintf("%sChapterLoss%d", className, chapter), offset+16, sound, loadArt)
		}
	}
	if loadArt {
		*memmap.PtrPtr(0x5D4594, 831264) = loadBriefingImage("CreditsImage")
	}
	return loadBriefingTextVariant("Nox:Credits", 831268)
}

// RefreshLocalizedBriefing updates the cached chapters and the open campaign page.
func RefreshLocalizedBriefing() {
	state := briefingStorage
	if state.panel == nil {
		return
	}
	loadBriefingResources(false)
	if state.active == 0 || state.textSlot == 0 {
		return
	}
	textWin := legacyWindowChildByID(state.panel, 1010)
	if textWin == nil || textWin.WidgetData == nil {
		return
	}
	setBriefingText(textWin, *memmap.PtrPtr(0x5D4594, state.textSlot))
	if state.mode != BriefingModeCredits {
		state.dialogPath = (*byte)(*memmap.PtrPtr(0x5D4594, state.textSlot+4))
	}
	layoutClientBriefingText(textWin, state.mode == BriefingModeCredits)
}

func briefingScrollY_69F4C0() *float32 {
	return (*float32)(unsafe.Pointer(&legacyAddressableWords.briefingScrollYBits_69F4C0))
}

func CreateBriefingWindow_44E560() unsafe.Pointer {
	return createClientBriefing().C()
}

func createClientBriefing() *gui.Window {
	width, height := clientDisplayStorageNative.width, clientDisplayStorageNative.height
	x, y := (width-640)/2, (height-480)/2
	*memmap.PtrInt32(0x5D4594, briefingPanelXOffset_69F4C8) = x
	*memmap.PtrInt32(0x5D4594, briefingPanelYOffset_69F4CC) = y
	outer := GetClient().Cli().GUI.NewWindowRaw(nil, 56, 0, 0, int(width), int(height), nil)
	if fn := briefingWindowCallbacks.focus; fn != nil {
		outer.SetInitializerC(fn)
	} else {
		outer.SetMessageProc(func(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
			return gui.RawEventResp(bool2int(ev.EventCode() == 23))
		})
	}
	outer.DispatchWindowMessage(gui.WindowInit{})
	storeGUIWindowReference(&briefingStorage.outer, outer)
	if outer == nil {
		return nil
	}
	setBriefingInput(outer)
	outer.DrawData().BgColorVal = clientRenderColors.black
	panel := Nox_new_window_from_file("Briefing.wnd", nil)
	storeGUIWindowReference(&briefingStorage.panel, panel)
	if panel == nil {
		return nil
	}
	panel.SetParent(outer)
	panel.SetPos(image.Pt(int(x), int(y)))
	outer.OnCanvasResize(func(_, size image.Point) {
		pos := size.Sub(image.Pt(640, 480)).Div(2)
		*memmap.PtrInt32(0x5D4594, briefingPanelXOffset_69F4C8) = int32(pos.X)
		*memmap.PtrInt32(0x5D4594, briefingPanelYOffset_69F4CC) = int32(pos.Y)
		outer.SetSize(size)
		panel.SetPos(pos)
	})
	setBriefingDraw(legacyWindowChildByID(panel, 1010))
	loadBriefingResources(true)
	return outer
}

func setBriefingInput(win *gui.Window) {
	if fn := briefingWindowCallbacks.input; fn != nil {
		win.SetInputProcC(fn)
		return
	}
	win.SetInputProc(func(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
		return gui.RawEventResp(handleBriefingInput(ev.EventCode()))
	})
}

func setBriefingDraw(win *gui.Window) {
	if fn := briefingWindowCallbacks.draw; fn != nil {
		win.SetDrawC(fn)
		return
	}
	win.SetDraw(drawClientBriefing_44E6F0)
}

func setBriefingFinishedDraw(win *gui.Window) {
	if fn := briefingWindowCallbacks.drawDone; fn != nil {
		win.SetDrawC(fn)
		return
	}
	win.SetDraw(func(*gui.Window, *gui.WindowData) int { return 1 })
}

func startBriefingDialog() int32 {
	result := int32(legacyWords.briefingNarrationEnabled_69F48C)
	*memmap.PtrUint32(0x5D4594, briefingInputEnabledOffset_69F4A4) = 1
	if result != 0 {
		result = int32(Dialogs.QueueDialogFile_44D900(alloc.GoString(briefingStorage.dialogPath), 100))
		briefingStorage.readyForDialogEnd = 1
	}
	return result
}

func fadeInAfterBriefing() {
	legacyWords.worldDrawSuppressed_85B7C4 = 0
	duration := int(int32(Nox_client_getIntroScreenDuration_44E3B0()))
	GetClient().R2().FadeInScreen(duration, true, FinishBriefingFadeIn_44E320)
	legacyWords.worldDrawSuppressed_85B7C4 = 1
}

func handleBriefingInput(event int) int {
	if memmap.Uint32(0x5D4594, briefingInputEnabledOffset_69F4A4) == 0 || event == 18 || event == 17 || memmap.Int32(0x5D4594, questSaveTransferStatusOffset_6552FC) == 1 {
		return 1
	}
	FinishBriefingPlayback_450580()
	outer := briefingStorage.outer
	switch briefingStorage.mode {
	case BriefingModeCredits:
		fadeInAfterBriefing()
	case 0:
		outer.Capture(false)
		GetClient().Cli().GUI.Focus(nil)
		legacyWords.briefingSaveWindowOpened_69F4AC = 1
		ShowCampaignSaveWindow_46D580()
	}
	briefingStorage.outer.SetInputProc(nil)
	return 1
}

// startBriefingPlaybackTimer_450519 records the start of the briefing.
// GAME.EXE PE32 file offset 0x50519.
func startBriefingPlaybackTimer_450519() {
	*memmap.PtrUint64(0x5D4594, BriefingPlaybackStartedAtOffset_69F4D0) = PlatformTicks()
}

// briefingCompletionPage_44E7D3 reads the live page after the clock and
// readiness checks. GAME.EXE 0044E800 (PE32 0x04E800) reloads the byte
// even if it has already been read to choose the renderer.
func briefingCompletionPage_44E7D3() (flags byte, canFinish bool) {
	elapsed := PlatformTicks() - memmap.Uint64(0x5D4594, BriefingPlaybackStartedAtOffset_69F4D0)
	if elapsed <= uint64(int32(Nox_client_getBriefDuration())) {
		return 0, false
	}
	ready := memmap.Uint32(0x5D4594, BriefingReadyToFinishOffset_69F97C) == 1
	flags = memmap.Uint8(0x5D4594, QuestBriefingPageFlagsOffset_69F96C)
	return flags, ready || flags&(questBriefingPageScore|questBriefingPageInstructions) == 0
}

func drawClientBriefing_44E6F0(win *gui.Window, draw *gui.WindowData) int {
	scrollY := briefingScrollY_69F4C0()
	if briefingStorage.mode == BriefingModeCredits {
		*scrollY = float32(float64(*scrollY) - 1)
	}
	win.SetPos(image.Pt(0, int(server.X87TruncateSignedDWORD419A70(*scrollY))))
	applyCurrentRenderClip_49F6F0(memmap.Int32(0x5D4594, briefingPanelXOffset_69F4C8), memmap.Int32(0x5D4594, briefingPanelYOffset_69F4CC), 640, 480)
	flags := memmap.Uint8(0x5D4594, QuestBriefingPageFlagsOffset_69F96C)
	switch {
	case flags&questBriefingPageScore != 0:
		drawQuestBriefingScore(draw)
	case flags&questBriefingPageStage != 0:
		drawQuestBriefingStage(draw)
	case flags&questBriefingPageInstructions != 0:
		questBriefingDrawCall44F300(win, draw)
	default:
		gui.StaticTextDrawNoImage(win, draw)
	}
	applyCurrentRenderClip_49F6F0(0, 0, int32(Nox_getBackbufWidth()), int32(Nox_getBackbufHeight()))
	finishClientBriefingAfterDraw_44E7A0(win)
	return 1
}

// finishClientBriefingAfterDraw_44E7A0 runs after the original clip is restored.
// GAME.EXE PE32 0x04E7A0.
func finishClientBriefingAfterDraw_44E7A0(win *gui.Window) {
	if int64(*briefingScrollY_69F4C0()) > int64(memmap.Int32(0x5D4594, briefingScrollStopYOffset_69F4C4)) ||
		briefingStorage.readyForDialogEnd != 1 || Dialogs.DialogAudioActive_44D930() {
		return
	}
	flags, canFinish := briefingCompletionPage_44E7D3()
	if !canFinish {
		return
	}
	if flags&questBriefingPageStage != 0 && legacyAddressableWords.questStageEndSoundPending_69F974 != 0 {
		playQuickbarSound(582, 100)
	}
	FinishBriefingPlayback_450580()
	if briefingStorage.mode != 0 {
		fadeInAfterBriefing()
	} else if legacyWords.briefingSaveWindowOpened_69F4AC == 0 {
		briefingStorage.outer.Capture(false)
		legacyWords.briefingSaveWindowOpened_69F4AC = 1
		ShowCampaignSaveWindow_46D580()
		briefingStorage.outer.SetInputProc(nil)
	}
	setBriefingFinishedDraw(win)
}

func Nox_client_lockScreenBriefing_450160(screen, mode, flags int) {
	lockClientBriefing_450160(int32(screen), int32(mode), byte(flags))
}

func setBriefingText(win *gui.Window, text unsafe.Pointer) {
	win.DispatchWindowMessage(gui.AsWindowPointerEvent(0x4001, text, 0))
}

func layoutClientBriefingText(textWin *gui.Window, credits bool) {
	text := (*gui.StaticTextData)(textWin.WidgetData).Text
	renderer := GetClient().R2()
	font := textWin.DrawData().Font()
	textSize, _ := measureWrappedTextNative_43F840(renderer, font, text, 480, noxrender.TextPlain)
	textHeight := textSize.Y
	textWin.SetSize(image.Pt(640, textHeight))
	stopY := memmap.PtrInt32(0x5D4594, briefingScrollStopYOffset_69F4C4)
	if credits {
		*stopY = -20 - int32(textHeight)
	} else {
		*stopY = (480 - int32(renderer.FontHeight(font)) - int32(textHeight)) / 2
		*briefingScrollY_69F4C0() = float32(*stopY)
	}
}

func lockClientBriefing_450160(screen, mode int32, flags byte) int32 {
	player := LocalClientPlayer_853BB0()
	state := briefingStorage
	state.active, state.readyForDialogEnd = 1, 1
	state.textSlot = 0
	*memmap.PtrUint32(0x5D4594, BriefingReadyToFinishOffset_69F97C) = 0
	*memmap.PtrUint32(0x5D4594, QuestBriefingPageFlagsOffset_69F96C) = 0
	legacyWords.briefingSaveWindowOpened_69F4AC = 0
	*memmap.PtrUint8(0x5D4594, CampaignSaveStageOffset_69F4A8) = byte(screen + 1)
	class := mode
	if player != nil {
		class = int32(player.PlayerClass())
	}
	outer, panel := state.outer, state.panel
	outer.ShowModal()
	outer.Capture(true)
	GetClient().Cli().GUI.Focus(outer)
	setBriefingInput(outer)
	textWin := legacyWindowChildByID(panel, 1010)
	setBriefingDraw(textWin)
	state.mode = uint32(mode)
	var musicTrack uint32
	switch screen {
	case 255:
		windowFieldImage(panel, nil, 1)
		state.textSlot = 831268
		setBriefingText(textWin, *memmap.PtrPtr(0x5D4594, state.textSlot))
		textWin.Flags &^= 0x2000
		state.dialogPath = nil
		if path := Nox_xxx_GetEndgameDialog(); path != "" {
			state.dialogPath = alloc.InternCString(path)
		}
		musicTrack = 24
		state.mode = BriefingModeCredits
	case 254:
		currentMapFilenamePtr_409B30()
		windowFieldImage(panel, loadBriefingImage("GauntletStartMines"), 1)
		setBriefingText(textWin, memmap.PtrOff(0x5D4594, 832540))
		switch {
		case flags&questBriefingPageScore != 0:
			*memmap.PtrUint32(0x5D4594, QuestBriefingPageFlagsOffset_69F96C) = questBriefingPageScore
			windowFieldImage(panel, loadBriefingImage("MenuSystemBG"), 1)
		case flags&questBriefingPageInstructions != 0:
			*memmap.PtrUint32(0x5D4594, QuestBriefingPageFlagsOffset_69F96C) = questBriefingPageInstructions
			windowFieldImage(panel, loadBriefingImage("GauntletInstructionBackground"), 1)
		default:
			*memmap.PtrUint32(0x5D4594, QuestBriefingPageFlagsOffset_69F96C) = questBriefingPageStage
			windowFieldImage(panel, *memmap.PtrPtr(0x5D4594, questBriefingImageOffset_69F960), 1)
			if text := *memmap.PtrPtr(0x5D4594, questBriefingTextOffset_69F964); text != nil {
				setBriefingText(textWin, text)
			}
		}
		ResetScreenParticles_431510()
		Nox_xxx_bookHideMB_45ACA0(1)
		closeMOTD()
		state.dialogPath = nil
		state.readyForDialogEnd = 1
		legacyWords.briefingNarrationEnabled_69F48C = 0
	default:
		offset := uintptr(32 * (screen + class + 10*class))
		base := uintptr(831300)
		if mode == 0 {
			base = 831316
		}
		windowFieldImage(panel, *memmap.PtrPtr(0x5D4594, base+offset), 1)
		state.textSlot = base + 4 + offset
		setBriefingText(textWin, *memmap.PtrPtr(0x5D4594, state.textSlot))
		state.dialogPath = (*byte)(*memmap.PtrPtr(0x5D4594, state.textSlot+4))
		musicTrack = memmap.Uint32(0x5D4594, base+12+offset)
	}
	layoutClientBriefingText(textWin, screen == 255)
	if screen == 255 {
		legacyAddressableWords.briefingScrollYBits_69F4C0 = 1140457472
	}
	stopPlaybackAudioVoices_431290()
	legacyWords.briefingNarrationEnabled_69F48C = 0
	if mode != 0 || screen == 255 {
		if screen != 254 {
			legacyWords.briefingNarrationEnabled_69F48C = 1
		}
	} else if screen != 254 {
		seen := player.ChapterLossSeen(int(screen))
		if *seen != 0 {
			outer.Capture(false)
			legacyWords.briefingSaveWindowOpened_69F4AC = 1
			ShowCampaignSaveWindow_46D580()
			outer.SetInputProc(nil)
		} else {
			legacyWords.briefingNarrationEnabled_69F48C = 1
			*seen = 1
		}
	}
	MusicModule.BeginMusicOverride_43DD70(musicTrack, 50)
	startBriefingPlaybackTimer_450519()
	*memmap.PtrUint32(0x5D4594, briefingInputEnabledOffset_69F4A4) = 0
	duration := int(int32(Nox_client_getIntroScreenDuration_44E3B0()))
	GetClient().R2().FadeOutScreen(duration, true, func() { startBriefingDialog() })
	if legacyWords.briefingNarrationEnabled_69F48C != 0 {
		state.readyForDialogEnd = 0
	}
	return int32(legacyWords.briefingNarrationEnabled_69F48C)
}
