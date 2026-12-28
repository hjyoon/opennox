package legacy

import (
	"unsafe"

	"github.com/opennox/libs/player"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/things"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const bookStringsFile = "C:\\NoxPost\\src\\Client\\Gui\\guibook.c"

func game2BookU(off uintptr) *uint32  { return memmap.PtrUint32(0x5D4594, off) }
func game2BookID(index uint32) uint32 { return *game2BookU(1046960 + 4*uintptr(index)) }

func currentBookPlayer() *server.Player {
	return (*server.Player)(alloc.PointerFromNativeWord(clientBookStateStorage.playerWord))
}

func compareBookEntriesByName_45ABC0(left, right uint32) int {
	id1, id2 := int(int32(left)), int(int32(right))
	var first, second *uint16
	if clientBookStateStorage.pageMode == 1 {
		first, second = fieldGuideNameWide(id1), fieldGuideNameWide(id2)
	} else if currentBookPlayer().PlayerClass() != 0 {
		first, second = spellTitleWide(id1), spellTitleWide(id2)
	} else {
		first, second = bookAbilityTitleWide(id1), bookAbilityTitleWide(id2)
	}
	if first != nil && second != nil {
		return int(compareLegacyStringWide(first, second))
	}
	return 0
}

func fieldGuideNameWide(id int) *uint16 {
	if id > 0 && id < len(fieldGuides) && fieldGuides[id].thingType != 0 {
		return fieldGuides[id].name
	}
	return nil
}

func spellTitleWide(id int) *uint16 {
	if value, ok := Nox_xxx_spellTitle_424930(id); ok {
		return alloc.InternCString16(value)
	}
	return nil
}

func bookAbilityTitleWide(id int) *uint16 {
	return alloc.InternCString16(AbilityDisplayName_425260(id))
}

func Nox_client_toggleSpellbook_45AC70() {
	win := bookWindowStorage.list
	if win == nil || win.GetFlags().IsHidden() {
		Nox_xxx_bookShowMB_45AD70(0)
	} else {
		Nox_xxx_bookHideMB_45ACA0(0)
	}
}

func Nox_xxx_bookHideMB_45ACA0(animate int) int {
	win, state := bookWindowStorage.list, clientBookStateStorage
	if win == nil || win.GetFlags().IsHidden() || state.rewardActive == 1 {
		return 0
	}
	state.openRequested = 0
	g := GetClient().Cli().GUI
	g.ViewportMarginsDirty_973F78 = 1
	state.pageMode = uint32(bool2int(state.guideMode != 0))
	if g.Captured() == win {
		win.Capture(false)
	}
	win.Hide()
	Nox_xxx_clientPlaySoundSpecial_452D80(787, 100)
	if int32(animate) != 0 {
		state.showDetailPage = 1
		state.listPage = 0
		bookDetailStorage.pageIcon.Hide()
	}
	if GetClient().Cli().DraggedSpellSource_477670() == 1 {
		GetClient().Cli().ClearDraggedSpell_477660()
	}
	return 1
}

func sortBookEntries(class int32) int32 {
	state := clientBookStateStorage
	player := currentBookPlayer()
	render := GetClient().R2()
	state.lineHeight = uint32(int32(render.FontHeight(render.GetFonts().AsFont(nil))) + 2)
	count := game2BookU(1047508)
	*count = 0
	state.hiddenEntryCount = 0
	perPage := 2*(141/state.lineHeight) - 2
	var found int32
	appendID := func(id uint32) {
		found = 1
		*game2BookU(1046960 + 4*uintptr(*count)) = id
		(*count)++
	}
	known := func(id int, guide bool) bool {
		if noxflags.HasGame(0x2000) && !noxflags.HasGame(4096) {
			return true
		}
		if guide {
			return player.BeastScrollLvl[id] != 0
		}
		return player.SpellLvl[id] != 0
	}
	switch {
	case state.pageMode == 1:
		for id := 1; id < len(fieldGuides); id++ {
			if fieldGuides[id].thingType != 0 && known(id, true) &&
				(noxflags.HasGame(noxflags.GameModeQuest) || id < 37 || id > 40) {
				appendID(uint32(id))
			}
		}
	case class != 0:
		spells := &GetServer().S().Spells
		for id := spells.FirstValid(); id != 0; id = spells.NextValid(id) {
			if id != 34 && playerCheckSpellClass57AEA0(class, int32(id)) == 0 && known(int(id), false) {
				if spells.HasFlags(id, things.SpellFlags(0x15000)) {
					state.hiddenEntryCount++
				}
				if !spells.HasFlags(id, things.SpellFlags(0x2000)) {
					appendID(uint32(id))
				}
			}
		}
	default:
		for id := int(int32(FirstLoadedAbility_425330())); id != 0; id = int(int32(NextLoadedAbility_425350(id))) {
			if known(id, false) {
				appendID(uint32(id))
			}
		}
	}
	n := *count - min(*count, state.hiddenEntryCount)
	*game2BookU(1046940) = n/perPage + 1
	legacycrt.Sort_56624F(unsafe.Slice(game2BookU(1046960), int(n)), func(left, right *uint32) int {
		return compareBookEntriesByName_45ABC0(*left, *right)
	})
	return found
}

func openBook(force int32) {
	if EscapeMenuVisible_446360() != 0 || inGameOptionsVisible() || gameInputBindingsVisible_4C4280() {
		return
	}
	if force != 0 || !pauseFXStateNative57AF30.active {
		state := clientBookStateStorage
		state.openRequested = 1
		state.pageMode = uint32(bool2int(state.guideMode != 0))
		bookWindowStorage.list.ShowModal()
		Nox_xxx_clientPlaySoundSpecial_452D80(sound.SoundBookOpen, 100)
	}
}

func Nox_xxx_bookShowMB_45AD70(force int) {
	if memmap.Int32(0x5D4594, InGameHUDHiddenOffset_6E0174) != 0 {
		return
	}
	if Nox_xxx_playerAnimCheck_4372B0() != 0 && noxflags.HasGame(noxflags.GameModeCoop) {
		return
	}
	if player := LocalClientPlayer_853BB0(); player == nil || sortBookEntries(int32(player.PlayerClass())) != 0 {
		openBook(int32(force))
		return
	}
	printOriginalLocalizedCenterMessage_445490("EmptyBook", bookStringsFile)
	Nox_xxx_clientPlaySoundSpecial_452D80(sound.SoundNoCanDo, 100)
}

func playerCheckSpellClass57AEA0(class, id int32) int32 {
	const incompatible = 9
	flags := GetServer().S().Spells.Flags(spell.ID(id))
	var classFlag things.SpellFlags
	switch class {
	case int32(player.Wizard):
		classFlag = things.SpellClassWizard
	case int32(player.Conjurer):
		classFlag = things.SpellClassConjurer
	default:
		return incompatible
	}
	if flags.Has(things.SpellClassAny | classFlag) {
		return 0
	}
	return incompatible
}
