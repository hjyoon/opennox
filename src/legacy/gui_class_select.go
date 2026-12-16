package legacy

import (
	"unsafe"

	"github.com/opennox/libs/player"
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const (
	classSelectionStringsFile   = "C:\\NoxPost\\src\\client\\shell\\SelClass.c"
	classQuickbarSeedSlots      = 5
	classSelectionFirstChoiceID = 601
	classSelectionLastChoiceID  = 603
	classSelectionDescriptionID = 605
	classSelectionContinueID    = 610

	classSelectionDescriptionKeysOffset_5B08E0 = 0x5B08E0 - 0x587000 // 004A4B2E reads the chosen class's key pointer.
	classSelectionHighlightedIDOffset_7139F0   = 0x7139F0 - 0x5D4594 // 004A49D1 reads the highlighted control ID.
)

// GAME.EXE 004A4B84 selects one of these packed tables through 005B08AC.
var classQuickbarSeedTables_5B08AC = [...]struct{ offset, length uintptr }{
	player.Warrior:  {0x5B0878 - 0x587000, 12},
	player.Wizard:   {0x5B0884 - 0x587000, 20},
	player.Conjurer: {0x5B0898 - 0x587000, 20},
}

type classSelectionIdentities struct {
	event, draw, startOut, doneOut, color unsafe.Pointer
}

var (
	classSelectionAnimation_7139E8      *gui.Anim
	classSelectionContinueButton_7139E4 *gui.Window
	classSelectionWindow_7139EC         *gui.Window
	classSelectionProfile_7139E0        *server.PlayerInfo
)

// showCharacterClass_4A4840 opens the class selection at PE32 file offset 0x0A4840.
func showCharacterClass_4A4840() int32 {
	QuestJournalDelete5007E0("*:*")
	SetOptionsBackEnabled_4A1BE0(1)
	classSelectionProfile_7139E0 = ClientHostProfile_431770()
	GetClient().GameAddStateCode(client.StateClassSelect)
	root := Nox_new_window_from_file("SelClass.wnd", classSelectionEvent)
	classSelectionWindow_7139EC = root
	if root == nil {
		return 0
	}
	root.SetMessageProcC(classSelectionIDs.event)
	root.SetInputProcC(MenuEscapeCallback_4A18E0())
	animation := CreateMenuSlideAnimation_43C5B0(root, 0, 0, 0, -460, 0, 20, 0, -40)
	classSelectionAnimation_7139E8 = animation
	if animation == nil {
		return 0
	}
	animation.StateID = client.StateClassSelect
	animation.SlideOutStartCallback = classSelectionIDs.startOut
	animation.SlideOutDoneCallback = classSelectionIDs.doneOut
	for _, id := range [...]uint{classSelectionFirstChoiceID, classSelectionLastChoiceID, classSelectionFirstChoiceID + 1} {
		root.ChildByID(id).SetDrawC(classSelectionIDs.draw)
	}
	classSelectionContinueButton_7139E4 = root.ChildByID(classSelectionContinueID)
	*memmap.PtrUint32(0x5D4594, classSelectionHighlightedIDOffset_7139F0) = 0
	SetBackButtonLabel_4A19F0("OptsBack.wnd:Back")
	ClearQuickbarSlots_4602F0()
	return 1
}

func startClassSelectionSlideOut_4A4970() int32 {
	classSelectionAnimation_7139E8.SetState(gui.AnimOut)
	SetMenuAnimationState_43BE40(2)
	Nox_xxx_clientPlaySoundSpecial_452D80(923, 100)
	return 1
}

func finishClassSelectionSlideOut_4A49A0() int32 {
	done := classSelectionAnimation_7139E8.AfterSlideOutCallback
	classSelectionAnimation_7139E8.Free()
	classSelectionWindow_7139EC.Destroy()
	classSelectionAnimation_7139E8 = nil
	classSelectionWindow_7139EC = nil
	classSelectionContinueButton_7139E4 = nil
	gui.CallAnimationProc(done)
	return 1
}

func drawClassSelectionChoice_4A49D0(win *gui.Window, _ *gui.WindowData) int {
	if memmap.Uint32(0x5D4594, classSelectionHighlightedIDOffset_7139F0) != uint32(win.ID()) {
		pos, size := win.GlobalPos(), win.Size()
		GetClient().R2().DrawRectFilledAlpha(int(int32(pos.X)), int(int32(pos.Y)), int(int32(size.X)), int(int32(size.Y)))
	}
	return 1
}

func classSelectionEvent(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
	eventCode := event.EventCode()
	if eventCode != gui.EventControlMouseEnter && eventCode != gui.EventControlActivated {
		return nil
	}
	word, _ := event.EventArgsC()
	source := (*gui.Window)(alloc.PointerFromNativeWord(word))
	if handleClassSelectionEvent_4A4A20(eventCode, source) != 0 {
		return gui.RawEventResp(1)
	}
	return nil
}

// handleClassSelectionEvent_4A4A20 handles choice and confirmation at PE32 0x0A4A20.
func handleClassSelectionEvent_4A4A20(event int, source *gui.Window) int32 {
	switch event {
	case gui.EventControlMouseEnter:
		id := source.ID()
		if id >= classSelectionFirstChoiceID && id <= classSelectionLastChoiceID {
			classSelectionContinueButton_7139E4.SetEnabled(true)
			description := classSelectionWindow_7139EC.ChildByID(classSelectionDescriptionID)
			class := player.Class(id - classSelectionFirstChoiceID)
			classSelectionProfile_7139E0.SetPlayerClass(class)
			keySlot := memmap.PtrPtr(0x587000, classSelectionDescriptionKeysOffset_5B08E0+4*uintptr(class))
			key := alloc.GoString((*byte)(*keySlot))
			text := loadLocalizedString(key, classSelectionStringsFile)
			description.DispatchWindowMessage(gui.AsWindowPointerEvent(gui.EventStaticTextSetText, unsafe.Pointer(text), 0))
			*memmap.PtrUint32(0x5D4594, classSelectionHighlightedIDOffset_7139F0) = uint32(id)
		}
		Nox_xxx_clientPlaySoundSpecial_452D80(920, 100)
		return 1
	case gui.EventControlActivated:
		id := source.ID()
		if id >= classSelectionFirstChoiceID && id <= classSelectionLastChoiceID {
			return 1
		}
		if id == classSelectionContinueID {
			if noxflags.HasGame(noxflags.GameOnline) && !noxflags.HasGame(noxflags.GameModeQuest) {
				quest := *legacyQuestStateWord(QuestModeSelectionOffset_750454) != 0 || *legacyQuestStateWord(QuestJoinSelectionOffset_750458) != 0
				classSelectionInitialQuickbar_4A4B70(int32(bool2int(quest)))
			}
			startClassSelectionSlideOut_4A4970()
			classSelectionAnimation_7139E8.AfterSlideOutCallback = classSelectionIDs.color
		}
		Nox_xxx_clientPlaySoundSpecial_452D80(921, 100)
		return 1
	default:
		return 0
	}
}

// classSelectionInitialQuickbar_4A4B70 starts at PE32 file offset 0x0A4B70.
func classSelectionInitialQuickbar_4A4B70(clearSlots int32) uintptr {
	seedClass := classSelectionProfile_7139E0.PlayerClass()
	if int(seedClass) >= len(classQuickbarSeedTables_5B08AC) {
		return 0
	}
	table := classQuickbarSeedTables_5B08AC[seedClass]
	seeds := memmap.Slice(0x587000, table.offset)[:table.length]
	seedCount := 0
	for seedCount < len(seeds)/classQuickbarSeedSlots && seeds[seedCount*classQuickbarSeedSlots] != 0 {
		seedCount++
	}
	if seedCount == 0 {
		return uintptr(seedClass)
	}
	seedIndex := commonRandomIntMinMax(0, int32(seedCount-1))
	selectedSlots := &[classQuickbarSeedSlots]byte{}
	if clearSlots != 1 {
		selectedSlots = (*[classQuickbarSeedSlots]byte)(seeds[int(seedIndex)*classQuickbarSeedSlots:])
	}
	// The profile is reloaded at 004A4BD0. The seed still comes from the
	// table selected before the random draw, with each slot read when inserted.
	if classSelectionProfile_7139E0.PlayerClass() != player.Warrior {
		for row := range int32(5) {
			setQuickbarRow(row)
			for slot := range int32(classQuickbarSeedSlots) {
				quickbarInsertBook45DBE0(2, int32(selectedSlots[slot]), slot)
			}
		}
		return uintptr(setQuickbarRow(0))
	}
	setQuickbarRow(0)
	var result uintptr
	for slot := range int32(classQuickbarSeedSlots) {
		result = quickbarInsertBook45DBE0(3, int32(selectedSlots[slot]), slot)
	}
	return result
}
