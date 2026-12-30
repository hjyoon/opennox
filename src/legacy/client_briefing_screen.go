package legacy

import (
	"fmt"
	"image"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const briefingStringsFile = `C:\NoxPost\src\client\Gui\GUIBrief.c`

const (
	questBriefingPageScore        = 0x01
	questBriefingPageStage        = 0x02
	questBriefingPageInstructions = 0x04
	briefingScreenQuest           = 254
	briefingScreenCredits         = 255
)

const (
	briefingClassNamesOffset_5A5040       = 0x5A5040 - 0x587000 // 0044E45E and 0044E4B2 read each variant's class name.
	briefingCreditsImageOffset_69F4B4     = 0x69F4B4 - 0x5D4594 // 0044E53F stores the credits image.
	briefingCreditsTextOffset_69F4B8      = 0x69F4B8 - 0x5D4594 // 0044E54C stores the credits text.
	briefingChapterTableOffset_69F4D8     = 0x69F4D8 - 0x5D4594 // 0044E4A1 begins the class and chapter table.
	questBriefingDefaultTextOffset_69F9B0 = 0x69F9B0 - 0x5D4594 // 00450291 passes this text before choosing a Quest page.
	briefingChaptersPerClass              = 11
	briefingClassCount                    = 3
	briefingChapterRecordSize             = 0x20 // Two consecutive PE32 briefing variants.
	briefingVariantSize                   = 0x10
	briefingVariantTextField              = 0x04
	briefingTextNarrationPathField        = 0x04 // Relative to the text pointer at variant +0x04.
	briefingVariantMusicTrackField        = 0x0C
)

const (
	// GAME.EXE 00450587 sets this word after stopping the briefing narration.
	BriefingReadyToFinishOffset_69F97C = 832488
	// GAME.EXE 00450525 and 0045052A store both clock words.
	BriefingPlaybackStartedAtOffset_69F4D0 = 0x69F4D0 - 0x5D4594
	// GAME.EXE 0044E630 checks this word before accepting briefing input.
	briefingInputEnabledOffset_69F4A4 = 831248

	briefingScrollStopYOffset_69F4C4    = 831280 // GAME.EXE 0045041E measures the height here before 0045045B stores the resting text Y.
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

func loadBriefingTextAndVoice_44E4A7(key string, textOffset uintptr) *uint16 {
	variant := loadOriginalLocalizedVariant_40F1D0(key, briefingStringsFile)
	text := alloc.InternCString16(variant.Str)
	*memmap.PtrPtr(0x5D4594, textOffset) = unsafe.Pointer(text)
	*memmap.PtrPtr(0x5D4594, textOffset+briefingTextNarrationPathField) = unsafe.Pointer(DialogFileRef_40F2A9(variant))
	return text
}

func loadChapterBriefing(name string, variantOffset uintptr, musicTrack uint32, loadArt bool) {
	if loadArt {
		*memmap.PtrPtr(0x5D4594, variantOffset) = loadBriefingImage(name)
	}
	loadBriefingTextAndVoice_44E4A7("Briefing:"+name, variantOffset+briefingVariantTextField)
	if loadArt {
		*memmap.PtrUint32(0x5D4594, variantOffset+briefingVariantMusicTrackField) = musicTrack
	}
}

func briefingChapterOffset(class, chapterIndex int32) uintptr {
	return briefingChapterTableOffset_69F4D8 + uintptr(briefingChapterRecordSize*(briefingChaptersPerClass*class+chapterIndex))
}

func briefingClassName_44E45E(class int32) string {
	name := memmap.PtrPtr(0x587000, briefingClassNamesOffset_5A5040+4*uintptr(class))
	return alloc.GoString((*byte)(*name))
}

// loadBriefingResources_44E410 reads the chapter records at PE32 file offset 0x04E410.
func loadBriefingResources_44E410(loadArt bool) *uint16 {
	for chapter := int32(1); chapter <= briefingChaptersPerClass; chapter++ {
		for class := range int32(briefingClassCount) {
			musicTrack := uint32(chapter + 2)
			switch chapter {
			case 1:
				musicTrack = 1
			case 2:
				musicTrack = [...]uint32{4, 2, 3}[class]
			}
			offset := briefingChapterOffset(class, chapter-1)
			loadChapterBriefing(fmt.Sprintf("%sChapterBegin%d", briefingClassName_44E45E(class), chapter), offset, musicTrack, loadArt)
			loadChapterBriefing(fmt.Sprintf("%sChapterLoss%d", briefingClassName_44E45E(class), chapter), offset+briefingVariantSize, musicTrack, loadArt)
		}
	}
	if loadArt {
		*memmap.PtrPtr(0x5D4594, briefingCreditsImageOffset_69F4B4) = loadBriefingImage("CreditsImage")
	}
	return loadBriefingTextAndVoice_44E4A7("Nox:Credits", briefingCreditsTextOffset_69F4B8)
}

// RefreshLocalizedBriefing updates the cached chapters and the open campaign page.
func RefreshLocalizedBriefing() {
	state := briefingStorage
	if state.panel == nil {
		return
	}
	loadBriefingResources_44E410(false)
	if state.active == 0 || state.textSlot == 0 {
		return
	}
	textWin := legacyWindowChildByID(state.panel, 1010)
	if textWin == nil || textWin.WidgetData == nil {
		return
	}
	setBriefingText(textWin, *memmap.PtrPtr(0x5D4594, state.textSlot))
	if state.mode != BriefingModeCredits {
		state.dialogPath = (*byte)(*memmap.PtrPtr(0x5D4594, state.textSlot+briefingTextNarrationPathField))
	}
	layoutClientBriefingText_450405(textWin, state.mode == BriefingModeCredits, false)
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
			return gui.RawEventResp(acceptBriefingWindowFocus_44E6E0(ev.EventCode()))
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
	loadBriefingResources_44E410(true)
	return outer
}

func setBriefingInput(win *gui.Window) {
	if fn := briefingWindowCallbacks.input; fn != nil {
		win.SetInputProcC(fn)
		return
	}
	win.SetInputProc(func(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
		return gui.RawEventResp(handleBriefingInput_44E630(ev.EventCode()))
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
	win.SetDraw(acceptCompletedBriefingDraw_44E8D0)
}

func acceptCompletedBriefingDraw_44E8D0(*gui.Window, *gui.WindowData) int { return 1 }

// acceptBriefingWindowFocus_44E6E0 answers the original window focus event.
func acceptBriefingWindowFocus_44E6E0(event int) int {
	return bool2int(event == 23)
}

func startBriefingDialog_44E3E0() int32 {
	result := int32(legacyWords.briefingNarrationEnabled_69F48C)
	*memmap.PtrUint32(0x5D4594, briefingInputEnabledOffset_69F4A4) = 1
	if result != 0 {
		result = int32(Dialogs.QueueDialogFileRef_44D900(briefingStorage.dialogPath, 100))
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

func handleBriefingInput_44E630(event int) int {
	if memmap.Uint32(0x5D4594, briefingInputEnabledOffset_69F4A4) == 0 || event == 18 || event == 17 || questSaveTransferStatus_41D1B0() == 1 {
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

func briefingScrollStep_44E8B0() float64 {
	if briefingStorage.mode == BriefingModeCredits {
		return 1
	}
	return 0
}

func drawClientBriefing_44E6F0(win *gui.Window, draw *gui.WindowData) int {
	scrollY := briefingScrollY_69F4C0()
	if step := briefingScrollStep_44E8B0(); step != 0 {
		*scrollY = float32(float64(*scrollY) - step)
	}
	win.SetPos(image.Pt(0, int(server.X87TruncateSignedDWORD419A70(*scrollY))))
	applyCurrentRenderClip_49F6F0(memmap.Int32(0x5D4594, briefingPanelXOffset_69F4C8), memmap.Int32(0x5D4594, briefingPanelYOffset_69F4CC), 640, 480)
	flags := memmap.Uint8(0x5D4594, QuestBriefingPageFlagsOffset_69F96C)
	switch {
	case flags&questBriefingPageScore != 0:
		drawQuestBriefingScore_44E8E0(draw)
	case flags&questBriefingPageStage != 0:
		drawQuestBriefingStage_44F0F0(draw)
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

// layoutClientBriefingText_450405 publishes the measured height, resizes the
// text window, and reads back the layout values. GAME.EXE PE32 0x050405.
func layoutClientBriefingText_450405(textWin *gui.Window, credits, startCredits bool) {
	text := (*gui.StaticTextData)(textWin.WidgetData).Text
	renderer := textWin.GUI().Render()
	textSize, _ := measureWrappedTextNative_43F840(renderer, textWin.DrawData().Font(), text, 480, noxrender.TextPlain)
	stopY := memmap.PtrInt32(0x5D4594, briefingScrollStopYOffset_69F4C4)
	*stopY = int32(textSize.Y)
	textWin.SetSize(image.Pt(640, int(*stopY)))
	scrollY := briefingScrollY_69F4C0()
	if credits {
		if startCredits {
			*scrollY = 500
		}
		*stopY = -20 - *stopY
		return
	}
	face := nativeTextFont(renderer, textWin.DrawData().Font())
	*stopY = (480 - int32(noxrender.FontGlyphHeight(face)) - *stopY) / 2
	*scrollY = legacycrt.Float32TowardZero(float64(*stopY))
}

func lockClientBriefing_450160(screen, mode int32, flags byte) int32 {
	player := LocalClientPlayer_853BB0()
	state := briefingStorage
	state.active, state.readyForDialogEnd = 1, 1
	state.textSlot = 0
	*memmap.PtrUint32(0x5D4594, BriefingReadyToFinishOffset_69F97C) = 0
	*memmap.PtrUint32(0x5D4594, QuestBriefingPageFlagsOffset_69F96C) = 0
	legacyWords.briefingSaveWindowOpened_69F4AC = 0
	setCampaignStageForSave_450760(byte(screen + 1))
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
	case briefingScreenCredits:
		windowFieldImage(panel, nil, 1)
		state.textSlot = briefingCreditsTextOffset_69F4B8
		setBriefingText(textWin, *memmap.PtrPtr(0x5D4594, state.textSlot))
		textWin.Flags &^= 0x2000
		state.dialogPath = nil
		if path := Nox_xxx_GetEndgameDialog(); path != "" {
			state.dialogPath = alloc.InternCString(path)
		}
		musicTrack = 24
		state.mode = BriefingModeCredits
	case briefingScreenQuest:
		currentMapFilenamePtr_409B30()
		windowFieldImage(panel, loadBriefingImage("GauntletStartMines"), 1)
		setBriefingText(textWin, memmap.PtrOff(0x5D4594, questBriefingDefaultTextOffset_69F9B0))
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
		variantOffset := briefingChapterOffset(class, screen)
		if mode == 0 {
			variantOffset += briefingVariantSize
		}
		windowFieldImage(panel, *memmap.PtrPtr(0x5D4594, variantOffset), 1)
		state.textSlot = variantOffset + briefingVariantTextField
		setBriefingText(textWin, *memmap.PtrPtr(0x5D4594, state.textSlot))
		state.dialogPath = (*byte)(*memmap.PtrPtr(0x5D4594, state.textSlot+briefingTextNarrationPathField))
		musicTrack = memmap.Uint32(0x5D4594, variantOffset+briefingVariantMusicTrackField)
	}
	layoutClientBriefingText_450405(textWin, screen == briefingScreenCredits, true)
	stopPlaybackAudioVoices_431290()
	legacyWords.briefingNarrationEnabled_69F48C = 0
	if mode != 0 || screen == briefingScreenCredits {
		if screen != briefingScreenQuest {
			legacyWords.briefingNarrationEnabled_69F48C = 1
		}
	} else if screen != briefingScreenQuest {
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
	GetClient().R2().FadeOutScreen(duration, true, func() { startBriefingDialog_44E3E0() })
	if legacyWords.briefingNarrationEnabled_69F48C != 0 {
		state.readyForDialogEnd = 0
	}
	return int32(legacyWords.briefingNarrationEnabled_69F48C)
}
