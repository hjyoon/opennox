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
	classSelectionStringsFile = "C:\\NoxPost\\src\\client\\shell\\SelClass.c"
	classQuickbarSeedSlots    = 5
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
	classSelectAnimation *gui.Anim
	classSelectNext      *gui.Window
	classSelectRoot      *gui.Window
	classSelectProfile   *server.PlayerInfo
)

func showCharacterClass() int32 {
	QuestJournalDelete5007E0("*:*")
	SetOptionsBackEnabled_4A1BE0(1)
	classSelectProfile = ClientHostProfile_431770()
	GetClient().GameAddStateCode(client.StateClassSelect)
	root := Nox_new_window_from_file("SelClass.wnd", classSelectionEvent)
	classSelectRoot = root
	if root == nil {
		return 0
	}
	root.SetMessageProcC(classSelectionIDs.event)
	root.SetInputProcC(MenuEscapeCallback_4A18E0())
	animation := CreateMenuSlideAnimation_43C5B0(root, 0, 0, 0, -460, 0, 20, 0, -40)
	classSelectAnimation = animation
	if animation == nil {
		return 0
	}
	animation.StateID = client.StateClassSelect
	animation.SlideOutStartCallback = classSelectionIDs.startOut
	animation.SlideOutDoneCallback = classSelectionIDs.doneOut
	for _, id := range [...]uint{601, 603, 602} {
		root.ChildByID(id).SetDrawC(classSelectionIDs.draw)
	}
	classSelectNext = root.ChildByID(610)
	*memmap.PtrUint32(0x5D4594, 1307740) = 0
	SetBackButtonLabel_4A19F0("OptsBack.wnd:Back")
	ClearQuickbarSlots_4602F0()
	return 1
}

func classSelectionStartOut() int32 {
	classSelectAnimation.SetState(gui.AnimOut)
	SetMenuAnimationState_43BE40(2)
	Nox_xxx_clientPlaySoundSpecial_452D80(923, 100)
	return 1
}

func classSelectionDoneOut() int32 {
	done := classSelectAnimation.AfterSlideOutCallback
	classSelectAnimation.Free()
	classSelectRoot.Destroy()
	classSelectAnimation = nil
	classSelectRoot = nil
	classSelectNext = nil
	gui.CallAnimationProc(done)
	return 1
}

func classSelectionDraw(win *gui.Window, _ *gui.WindowData) int {
	if memmap.Uint32(0x5D4594, 1307740) != uint32(win.ID()) {
		pos, size := win.GlobalPos(), win.Size()
		GetClient().R2().DrawRectFilledAlpha(int(int32(pos.X)), int(int32(pos.Y)), int(int32(size.X)), int(int32(size.Y)))
	}
	return 1
}

func classSelectionEvent(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
	if event.EventCode() != 16389 && event.EventCode() != 16391 {
		return nil
	}
	word, _ := event.EventArgsC()
	source := (*gui.Window)(alloc.PointerFromNativeWord(word))
	if classSelectionHandleEvent(event.EventCode(), source) != 0 {
		return gui.RawEventResp(1)
	}
	return nil
}

func classSelectionHandleEvent(event int, source *gui.Window) int32 {
	switch event {
	case 16389:
		id := source.ID()
		if id >= 601 && id <= 603 {
			index := id - 601
			classSelectNext.SetEnabled(true)
			description := classSelectRoot.ChildByID(605)
			classSelectProfile.SetPlayerClass(player.Class(index))
			key := alloc.GoString((*byte)(memmap.PtrOff(0x587000, 170220+8*uintptr(index))))
			text := loadLocalizedString(key, classSelectionStringsFile)
			description.DispatchWindowMessage(gui.AsWindowPointerEvent(16385, unsafe.Pointer(text), 0))
			*memmap.PtrUint32(0x5D4594, 1307740) = uint32(id)
		}
		Nox_xxx_clientPlaySoundSpecial_452D80(920, 100)
		return 1
	case 16391:
		id := source.ID()
		if id >= 601 && id <= 603 {
			return 1
		}
		if id == 610 {
			if noxflags.HasGame(noxflags.GameOnline) && !noxflags.HasGame(noxflags.GameModeQuest) {
				quest := *legacyQuestStateWord(QuestModeSelectionOffset_750454) != 0 || *legacyQuestStateWord(QuestJoinSelectionOffset_750458) != 0
				classSelectionInitialQuickbar_4A4B70(int32(bool2int(quest)))
			}
			classSelectionStartOut()
			classSelectAnimation.AfterSlideOutCallback = classSelectionIDs.color
		}
		Nox_xxx_clientPlaySoundSpecial_452D80(921, 100)
		return 1
	default:
		return 0
	}
}

// classSelectionInitialQuickbar_4A4B70 starts at PE32 file offset 0x0A4B70.
func classSelectionInitialQuickbar_4A4B70(clearSlots int32) uintptr {
	seedClass := classSelectProfile.PlayerClass()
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
	if classSelectProfile.PlayerClass() != player.Warrior {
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
