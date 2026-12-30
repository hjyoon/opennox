package legacy

import (
	spelllib "github.com/opennox/libs/spell"
	"github.com/opennox/libs/things"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/sound"
)

// startBookPageAnimation stores the input tick used by the page transition at
// GAME.EXE 0045B167, PE32 file offset 0x05B167.
func startBookPageAnimation(ref *ImageRef) {
	if ref == nil || ref.IndexOrAnimation == nil {
		return
	}
	animation := (*ImageRefAnim)(ref.IndexOrAnimation)
	animation.StartInputTick = uint32(GetClient().GetInputSeq())
}

func setBookWidgetHidden(win *gui.Window, hidden int) int32 {
	if win == nil {
		return -2
	}
	win.SetHidden(hidden != 0)
	return 0
}

func playBookSound(id sound.ID) { Nox_xxx_clientPlaySoundSpecial_452D80(id, 100) }

func bookSpellHasFlags(id, flags int32) bool {
	return GetServer().S().Spells.HasFlags(spelllib.ID(id), things.SpellFlags(flags))
}

func bookTabTooltip(id uint32) int32 {
	switch id {
	case 1310:
		key := "ToolTipSpellTab"
		if currentBookPlayer().PlayerClass() == 0 {
			key = "ToolTipAbilityTab"
		}
		SetCursorTooltipUTF16_4776B0(bookLocalizedText(key))
	case 1320:
		SetCursorTooltipUTF16_4776B0(bookLocalizedText("ToolTipGuideTab"))
	}
	return 1
}

func game2BookInputBlocked() bool {
	return clientBookStateStorage.rewardActive == 1 || (localQuickbarPlayerHasFlag(2) && clientUIWords.shopActive_6E0914 == 0 && clientUIWords.npcDialogActive_6E6A54 == 0)
}

func handleBookNextPage(event int) int32 {
	state := clientBookStateStorage
	if state.rewardActive == 1 {
		return 1
	}
	if event == 10 {
		Nox_client_toggleSpellbook_45AC70()
		return 1
	}
	if localQuickbarPlayerHasFlag(2) && clientUIWords.shopActive_6E0914 == 0 && clientUIWords.npcDialogActive_6E6A54 == 0 {
		return 1
	}
	if event != 5 {
		return 0
	}
	setBookWidgetHidden(bookDetailStorage.leftArrow, 0)
	if state.showDetailPage != 0 {
		// DWORD addition occurs before the unsigned C comparison.
		if uint32(state.listPage)+1 < uint32(*game2BookU(1046940)) {
			state.listPage++
		} else {
			state.entryIndex = 0
			state.showDetailPage = 0
			setBookWidgetHidden(bookDetailStorage.pageIcon, 0)
		}
		setBookPageAnimation(bookDetailStorage.forward, state.guideMode != 0)
		state.pageMode = 2
		startBookPageAnimation(bookDetailStorage.forward)
		playBookSound(788)
		return 1
	}
	if uint32(state.entryIndex) < *game2BookU(1047508)-uint32(state.hiddenEntryCount)-1 {
		state.entryIndex++
		setBookPageAnimation(bookDetailStorage.forward, state.guideMode != 0)
		state.pageMode = 2
		startBookPageAnimation(bookDetailStorage.forward)
		playBookSound(788)
	}
	return 1
}

func handleBookPreviousPage(event int) int32 {
	state := clientBookStateStorage
	if state.rewardActive == 1 {
		return 1
	}
	if event == 10 {
		Nox_client_toggleSpellbook_45AC70()
		return 1
	}
	if localQuickbarPlayerHasFlag(2) && clientUIWords.shopActive_6E0914 == 0 && clientUIWords.npcDialogActive_6E6A54 == 0 {
		return 1
	}
	if event != 5 {
		return 0
	}
	setBookWidgetHidden(bookDetailStorage.rightArrow, 0)
	if state.showDetailPage == 0 {
		if int32(state.entryIndex) < int32(*game2BookU(1047508))-int32(state.hiddenEntryCount) {
			if int32(state.entryIndex) <= 0 {
				state.showDetailPage = 1
				state.listPage = uint32(*game2BookU(1046940) - 1)
				setBookWidgetHidden(bookDetailStorage.pageIcon, 1)
			} else {
				state.entryIndex--
			}
		} else {
			state.showDetailPage = 1
			state.listPage = 0
			setBookWidgetHidden(bookDetailStorage.pageIcon, 1)
		}
	} else {
		if state.listPage == 0 {
			return 1
		}
		state.listPage--
	}
	setBookPageAnimation(bookDetailStorage.backward, state.guideMode != 0)
	state.pageMode = 3
	startBookPageAnimation(bookDetailStorage.backward)
	playBookSound(788)
	return 1
}

