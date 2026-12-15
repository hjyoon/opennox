package opennox

import (
	"encoding/binary"
	"fmt"
	"image"
	"io"
	"path/filepath"
	"strings"
	"time"
	"unsafe"

	"github.com/opennox/libs/common"
	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/ifs"
	"github.com/opennox/libs/log"
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/strman"
	crypt "github.com/opennox/noxcrypt"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

// GAME.EXE 0046CE40 lists an autosave and thirteen numbered slots.
const maxSaveSlots = 14

// GAME.EXE 004A5815 stores the slot selected for deletion.
const characterDeleteSlotOffset_713A10 = 0x713A10 - 0x5D4594

var (
	saveLog                                    = log.New("save")
	characterSelectionSaves_713A18             []server.SaveGameInfo
	campaignSaveSlots_6D8588                   [maxSaveSlots]server.SaveGameInfo
	saveNamePendingDeletion_7139FC             string
	characterSelectionAnimation_7139F8         *gui.Anim
	characterSelectionWindow_713A08            *gui.Window
	characterSelectionList_7139F4              *gui.Window
	characterSelectionDetailColumn_713A14      *gui.Window
	characterSelectionDescriptionColumn_713A0C *gui.Window
	campaignSaveWindow_6DCB7C                  *gui.Window
	campaignSaveList_6DCB80                    *gui.Window
	campaignSaveDateColumn_6DCB84              *gui.Window
	campaignSaveDescriptionColumn_6DCB88       *gui.Window
	campaignSaveCloseButton_6DCB94             *gui.Window
)

func setOptionsBackEnabled_4A1BE0(enabled int) int {
	return legacy.Nox_xxx_wnd_46ABB0(optionsBackWindow_713830, enabled)
}

func changeWOLState_41E300(state int) int {
	if state == 11 && noxflags.HasGame(noxflags.GameSessionLoopActive) {
		if legacy.WOLReconnectLoginInProgress_655514() != 0 {
			legacy.ScheduleWOLReconnectRetry_41E470()
		} else {
			legacy.StartWOLReconnect_41E400()
		}
		return 0
	}
	if legacy.WOLStateWord_655408() != state {
		legacy.SetWOLStateWord_655408(state)
		legacy.ResetWOLStateQueue_41DA10(state)
		if legacy.WOLStateWord_655408() == 11 {
			disableWOLServiceCalls_40E0A0()
		}
	}
	return 1
}

func disableWOLServiceCalls_40E0A0() {
	legacy.SetWOLServiceCallsDisabled_5D707C(1)
}

func startCharacterSelectionSlideOut_4A50A0() int {
	characterSelectionAnimation_7139F8.SetState(gui.AnimOut)
	gui.SetAnimGlobalState(gui.AnimOut)
	clientPlaySoundSpecial(sound.SoundShellSlideOut, 100)
	return 1
}

func finishCharacterSelectionSlideOut_4A50D0() int {
	onSlideOutComplete := characterSelectionAnimation_7139F8.AfterSlideOutCallback
	characterSelectionAnimation_7139F8.Free()
	characterSelectionAnimation_7139F8 = nil
	characterSelectionWindow_713A08.Destroy()
	characterSelectionWindow_713A08 = nil
	if onSlideOutComplete != nil {
		gui.CallAnimationProc(onSlideOutComplete)
		return 1
	}
	resetScreenParticles_431510()
	noxClient.GUI.Draw()
	if !noxflags.HasGame(noxflags.GameOnline) {
		destroyMenuShell_4A24A0()
		return 1
	}
	if true {
		startHostOrJoinFromLobby_43B4D0()
		return 1
	}
	if false {
		continueOnlineCharacterSelection_43B670()
		return 1
	}
	return 1
}

func loadScreenParticlePalette_4313E0() {
	*memmap.PtrUint32(0x5D4594, 806012) = nox_color_rgb_4344A0(255, 255, 200)
	*memmap.PtrUint32(0x5D4594, 806004) = nox_color_rgb_4344A0(50, 150, 255)
	*memmap.PtrUint32(0x5D4594, 806036) = nox_color_rgb_4344A0(200, 255, 255)
	*memmap.PtrUint32(0x5D4594, 806024) = nox_color_rgb_4344A0(255, 200, 100)
	*memmap.PtrUint32(0x5D4594, 806040) = nox_color_rgb_4344A0(200, 255, 200)
	*memmap.PtrUint32(0x5D4594, 806020) = nox_color_rgb_4344A0(255, 255, 0)
	*memmap.PtrUint32(0x5D4594, 806028) = nox_color_rgb_4344A0(0, 0, 255)
	*memmap.PtrUint32(0x5D4594, 806016) = nox_color_rgb_4344A0(128, 128, 255)
	*memmap.PtrUint32(0x5D4594, 806008) = nox_color_rgb_4344A0(255, 128, 64)
	*memmap.PtrUint32(0x5D4594, 806032) = nox_color_rgb_4344A0(0, 255, 0)
}

func initScreenParticles_431390() {
	if legacy.ScreenParticlePool_699230() == nil {
		legacy.SetScreenParticlePool_699230(alloc.NewClass("ScreenParticles", unsafe.Sizeof(legacy.ScreenParticle{}), 2000).UPtr())
		if legacy.ScreenParticlePool_699230() == nil {
			panic("cannot init particles")
		}
	}
	resetScreenParticles_431510()
}

func freeScreenParticles_4314D0() {
	if legacy.ScreenParticlePool_699230() != nil {
		alloc.AsClass(legacy.ScreenParticlePool_699230()).Free()
	}
	legacy.SetScreenParticlePool_699230(nil)
	legacy.SetScreenParticleHead_699234(nil)
	legacy.SetScreenParticleTail_699238(nil)
}

func resetScreenParticles_431510() {
	if legacy.ScreenParticlePool_699230() != nil {
		alloc.AsClass(legacy.ScreenParticlePool_699230()).FreeAllObjects()
	}
	legacy.SetScreenParticleHead_699234(nil)
	legacy.SetScreenParticleTail_699238(nil)
	loadScreenParticlePalette_4313E0()
}

func continueOnlineCharacterSelection_43B670() {
	sst := getServerSettings()
	if legacy.LobbyHostSelectionActive_69B55C() != 0 {
		dismissActiveDialog_44A400()
		legacy.Nox_client_xxx_switchChatMap_43B510()
		legacy.CloseLobbyBrowser_43A9D0()
		destroyMenuShell_4A24A0()
		noxServer.ai.setSoundFadeCutoff_501AC0(int(*(*uint32)(unsafe.Pointer(&sst.AudioThreshold))))
	} else {
		legacy.ShowWOLConnectingDialog_43B630()
	}
	legacy.ClearLobbyMapGeometry_49FF20()
}

func hideCampaignSaveWindow_46D6F0() int {
	campaignSaveSlots_6D8588 = [maxSaveSlots]server.SaveGameInfo{}
	win := campaignSaveWindow_6DCB7C
	if win.GetFlags().IsHidden() {
		return 0
	}
	win.Hide()
	legacy.Nox_xxx_wnd_46ABB0(win, 0)
	win.Capture(false)
	setCoopPaused_413A00(0)
	return 1
}

func setCoopPaused_413A00(paused int) {
	if noxflags.HasGame(noxflags.GameModeCoop) {
		if paused != 0 {
			noxflags.SetGame(noxflags.GamePause)
		} else {
			if legacy.TimedPauseDeadline_611CF4() == 0 {
				noxflags.UnsetGame(noxflags.GamePause)
				nox_ticks_reset_416D40()
			}
		}
	}
}

const (
	hudRestoreSpellbookOffset_6E0160     = 1096652
	hudRestoreMinimapOffset_6E0164       = 1096656
	hudRestoreServerOptionsOffset_6E0168 = 1096660
	hudRestoreInventoryOffset_6E016C     = 1096664
)

func setInGameHUDHidden_477530(hidden bool) {
	if hidden {
		*memmap.PtrUint32(0x5D4594, hudRestoreSpellbookOffset_6E0160) = uint32(legacy.Nox_xxx_bookHideMB_45ACA0(0))
		*memmap.PtrUint32(0x5D4594, hudRestoreInventoryOffset_6E016C) = uint32(legacy.CloseInventoryTray_467C10())
		*memmap.PtrUint32(0x5D4594, hudRestoreServerOptionsOffset_6E0168) = uint32(legacy.Nox_xxx_guiServerOptionsTryHide_4574D0())
		renderGUIEnabled_59ABBC = false
		*memmap.PtrUint32(0x5D4594, hudRestoreMinimapOffset_6E0164) = uint32(minimapVisible_473670())
		if *memmap.PtrUint32(0x5D4594, hudRestoreMinimapOffset_6E0164) == 1 {
			toggleMinimap_473610()
		}
		guiCon.Hide()
		legacy.CloseMOTDWindow_446780()
		legacy.CloseInGameOptions_4AD9B0(1)
		legacy.CloseGameInputBindings_4C35B0(1)
		hideCampaignSaveWindow_46D6F0()
		legacy.CancelQuickbarDrag_460660()
		*memmap.PtrUint32(0x5D4594, legacy.InGameHUDHiddenOffset_6E0174) = 1
	} else {
		*memmap.PtrUint32(0x5D4594, legacy.InGameHUDHiddenOffset_6E0174) = 0
		if *memmap.PtrUint32(0x5D4594, hudRestoreSpellbookOffset_6E0160) != 0 {
			legacy.Nox_xxx_bookShowMB_45AD70(0)
		}
		if *memmap.PtrUint32(0x5D4594, hudRestoreInventoryOffset_6E016C) != 0 {
			legacy.OpenInventoryTray_467BB0()
		}
		if *memmap.PtrUint32(0x5D4594, hudRestoreServerOptionsOffset_6E0168) != 0 {
			legacy.Nox_xxx_guiServerOptsLoad_457500()
		}
		if *memmap.PtrUint32(0x5D4594, hudRestoreMinimapOffset_6E0164) != 0 {
			toggleMinimap_473610()
		}
		if renderGUIPreference_59ABC0 {
			renderGUIEnabled_59ABBC = true
		}
	}
}

func dismissActiveDialog_44A400() {
	c := noxClient
	if dialog := activeModalDialog_69F0A4; dialog != nil {
		g := dialog.GUI()
		if previous := modalDialogPreviousCapture_69F0B0; g.OwnsWindow(previous) {
			previous.Capture(true)
		}
		modalDialogPreviousCapture_69F0B0 = nil
		dialog.StackPop()
		dialog.Capture(false)
		dialog.Destroy()
		if previous := modalDialogDismissFocus_69F0AC; g.OwnsWindow(previous) && !previous.Flags.Has(gui.StatusDestroyed) {
			g.Focus(previous)
		}
		activeModalDialog_69F0A4 = nil
		modalDialogOwner_69F0A8 = nil
		c.Nox_client_setCursorType(gui.CursorSelect)
		c.SetMouseBounds(image.Rect(0, 0, nox_win_width-1, nox_win_height-1))
	}
}

func showCharacterSelectionLegacy_4A4DB0() int {
	if showCharacterSelection_4A4DB0() {
		return 1
	}
	return 0
}

func showCharacterSelection_4A4DB0() bool {
	c := noxClient
	c.Nox_client_setCursorType(gui.CursorSelect)
	if soloQuestSelected_4D6F30() {
		setSoloQuestMenuRequest_4D6F90(1)
	}
	c.GameAddStateCode(client.StateCharSelect)
	setOptionsBackEnabled_4A1BE0(1)
	win := newWindowFromFile(c.GUI, "selchar.wnd", handleCharacterSelection_4A5710)
	characterSelectionWindow_713A08 = win
	if win == nil {
		return false
	}
	win.SetInputProc(gui.WrapFuncC(legacy.MenuEscapeCallback_4A18E0()))
	anim := createMenuSlideAnimation_43C5B0(win, 0, 0, 0, -440, 0, 20, 0, -40)
	characterSelectionAnimation_7139F8 = anim
	if anim == nil {
		return false
	}
	anim.StateID = client.StateCharSelect
	anim.SlideOutStartCallback = legacy.GetCharacterSelectionSlideOutCallback_4A50A0()
	anim.SlideOutDoneCallback = legacy.GetCharacterSelectionSlideOutDoneCallback_4A50D0()
	characterList := win.ChildByID(510)
	saveDetailColumn := win.ChildByID(511)
	descriptionColumn := win.ChildByID(512)
	characterSelectionList_7139F4 = characterList
	characterSelectionDetailColumn_713A14 = saveDetailColumn
	characterSelectionDescriptionColumn_713A0C = descriptionColumn
	characterList.SetMessageProc(handleCharacterSelection_4A5710)
	saveDetailColumn.SetParent(characterList)
	descriptionColumn.SetParent(characterList)
	if noxflags.HasGame(noxflags.GameModeCoop) {
		saveLog.Printf("save win mode: coop")
		scrollUp := win.ChildByID(504)
		scrollUp.Hide()

		scrollDown := win.ChildByID(505)
		scrollDown.Hide()

		prompt := win.ChildByID(509)
		loadSaveLabel := c.Strings().GetStringInFile("LoadLabel", "C:\\NoxPost\\src\\client\\shell\\selchar.c")
		setWindowText_46AEE0(prompt, loadSaveLabel)
	} else {
		saveLog.Printf("save win mode: char")
		scrollUp := win.ChildByID(504)
		characterList.DispatchWindowMessage(&WindowListSetScrollUpButton{Button: scrollUp})
		saveDetailColumn.DispatchWindowMessage(&WindowListSetScrollUpButton{Button: scrollUp})
		descriptionColumn.DispatchWindowMessage(&WindowListSetScrollUpButton{Button: scrollUp})

		scrollDown := win.ChildByID(505)
		characterList.DispatchWindowMessage(&WindowListSetScrollDownButton{Button: scrollDown})
		saveDetailColumn.DispatchWindowMessage(&WindowListSetScrollDownButton{Button: scrollDown})
		descriptionColumn.DispatchWindowMessage(&WindowListSetScrollDownButton{Button: scrollDown})

		prompt := win.ChildByID(509)
		loadCharacterLabel := c.Strings().GetStringInFile("LoadCharLabel", "C:\\NoxPost\\src\\client\\shell\\selchar.c")
		setWindowText_46AEE0(prompt, loadCharacterLabel)
	}
	populateCharacterSelectionSaves_4A5150()
	setBackButtonLabel_4A19F0("OptsBack.wnd:Back")
	if noxflags.HasGame(noxflags.GameOnline) {
		noxflags.SetEngine(noxflags.EngineAdmin)
	} else {
		noxflags.UnsetEngine(noxflags.EngineAdmin)
		legacy.ClearQuickbarSlots_4602F0()
	}
	if noxflags.HasGame(noxflags.GameWOLDirectLaunch) {
		loadButton := win.ChildByID(502)
		win.DispatchWindowMessage(&WindowControlActivated{Control: loadButton})
	}
	return true
}

func populateCharacterSelectionSaves_4A5150() {
	characterList := characterSelectionList_7139F4
	saveDetailColumn := characterSelectionDetailColumn_713A14
	descriptionColumn := characterSelectionDescriptionColumn_713A0C
	newCharacterButton := characterSelectionWindow_713A08.ChildByID(501)
	legacy.Nox_xxx_wnd_46ABB0(newCharacterButton, 1)
	saveDirectory := datapath.Save()
	ifs.Mkdir(saveDirectory)
	if noxflags.HasGame(noxflags.GameModeCoop) {
		saveLog.Printf("scanning path for coop saves: %q", saveDirectory)
		characterSelectionSaves_713A18, _ = alloc.Make([]server.SaveGameInfo{}, maxSaveSlots)
		populateCampaignSaveSlots_46CE40(characterList, saveDetailColumn, descriptionColumn, characterSelectionSaves_713A18)
		return
	}
	saveLog.Printf("scanning path for saves: %q", saveDirectory)
	ifs.Chdir(saveDirectory)
	files, _ := ifs.ReadDir(saveDirectory)
	characterFileCount := 0
	for _, f := range files {
		if !f.IsDir() && strings.HasSuffix(f.Name(), ".plr") {
			characterFileCount++
		}
	}
	if characterFileCount != 0 {
		characterSelectionSaves_713A18, _ = alloc.Make([]server.SaveGameInfo{}, characterFileCount)
	} else {
		characterSelectionSaves_713A18 = nil
	}
	matchingSaveCount := 0
	for _, f := range files {
		if f.IsDir() || !strings.HasSuffix(f.Name(), ".plr") {
			continue
		}
		s := filepath.Join(saveDirectory, f.Name())
		sv := &characterSelectionSaves_713A18[matchingSaveCount]
		if legacy.ReadPlayerSavePreview_41A000(s, sv) == 0 {
			saveLog.Printf("%q: failed", f.Name())
		}
		if saveMatchesSelectedMode_4A5690(sv) == 1 {
			matchingSaveCount++
		}
	}
	// GAME.EXE 004A53C2 (PE32 0x0A53C2) sorts the matching saves with 0056624F.
	legacycrt.Sort_56624F(characterSelectionSaves_713A18[:matchingSaveCount], compareCharacterSaveTimestamp_4A4CB0)
	for i := 0; i < matchingSaveCount; i++ {
		sv := &characterSelectionSaves_713A18[i]
		classStrID := strman.ID(fmt.Sprintf("nox.str:%s", saveClasses[sv.Player.PlayerClass()]))
		classStr := strMan.GetStringInFile(classStrID, "C:\\NoxPost\\src\\client\\shell\\selchar.c")
		pname := sv.Player.Name()
		descriptionFormat := strMan.GetStringInFile("GuiInv.c:ElaborateNameFormat", "C:\\NoxPost\\src\\client\\shell\\selchar.c")
		description := fmt.Sprintf(descriptionFormat, pname, classStr)
		if sv.Flags&0x4 != 0 {
			questStage := int(sv.Stage)
			if questStage < 1 {
				questStage = 1
			}
			description += " - "
			description += strMan.GetStringInFile("Noxworld.c:Stage", "C:\\NoxPost\\src\\client\\shell\\selchar.c")
			description += fmt.Sprintf(" %d", questStage)
		}
		characterList.DispatchWindowMessage(&WindowListAddText{Text: " ", ColorIndex: 14})
		descriptionColumn.DispatchWindowMessage(&WindowListAddText{Text: description, ColorIndex: 14})
		var modeLabel string
		if sv.Flags&0x4 != 0 {
			modeLabel = strMan.GetStringInFile("Noxworld.c:Quest", "C:\\NoxPost\\src\\client\\shell\\selchar.c")
		} else {
			modeLabel = strMan.GetStringInFile("Multiplayer", "C:\\NoxPost\\src\\client\\shell\\selchar.c")
		}
		saveDetailColumn.DispatchWindowMessage(&WindowListAddText{Text: modeLabel, ColorIndex: 14})
	}
	ifs.Chdir(datapath.Data())
	if matchingSaveCount != 0 {
		deleteButton := characterSelectionWindow_713A08.ChildByID(503)
		loadButton := characterSelectionWindow_713A08.ChildByID(502)
		newCharacterButton := characterSelectionWindow_713A08.ChildByID(501)
		legacy.Nox_xxx_wnd_46ABB0(deleteButton, 1)
		legacy.Nox_xxx_wnd_46ABB0(loadButton, 1)
		if (noxServer.questModeSelected_4D6F50() || questJoinSelected_4D6F70()) && nox_client_countPlayerFiles04_4DC7D0() >= 14 {
			legacy.Nox_xxx_wnd_46ABB0(newCharacterButton, 0)
		} else {
			legacy.Nox_xxx_wnd_46ABB0(newCharacterButton, 1)
		}
	} else {
		deleteButton := characterSelectionWindow_713A08.ChildByID(503)
		loadButton := characterSelectionWindow_713A08.ChildByID(502)
		newCharacterButton := characterSelectionWindow_713A08.ChildByID(501)
		legacy.Nox_xxx_wnd_46ABB0(deleteButton, 0)
		legacy.Nox_xxx_wnd_46ABB0(loadButton, 0)
		legacy.Nox_xxx_wnd_46ABB0(newCharacterButton, 1)
	}
	if (*gui.ScrollListBoxData)(saveDetailColumn.WidgetData).InsertIndex != 0 {
		saveDetailColumn.DispatchWindowMessage(gui.AsWindowEvent(0x4013, 0, 0))
		descriptionColumn.DispatchWindowMessage(gui.AsWindowEvent(0x4013, 0, 0))
	}
}

func saveMatchesSelectedMode_4A5690(sv *server.SaveGameInfo) int {
	if sv.Flags&4 == 0 {
		if !noxServer.questModeSelected_4D6F50() && !questJoinSelected_4D6F70() {
			return 1
		}
		if sv.Flags&4 == 0 {
			return 0
		}
	}
	if noxServer.questModeSelected_4D6F50() || questJoinSelected_4D6F70() {
		return 1
	}
	return 0
}

func deleteSelectedSave_4A5C70() {
	if noxflags.HasGame(noxflags.GameModeCoop) {
		_ = deleteCoopSaveSlot_4DBE10(saveNamePendingDeletion_7139FC, true)
	} else {
		slotIndex := memmap.Uint32(0x5D4594, characterDeleteSlotOffset_713A10)
		path := characterSelectionSaves_713A18[slotIndex].Path()
		ifs.Remove(path)
	}
	characterSelectionList_7139F4.DispatchWindowMessage(gui.AsWindowEvent(0x400F, 0, 0))
	characterSelectionDetailColumn_713A14.DispatchWindowMessage(gui.AsWindowEvent(0x400F, 0, 0))
	characterSelectionDescriptionColumn_713A0C.DispatchWindowMessage(gui.AsWindowEvent(0x400F, 0, 0))
	populateCharacterSelectionSaves_4A5150()
}

var saveClasses = []string{
	"Warrior",
	"Wizard",
	"Conjurer",
}

func populateCampaignSaveSlots_46CE40(saveList, dateColumn, descriptionColumn *gui.Window, slots []server.SaveGameInfo) int {
	const stringsFile = "C:\\NoxPost\\src\\client\\Gui\\GUISave.c"
	saveDirectory := datapath.Save()
	ifs.Mkdir(saveDirectory)
	saveList.DispatchWindowMessage(gui.AsWindowEvent(0x400F, 0, 0))
	dateColumn.DispatchWindowMessage(gui.AsWindowEvent(0x400F, 0, 0))
	descriptionColumn.DispatchWindowMessage(gui.AsWindowEvent(0x400F, 0, 0))
	slotPath := filepath.Join(saveDirectory, common.SaveAuto, common.PlayerFile)
	var savedSlotCount int32 = 0
	if legacy.ReadPlayerSavePreview_41A000(slotPath, &slots[0]) != 0 {
		savedSlotCount++
	}
	for i := int32(1); i < maxSaveSlots; i++ {
		slotPath = filepath.Join(saveDirectory, fmt.Sprintf(common.SaveFormat, i), common.PlayerFile)
		if legacy.ReadPlayerSavePreview_41A000(slotPath, &slots[i]) != 0 {
			savedSlotCount++
		}
	}

	swin := campaignSaveWindow_6DCB7C
	for slotIndex := 0; slotIndex < maxSaveSlots; slotIndex++ {
		sv := &slots[slotIndex]
		spath := alloc.GoStringS(sv.PathBuf[:])
		if spath == "" {
			saveList.DispatchWindowMessage(&WindowListAddText{Text: " ", ColorIndex: 3})
			str := " "
			if slotIndex != 0 {
				str = strMan.GetStringInFile("EmptySlot", stringsFile)
			}
			dateColumn.DispatchWindowMessage(&WindowListAddText{Text: str, ColorIndex: 3})
			descriptionColumn.DispatchWindowMessage(&WindowListAddText{Text: str, ColorIndex: 3})
			continue
		}
		playerName := sv.Player.Name()
		sname := datapath.SaveNameFromPath(spath)
		class := sv.Player.PlayerClass()
		classNameID := fmt.Sprintf("nox.str:%s", saveClasses[class])
		className := strMan.GetStringInFile(strman.ID(classNameID), stringsFile)
		descriptionFormat := strMan.GetStringInFile("the", stringsFile)
		description := fmt.Sprintf(descriptionFormat, playerName, className)
		if sname == common.SaveAuto {
			description += " "
			autosaveLabel := strMan.GetStringInFile("AutoSaveLabel", stringsFile)
			description += autosaveLabel
		} else {
			description += " - "
			var chapterLabel string
			switch sv.Stage {
			case 1:
				if class == 0 {
					chapterLabel = strMan.GetStringInFile("WolChat.c:Nox_Lobby_3", stringsFile)
				} else if class != 1 {
					chapterLabel = strMan.GetStringInFile("Noxworld.wnd:VillageIx", stringsFile)
				} else {
					chapterLabel = strMan.GetStringInFile("NPC:Horvath", stringsFile)
				}
			case 2:
				if class == 0 {
					chapterLabel = strMan.GetStringInFile("War02a.scr:Sign5", stringsFile)
				} else if class != 1 {
					chapterLabel = strMan.GetStringInFile("NPC:Aldwyn", stringsFile)
				} else {
					chapterLabel = strMan.GetStringInFile("Noxworld.wnd:Galava", stringsFile)
				}
			case 3:
				if class == 0 {
					chapterLabel = strMan.GetStringInFile("Noxworld.wnd:VillageIx", stringsFile)
				} else if class != 1 {
					chapterLabel = strMan.GetStringInFile("Noxworld.wnd:Mines", stringsFile)
				} else {
					chapterLabel = strMan.GetStringInFile("WolChat.c:Nox_Lobby_9", stringsFile)
				}
			case 4:
				chapterLabel = strMan.GetStringInFile("Noxworld.wnd:FieldValor", stringsFile)
			case 5:
				chapterLabel = strMan.GetStringInFile("Noxworld.wnd:HamletBrin", stringsFile)
			case 6:
				chapterLabel = strMan.GetStringInFile("NPC:Horrendous", stringsFile)
			case 7:
				chapterLabel = strMan.GetStringInFile("Noxworld.wnd:Galava", stringsFile)
			case 8:
				chapterLabel = strMan.GetStringInFile("Noxworld.wnd:TempleIx", stringsFile)
			case 9:
				chapterLabel = strMan.GetStringInFile("Noxworld.wnd:DismalSwamp", stringsFile)
			case 10:
				chapterLabel = strMan.GetStringInFile("Noxworld.wnd:LandDead", stringsFile)
			case 11:
				if class == 0 {
					chapterLabel = strMan.GetStringInFile("WolChat.c:Nox_Lobby_47", stringsFile)
				} else if class == 1 {
					chapterLabel = strMan.GetStringInFile("NPC:Hecubah", stringsFile)
				} else {
					chapterLabel = strMan.GetStringInFile("Noxworld.wnd:GrokkTorr", stringsFile)
				}
			default:
				chapterLabel = strMan.GetStringInFile("GuiInv.c:IdentifyUnknown", stringsFile)
			}
			description += chapterLabel
		}
		rowColorIndex := saveSlotColorIndex_46CD70(sv)
		stime := sv.Timestamp.Time().Format("06-01-02, 15:04 ")
		saveList.DispatchWindowMessage(&WindowListAddText{Text: " ", ColorIndex: rowColorIndex})
		descriptionColumn.DispatchWindowMessage(&WindowListAddText{Text: description, ColorIndex: rowColorIndex})
		dateColumn.DispatchWindowMessage(&WindowListAddText{Text: stime, ColorIndex: rowColorIndex})
	}
	secondaryButton := swin.ChildByID(503)
	loadButton := swin.ChildByID(502)
	if savedSlotCount <= 0 {
		legacy.Nox_xxx_wnd_46ABB0(secondaryButton, 0)
		legacy.Nox_xxx_wnd_46ABB0(loadButton, 0)
	} else {
		legacy.Nox_xxx_wnd_46ABB0(secondaryButton, 1)
		legacy.Nox_xxx_wnd_46ABB0(loadButton, 1)
	}
	ind := newestCampaignSaveSlot_46CDC0(slots)
	if ind == -1 {
		return -1
	}
	ev2 := gui.AsWindowEvent(0x4013, uintptr(ind), 0)
	saveList.DispatchWindowMessage(ev2)
	dateColumn.DispatchWindowMessage(ev2)
	descriptionColumn.DispatchWindowMessage(ev2)
	return ind
}

func saveSlotColorIndex_46CD70(sv *server.SaveGameInfo) int {
	if sv.Flags&0x8 != 0 {
		return 10
	}
	buf := datapath.SaveNameFromPath(alloc.GoStringS(sv.PathBuf[:]))
	return bool2int(buf != common.SaveAuto) + (maxSaveSlots - 1)
}

// compareCharacterSaveTimestamp_4A4CB0 orders by the unsigned SYSTEMTIME words
// at PE32 record offset 0x4A4, newest first, skipping the day of week.
// GAME.EXE PE32 file offset 0x0A4CB0.
func compareCharacterSaveTimestamp_4A4CB0(left, right *server.SaveGameInfo) int {
	a, b := left.Timestamp, right.Timestamp
	for _, field := range [...][2]uint16{
		{a.Year, b.Year},
		{a.Month, b.Month},
		{a.Day, b.Day},
		{a.Hour, b.Hour},
		{a.Minute, b.Minute},
		{a.Second, b.Second},
		{a.Milliseconds, b.Milliseconds},
	} {
		if difference := int(field[1]) - int(field[0]); difference != 0 {
			return difference
		}
	}
	return 0
}

// newestCampaignSaveSlot_46CDC0 follows SystemTimeToFileTime and CompareFileTime
// at GAME.EXE 0046CDEE and 0046CE03 (PE32 0x06CDEE and 0x06CE03).
func newestCampaignSaveSlot_46CDC0(slots []server.SaveGameInfo) int {
	var (
		ind    = -1
		latest time.Time
	)
	for i := range slots {
		save := &slots[i]
		if save.PathBuf[0] == 0 {
			continue
		}
		t := save.Timestamp.TimeIn(time.UTC)
		if ind == -1 || t.After(latest) {
			ind = i
			latest = t
		}
	}
	return ind
}

func questJoinSelected_4D6F70() bool {
	return memmap.Uint32(0x5D4594, legacy.QuestJoinSelectionOffset_750458) != 0
}

func showCampaignSaveWindow_46D580() {
	c := noxClient
	if noxflags.HasGame(noxflags.GameModeQuest) {
		return
	}
	campaignSaveSlots_6D8588 = [maxSaveSlots]server.SaveGameInfo{}
	populateCampaignSaveSlots_46CE40(campaignSaveList_6DCB80, campaignSaveDateColumn_6DCB84, campaignSaveDescriptionColumn_6DCB88, campaignSaveSlots_6D8588[:])
	saveWindow := campaignSaveWindow_6DCB7C
	saveWindow.ShowModal()
	legacy.Nox_xxx_wnd_46ABB0(saveWindow, 1)
	saveWindow.Capture(true)
	saveButton := saveWindow.ChildByID(501)
	if legacy.BriefingActive_450560() != 0 && legacy.BriefingMode_450570() == 0 {
		legacy.Nox_xxx_wnd_46ABB0(saveButton, 0)
	} else {
		switch c.ClientPlayerUnit().AnimationState {
		case 1, 2, 51:
			legacy.Nox_xxx_wnd_46ABB0(saveButton, 0)
		default:
			legacy.Nox_xxx_wnd_46ABB0(saveButton, 1)
		}
	}
	var (
		prompt      *gui.Window
		promptLabel string
	)
	if legacy.BriefingActive_450560() != 0 {
		quitLabel := strMan.GetStringInFile("SaveGUIQuit", "C:\\NoxPost\\src\\client\\Gui\\GUISave.c")
		setWindowText_46AEE0(campaignSaveCloseButton_6DCB94, quitLabel)
		prompt = saveWindow.ChildByID(509)
		promptLabel = strMan.GetStringInFile("LoadLabel", "C:\\NoxPost\\src\\client\\Gui\\GUISave.c")
	} else {
		cancelLabel := strMan.GetStringInFile("SaveGUICancel", "C:\\NoxPost\\src\\client\\Gui\\GUISave.c")
		setWindowText_46AEE0(campaignSaveCloseButton_6DCB94, cancelLabel)
		prompt = saveWindow.ChildByID(509)
		promptLabel = strMan.GetStringInFile("SaveLoadLabel", "C:\\NoxPost\\src\\client\\Gui\\GUISave.c")
	}
	setWindowText_46AEE0(prompt, promptLabel)
	setCoopPaused_413A00(1)
}

func handleCharacterSelection_4A5710(window *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
	switch event := event.(type) {
	case gui.WindowDestroy:
		if event.Targ.ID() == 500 {
			characterSelectionSaves_713A18 = nil
		}
		return nil
	case *WindowControlMouseEnter:
		clientPlaySoundSpecial(sound.SoundShellSelect, 100)
		return gui.RawEventResp(1)
	case *WindowListSelection:
		selection := gui.AsWindowEvent(0x4013, event.RowIndex, 0)
		characterSelectionList_7139F4.DispatchWindowMessage(selection)
		characterSelectionDetailColumn_713A14.DispatchWindowMessage(selection)
		characterSelectionDescriptionColumn_713A0C.DispatchWindowMessage(selection)
		return nil
	case *WindowControlActivated:
		switch event.Control.ID() {
		case 501:
			noxServer.Objs.SetFirstObjectScriptID(1000000000)
			startCharacterSelectionSlideOut_4A50A0()
			characterSelectionAnimation_7139F8.AfterSlideOutCallback = legacy.Get_nox_game_showSelClass_4A4840()
		case 502:
			slotIndex, selected := saveListSelectedSlot(characterSelectionDetailColumn_713A14, len(characterSelectionSaves_713A18))
			if !selected {
				break
			}
			save := &characterSelectionSaves_713A18[slotIndex]
			savePath := save.Path()
			if savePath == "" {
				saveLog.Printf("save path is empty for slot %d", slotIndex)
				clientPlaySoundSpecial(sound.SoundNoCanDo, 100)
				clientPlaySoundSpecial(sound.SoundShellClick, 100)
				return gui.RawEventResp(1)
			}
			saveName := datapath.SaveNameFromPath(savePath)
			saveLog.Printf("loading slot %d: %q (%q, %q)", slotIndex, saveName, savePath, alloc.GoStringS(save.MapNameBuf[:]))
			var loadedSave server.SaveGameInfo
			if (!noxflags.HasGame(noxflags.GameModeCoop) || copySaveSlot_4DC100(saveName, common.SaveTmp) == nil) && legacy.ReadPlayerSavePreview_41A000(save.Path(), &loadedSave) != 0 {

				currentSave := clientCurSave()
				*currentSave = loadedSave
				noxClient.GamePopState()
				switch clientPlayerInfo().PlayerClass() {
				case player.Warrior:
					noxServer.setCurrentMapFilename_409D70("war01a.map")
				case player.Wizard:
					noxServer.setCurrentMapFilename_409D70("wiz01a.map")
				case player.Conjurer:
					noxServer.setCurrentMapFilename_409D70("con01a.map")
				}
				if noxflags.HasGame(noxflags.GameModeCoop) {
					beginSoloMapRestore()
					mapName := alloc.GoStringS(save.MapNameBuf[:])
					mapFileName := fmt.Sprintf("%s.map", mapName)
					mapPath, err := nox_client_checkSaveMapExistsTmp(mapFileName)
					if err != nil {
						mapPath = datapath.Maps(mapName, mapFileName)
					}
					setSoloSaveMapPath_4DB270(mapPath)
					noxServer.setCurrentMapFilename_409D70(mapFileName)
					legacy.SetCoopLoadPending_4DCC70(1)
					firstScriptObjectID, _ := readFirstSaveScriptObjectID_41D090(save.Path())
					noxServer.Objs.SetFirstObjectScriptID(server.ObjectScriptID(firstScriptObjectID))
				} else if soloQuestSelected_4D6F30() {
					setSoloQuestSavedStage_4DCE60(int(save.Stage))
					noxServer.setQuestMapName(alloc.GoStringS(save.MapNameBuf[:]))
					firstScriptObjectID, _ := readFirstSaveScriptObjectID_41D090(save.Path())
					noxServer.Objs.SetFirstObjectScriptID(server.ObjectScriptID(firstScriptObjectID))
				}
				setMainMenuLoadingTextHidden_4A24C0(false)
				startCharacterSelectionSlideOut_4A50A0()
				characterSelectionAnimation_7139F8.AfterSlideOutCallback = nil
			}
		case 503:
			slotIndex, selected := saveListSelectedSlot(characterSelectionDetailColumn_713A14, len(characterSelectionSaves_713A18))
			if !selected {
				break
			}
			save := &characterSelectionSaves_713A18[slotIndex]
			savePath := save.Path()
			var (
				confirmDeletion            func()
				dialogFlags                gui.DialogFlags
				dialogTitle, dialogMessage string
			)
			*memmap.PtrInt32(0x5D4594, characterDeleteSlotOffset_713A10) = int32(slotIndex)
			saveNamePendingDeletion_7139FC = datapath.SaveNameFromPath(savePath)
			if noxflags.HasGame(noxflags.GameModeCoop) && saveNamePendingDeletion_7139FC == common.SaveAuto {
				clientPlaySoundSpecial(sound.SoundNoCanDo, 100)
				confirmDeletion = nil
				dialogFlags = 33
				dialogMessage = strMan.GetStringInFile("GUISave.c:AutoSaveDeleteNotAllowed", "C:\\NoxPost\\src\\client\\shell\\selchar.c")
				dialogTitle = strMan.GetStringInFile("GUISave.c:AutoSaveDeleteTitle", "C:\\NoxPost\\src\\client\\shell\\selchar.c")
			} else {
				if savePath == "" {
					clientPlaySoundSpecial(sound.SoundNoCanDo, 100)
					clientPlaySoundSpecial(sound.SoundShellClick, 100)
					return gui.RawEventResp(1)
				}
				confirmDeletion = deleteSelectedSave_4A5C70
				dialogFlags = 56
				if noxflags.HasGame(noxflags.GameModeCoop) {
					dialogMessage = strMan.GetStringInFile("GUISave.c:DeleteSaveMessage", "C:\\NoxPost\\src\\client\\shell\\selchar.c")
					dialogTitle = strMan.GetStringInFile("GUISave.c:DeleteSaveTitle", "C:\\NoxPost\\src\\client\\shell\\selchar.c")
				} else {
					dialogMessage = strMan.GetStringInFile("GUISave.c:DeleteCharacterMessage", "C:\\NoxPost\\src\\client\\shell\\selchar.c")
					dialogTitle = strMan.GetStringInFile("GUISave.c:DeleteCharacterTitle", "C:\\NoxPost\\src\\client\\shell\\selchar.c")
				}
			}
			NewDialogWindow(nil, dialogTitle, dialogMessage, dialogFlags, confirmDeletion, nil)
		case 504, 505:
			held := &WindowControlHeld{Control: event.Control}
			characterSelectionList_7139F4.DispatchWindowMessage(held)
			characterSelectionDetailColumn_713A14.DispatchWindowMessage(held)
			characterSelectionDescriptionColumn_713A0C.DispatchWindowMessage(held)
		}
		clientPlaySoundSpecial(sound.SoundShellClick, 100)
		return gui.RawEventResp(1)
	}
	return nil
}

func readFirstSaveScriptObjectID_41D090(path string) (uint32, error) {
	cf, err := cryptfile.OpenFile(path, cryptfile.ReadOnly, crypt.SaveKey)
	if err != nil {
		return 0, err
	}
	defer cf.Close()
	var buf [4]byte
	for {
		_, err := cf.ReadWrite(buf[:4])
		if err == io.EOF {
			return 0, nil
		} else if err != nil {
			return 0, err
		}
		sectionID := binary.LittleEndian.Uint32(buf[:])
		if sectionID == 0 {
			return 0, nil
		}
		cf.ReadMaybeAlign(buf[:4])
		sectionSize := binary.LittleEndian.Uint32(buf[:])
		if sectionID == 10 {
			return readSaveScriptObjectIDSection_41D110(cf)
		}
		cf.Seek(int64(sectionSize), io.SeekCurrent)
	}
}

func readSaveScriptObjectIDSection_41D110(cf *cryptfile.CryptFile) (uint32, error) {
	if !noxflags.HasGame(noxflags.GameModeCoop) {
		return 0, nil
	}
	var buf [4]byte
	sectionVersion := uint16(5)
	binary.LittleEndian.PutUint16(buf[:], sectionVersion)
	_, err := cf.ReadWrite(buf[:2])
	sectionVersion = binary.LittleEndian.Uint16(buf[:])
	if int16(sectionVersion) <= 5 && int16(sectionVersion) >= 5 {
		buf = [4]byte{}
		_, err = cf.ReadWrite(buf[:4])
		firstScriptObjectID := binary.LittleEndian.Uint32(buf[:])
		return firstScriptObjectID, err
	}
	return uint32(sectionVersion), err
}

func initCampaignSaveWindow_46C730() int {
	win := newWindowFromFile(noxClient.GUI, "selchar.wnd", handleCampaignSaveWindow_46C920)
	campaignSaveWindow_6DCB7C = win
	if win == nil {
		return 0
	}
	win.Flags |= 32
	campaignSaveWindow_6DCB7C.SetInputProc(func(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
		return gui.RawEventResp(1)
	})
	campaignSaveList_6DCB80 = campaignSaveWindow_6DCB7C.ChildByID(510)
	campaignSaveDateColumn_6DCB84 = campaignSaveWindow_6DCB7C.ChildByID(511)
	campaignSaveDescriptionColumn_6DCB88 = campaignSaveWindow_6DCB7C.ChildByID(512)
	campaignSaveList_6DCB80.SetMessageProc(handleCampaignSaveWindow_46C920)
	campaignSaveDateColumn_6DCB84.SetParent(campaignSaveList_6DCB80)
	campaignSaveDescriptionColumn_6DCB88.SetParent(campaignSaveList_6DCB80)
	saveButton := campaignSaveWindow_6DCB7C.ChildByID(501)
	loadButton := campaignSaveWindow_6DCB7C.ChildByID(502)
	campaignSaveCloseButton_6DCB94 = campaignSaveWindow_6DCB7C.ChildByID(503)
	scrollUp := campaignSaveWindow_6DCB7C.ChildByID(504)
	scrollUp.Hide()
	scrollDown := campaignSaveWindow_6DCB7C.ChildByID(505)
	scrollDown.Hide()
	for i := uint(500); i <= 512; i++ {
		if child := campaignSaveWindow_6DCB7C.ChildByID(i); child != nil {
			child.Flags |= 1024
		}
	}
	sm := noxClient.Strings()
	saveButton.SetLocalizedText(func() string { return sm.GetString("GUISave.c:SaveGUISave") })
	loadButton.SetLocalizedText(func() string { return sm.GetString("GUISave.c:SaveGUILoad") })
	campaignSaveWindow_6DCB7C.SetPos(image.Point{
		X: (nox_win_width - campaignSaveWindow_6DCB7C.Size().X) / 2,
	})
	campaignSaveWindow_6DCB7C.Hide()
	legacy.Nox_xxx_wnd_46ABB0(campaignSaveWindow_6DCB7C, 0)
	return 1
}

// saveListSelectedSlot reads the original single-selection value through the
// native listbox query. PE32 WidgetData+48 is not a selection on LP64: that
// address belongs to the slider pointer, while selection lives in Go state.
func saveListSelectedSlot(list *gui.Window, count int) (int, bool) {
	if list == nil || count <= 0 {
		return -1, false
	}
	resp := list.DispatchWindowMessage(gui.AsWindowEvent(0x4014, 0, 0))
	if resp == nil {
		return -1, false
	}
	ind := gui.EventRespInt(resp)
	return ind, ind >= 0 && ind < count
}

func handleCampaignSaveWindow_46C920(window *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	c := noxClient
	switch ev := ev.(type) {
	case *WindowListSelection:
		ev2 := gui.AsWindowEvent(0x4013, ev.RowIndex, 0)
		campaignSaveList_6DCB80.DispatchWindowMessage(ev2)
		campaignSaveDateColumn_6DCB84.DispatchWindowMessage(ev2)
		campaignSaveDescriptionColumn_6DCB88.DispatchWindowMessage(ev2)
		return nil
	case *WindowControlActivated:
		clientPlaySoundSpecial(sound.SoundButtonPress, 100)
		switch ev.Control.ID() {
		case 501:
			saveNum, selected := saveListSelectedSlot(campaignSaveDateColumn_6DCB84, len(campaignSaveSlots_6D8588))
			if !selected {
				return nil
			}
			playerFlags := c.ClientPlayerUnit().Flags()
			if (playerFlags & 0x8000) != 0 {
				saveButton := window.ChildByID(501)
				legacy.Nox_xxx_wnd_46ABB0(saveButton, 0)
				return nil
			}
			if alloc.GoStringS(campaignSaveSlots_6D8588[saveNum].PathBuf[:]) != "" {
				path := datapath.SaveNameFromPath(alloc.GoStringS(campaignSaveSlots_6D8588[saveNum].PathBuf[:]))
				pathArr := memmap.PtrT[[16]byte](0x5D4594, 1082840)
				alloc.StrCopy(pathArr[:], path)
				campaignSaveWindow_6DCB7C.Capture(false)
				msg := strMan.GetStringInFile("GUISave.c:OverwriteSaveMessage", "GUISave.c")
				title := strMan.GetStringInFile("GUISave.c:OverwriteSaveTitle", "GUISave.c")
				NewDialogWindow(campaignSaveWindow_6DCB7C, title, msg, gui.DialogYesButton|gui.DialogNoButton|gui.DialogCloseOnResponse, func() {
					name := alloc.GoStringS(pathArr[:])
					SaveCoop(name)
					hideCampaignSaveWindow_46D6F0()
				}, func() {
					campaignSaveWindow_6DCB7C.Capture(true)
				})
				return nil
			}
			name := common.SaveAuto
			if saveNum != 0 {
				name = fmt.Sprintf(common.SaveFormat, saveNum)
			}
			SaveCoop(name)
			hideCampaignSaveWindow_46D6F0()
			return nil
		case 502:
			slotIndex, selected := saveListSelectedSlot(campaignSaveDateColumn_6DCB84, len(campaignSaveSlots_6D8588))
			if selected && alloc.GoStringS(campaignSaveSlots_6D8588[slotIndex].PathBuf[:]) != "" {
				if legacy.Nox_xxx_playerAnimCheck_4372B0() != 0 {
					loadSelectedCampaignSave_46CBD0()
					return nil
				}
				confirmLoadMessage := strMan.GetStringInFile("GUIQuit.c:ReallyLoadMessage", "C:\\NoxPost\\src\\client\\Gui\\GUISave.c")
				loadTitle := strMan.GetStringInFile("SelChar.c:LoadLabel", "C:\\NoxPost\\src\\client\\Gui\\GUISave.c")
				NewDialogWindow(nil, loadTitle, confirmLoadMessage, 24, loadSelectedCampaignSave_46CBD0, dismissActiveDialog_44A400)
				return nil
			}
			clientPlaySoundSpecial(sound.SoundNoCanDo, 100)
			return nil
		case 503:
			if legacy.BriefingActive_450560() != 0 {
				finishBriefingPlayback_450580()
				legacy.MusicModule.EndMusicOverride_43DDA0()
				nox_game_exit_xxx2()
				clearQuitStartFrame_446060()
				hideCampaignSaveWindow_46D6F0()
				return nil
			}
			hideCampaignSaveWindow_46D6F0()
			return nil
		}
		return nil
	}
	return nil
}

func loadSelectedCampaignSave_46CBD0() {
	i, selected := saveListSelectedSlot(campaignSaveDateColumn_6DCB84, len(campaignSaveSlots_6D8588))
	if !selected {
		return
	}
	if alloc.GoStringS(campaignSaveSlots_6D8588[i].PathBuf[:]) == "" {
		return
	}
	saveName := datapath.SaveNameFromPath(alloc.GoStringS(campaignSaveSlots_6D8588[i].PathBuf[:]))
	if !clientLoadCoopGame(saveName) {
		errorTitle := strMan.GetStringInFile("SaveErrorTitle", "GUISave.c")
		NewDialogWindow(nil, errorTitle, errorTitle, gui.DialogOKButton|gui.DialogCloseOnResponse, nil, nil)
	}
	if legacy.BriefingActive_450560() != 0 {
		finishBriefingWithFade_4505B0()
	}
	dismissActiveDialog_44A400()
	hideCampaignSaveWindow_46D6F0()
}

func finishBriefingWithFade_4505B0() {
	finishBriefingPlayback_450580()
	legacy.SetWorldDrawSuppressed_85B7C4(0)
	fadeDuration := int(nox_client_getIntroScreenDuration_44E3B0())
	noxClient.r.FadeInScreen(fadeDuration, true, finishBriefingFadeIn_44E320)
	legacy.SetWorldDrawSuppressed_85B7C4(1)
}

func finishBriefingPlayback_450580() {
	legacy.Dialogs.ClearDialogRequest_44D8F0()
	*memmap.PtrUint32(0x5D4594, legacy.BriefingReadyToFinishOffset_69F97C) = 1
	legacy.SetBriefingNarrationEnabled_69F48C(0)
	*memmap.PtrUint32(0x5D4594, legacy.BriefingPlaybackStartedAtOffset_69F4D0) = 0
	*memmap.PtrUint32(0x5D4594, legacy.BriefingPlaybackStartedAtOffset_69F4D0+4) = 0
}

func destroyCampaignSaveWindow_46CCB0() {
	campaignSaveWindow_6DCB7C.Destroy()
	campaignSaveWindow_6DCB7C = nil
	campaignSaveDateColumn_6DCB84 = nil
	campaignSaveDescriptionColumn_6DCB88 = nil
}