func handleBookTab(id, event uint32) int32 {
	state := clientBookStateStorage
	player := currentBookPlayer()
	changed := false
	if game2BookInputBlocked() {
		return 1
	}
	if event != 5 {
		if event <= 5 || event > 7 {
			return 0
		}
		return 1
	}
	if id == 1310 {
		if state.guideMode != 0 {
			setBookPageMode(0)
			if sortBookEntries(int32(player.PlayerClass())) == 0 {
				setBookPageMode(1)
				sortBookEntries(int32(player.PlayerClass()))
				playBookSound(925)
				return 1
			}
			changed = true
		}
		if state.showDetailPage == 0 || state.listPage != 0 || changed {
			state.showDetailPage = 1
			state.listPage = 0
			playBookSound(788)
			state.pageMode = 3
			startBookPageAnimation(bookDetailStorage.backward)
			setBookPageAnimation(bookDetailStorage.backward, false)
			setBookWidgetHidden(bookDetailStorage.pageIcon, 1)
			setBookWidgetHidden(bookDetailStorage.rightArrow, 0)
			bookWindowStorage.list.Capture(false)
			GetClient().Cli().ClearDraggedSpell_477660()
		}
		return 1
	}
	if id != 1320 {
		return 1
	}
	if state.guideMode != 1 {
		setBookPageMode(1)
		if sortBookEntries(int32(player.PlayerClass())) == 0 {
			setBookPageMode(0)
			sortBookEntries(int32(player.PlayerClass()))
			playBookSound(925)
			return 1
		}
		changed = true
	}
	if state.showDetailPage != 0 && state.listPage == 0 && !changed {
		return 1
	}
	state.showDetailPage = 1
	state.listPage = 0
	playBookSound(788)
	ref := bookDetailStorage.backward
	state.pageMode = 3
	if changed {
		ref = bookDetailStorage.forward
		state.pageMode = 2
	}
	startBookPageAnimation(ref)
	setBookPageAnimation(ref, true)
	setBookWidgetHidden(bookDetailStorage.pageIcon, 1)
	setBookWidgetHidden(bookDetailStorage.rightArrow, 0)
	bookWindowStorage.list.Capture(false)
	GetClient().Cli().ClearDraggedSpell_477660()
	return 1
}

func handleBookList(win *gui.Window, event, pos uint32) int32 {
	state := clientBookStateStorage
	player := currentBookPlayer()
	y := int32(uint32(pos) >> 16)
	x := int32(uint16(pos))
	if game2BookInputBlocked() {
		return 1
	}
	if state.showDetailPage == 0 {
		if event >= 5 {
			if event <= 8 {
				return 1
			}
			if event == 11 {
				Nox_client_toggleSpellbook_45AC70()
				return 1
			}
		}
		return 0
	}
	state.lineHeight = uint32(GetClient().R2().FontHeight(nil) + 2)
	rows := int32(uint32(141)/uint32(state.lineHeight) - 1)
	off := win.Offs()
	wx, wy := uint32(off.X), uint32(off.Y)
	switch event {
	case 5:
		if localQuickbarPlayerHasFlag(2) {
			return 1
		}
		state.listDragY = uint32(y)
		dy := int32(uint32(y) - uint32(wy) - 19)
		state.listDragX = uint32(x)
		if dy < 0 {
			state.listDragIndex = ^uint32(0)
			return 1
		}
		row := dy / int32(state.lineHeight)
		if row >= rows {
			state.listDragIndex = ^uint32(0)
			return 1
		}
		if x-int32(wx) > 145 {
			row += rows
		}
		state.listDragIndex = uint32(uint32(2*rows)*uint32(state.listPage) + uint32(row))
		win.Capture(true)
		index := uint32(state.listDragIndex)
		if index >= *game2BookU(1047508)-uint32(state.hiddenEntryCount) {
			state.listDragIndex = ^uint32(0)
			return 1
		}
		class := player.PlayerClass()
		if class == 0 && state.pageMode == 0 {
			state.listDragID = uint32(game2BookID(index))
		} else if class != 2 || state.pageMode != 1 {
			if state.pageMode != 0 {
				return 1
			}
			state.listDragID = uint32(game2BookID(index))
		} else {
			if player.SpellLvl[134] == 0 && (!noxflags.HasGame(noxflags.GameOnline) || noxflags.HasGame(noxflags.GameModeQuest)) {
				win.Capture(false)
				moveBookToPage(int32(index))
				state.listDragID = 0
				state.listDragIndex = ^uint32(0)
				return 1
			}
			state.listDragID = uint32(game2BookID(index) + 74)
		}
		GetClient().Cli().StoreDraggedSpell_477640(state.listDragID, 1)
		playBookSound(793)
		return 1
	case 6, 7:
		if int32(state.listDragIndex) >= 0 {
			dx := int32(uint32(state.listDragX) - uint32(x))
			if dx < 0 {
				dx = int32(uint32(x) - uint32(state.listDragX))
			}
			dy := int32(0)
			if dx < 5 {
				dy = int32(uint32(state.listDragY) - uint32(y))
				if dy < 0 {
					dy = int32(uint32(y) - uint32(state.listDragY))
				}
			}
			if dx >= 5 || dy >= 5 {
				quickbarDropSpell(int32(state.listDragID), 0, x, y, nil)
			} else {
				moveBookToPage(int32(state.listDragIndex))
			}
		}
		if GetClient().Cli().GUI.Captured() != nil {
			win.Capture(false)
		}
		GetClient().Cli().ClearDraggedSpell_477660()
		return 1
	case 8:
		return 1
	case 11:
		Nox_client_toggleSpellbook_45AC70()
		return 1
	default:
		return 0
	}
}

func moveBookToPage(index int32) int32 {
	state := clientBookStateStorage
	state.showDetailPage = 0
	state.entryIndex = uint32(index)
	state.listPage = 99
	setBookPageAnimation(bookDetailStorage.forward, state.guideMode != 0)
	state.pageMode = 2
	startBookPageAnimation(bookDetailStorage.forward)
	playBookSound(788)
	setBookWidgetHidden(bookDetailStorage.pageIcon, 0)
	setBookWidgetHidden(bookDetailStorage.leftArrow, 0)
	return setBookWidgetHidden(bookDetailStorage.rightArrow, 0)
}

func drawBookPageIcon(win *gui.Window, _ *gui.WindowData) int {
	player, state := currentBookPlayer(), clientBookStateStorage
	var handle noxrender.ImageHandle
	if state.pageMode != 0 {
		if state.pageMode != 1 || player.PlayerClass() != 2 ||
			(player.SpellLvl[134] == 0 && (!noxflags.HasGame(noxflags.GameOnline) || noxflags.HasGame(noxflags.GameModeQuest))) {
			return 1
		}
		handle = noxrender.ImageHandle(Nox_xxx_spellIcon_424A90(int(int32(game2BookID(state.entryIndex) + 74))))
	} else if player.PlayerClass() != 0 {
		handle = noxrender.ImageHandle(Nox_xxx_spellIcon_424A90(int(int32(game2BookID(state.entryIndex)))))
	} else {
		handle = AbilityIcon_425310(int(int32(game2BookID(state.entryIndex))), 0)
	}
	if handle != nil {
		render := GetClient().R2()
		render.DrawImageAt(render.GetBag().AsImage(handle), win.GlobalPos())
	}
	return 1
}

func handleBookPageIcon(win *gui.Window, event int, pos uint32) int32 {
	state := clientBookStateStorage
	player := currentBookPlayer()
	y := int32(uint32(pos) >> 16)
	x := int32(uint16(pos))
	if localQuickbarPlayerHasFlag(2) {
		return 1
	}
	if state.pageMode == 1 {
		class := player.PlayerClass()
		if class == 1 || class == 0 || (!noxflags.HasGame(noxflags.GameOnline) && !noxflags.HasGame(noxflags.GameModeQuest) && player.SpellLvl[134] == 0) {
			return 0
		}
	}
	drag := func(id uint32) {
		state.pageDragID = uint32(id)
		GetClient().Cli().StoreDraggedSpell_477640(id, 1)
		win.Capture(true)
		playBookSound(793)
	}
	finish := func(clear bool) {
		if clear {
			state.pageDragID = 0
			win.Capture(false)
		}
		GetClient().Cli().ClearDraggedSpell_477660()
	}
	switch event {
	case 5:
		if GetClient().Cli().GUI.Captured() != nil || state.pageDragID != 0 {
			return 1
		}
		if player.PlayerClass() == 0 && state.pageMode == 0 {
			drag(game2BookID(uint32(state.entryIndex)))
			return 1
		}
		if player.PlayerClass() == 2 && state.pageMode == 1 {
			drag(game2BookID(uint32(state.entryIndex)) + 74)
			return 1
		}
		if state.pageMode != 0 {
			return 1
		}
		id := game2BookID(uint32(state.entryIndex))
		state.pageDragID = uint32(id)
		if !bookSpellHasFlags(int32(id), 0x15000) {
			drag(id)
		} else {
			state.pageDragID = 0
		}
		return 1
	case 6, 7:
		if state.pageDragID == 0 {
			return 1
		}
		id := int32(state.pageDragID)
		if !quickbarWindowContains(win, x, y) {
			if QuickbarSpellTargeting_460650() != 0 {
				queueQuickbarCast(id, false)
			} else if quickbarControlStorage.targetingAbility != 0 {
				sendPendingQuickbarAbility_4611B0()
			} else {
				quickbarDropSpell(id, 0, x, y, nil)
			}
			finish(true)
			return 1
		}
		if player.PlayerClass() != 0 {
			if QuickbarSpellTargeting_460650() != 0 {
				setQuickbarSpellCursor_45DF60(0, 0)
				finish(true)
				return 1
			}
			if !bookSpellHasFlags(id, 0x600) {
				setQuickbarSpellCursor_45DF60(id, 0)
				finish(false)
				return 1
			}
			if setQuickbarSpellCursor_45DF60(id, 1) != 0 {
				finish(true)
				return 1
			}
		} else {
			if quickbarControlStorage.targetingAbility != 0 {
				setQuickbarAbilityCursor_45DFC0(0)
				finish(true)
				return 1
			}
			if setQuickbarAbilityCursor_45DFC0(id) != 0 {
				finish(true)
				return 1
			}
		}
		finish(false)
		return 1
	case 8:
		return 1
	default:
		return 0
	}
}
