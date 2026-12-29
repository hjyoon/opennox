package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const BriefingModeCredits = 255

type briefingStateNative struct {
	outer                *gui.Window // PE32 0069F498. GAME.EXE 0044E5A4 stores the root window.
	panel                *gui.Window // PE32 0069F494. GAME.EXE 0044E5D7 stores the briefing panel.
	previewFont          unsafe.Pointer
	dialogPath           *byte  // PE32 0069F49C. GAME.EXE 0044E3F3 reads the narration file.
	mode                 uint32 // PE32 0069F488. GAME.EXE 0045020D stores the briefing mode.
	readyForDialogEnd    uint32 // PE32 0069F4A0. GAME.EXE 0044E7BA checks readiness before finishing.
	active               uint32 // PE32 0069F4B0. GAME.EXE 00450170 sets the active word.
	dialogEnabled_5A4FE0 uint32
	textSlot             uintptr
}

var briefingStorage = func() *briefingStateNative {
	state, _ := alloc.New(briefingStateNative{})
	state.dialogEnabled_5A4FE0 = 1
	return state
}()

func DisableDialogAudio_44D960() { briefingStorage.dialogEnabled_5A4FE0 = 0 }

func DialogAudioEnabled_44D990() int { return int(briefingStorage.dialogEnabled_5A4FE0) }

func BriefingWindow_69F498() *gui.Window { return briefingStorage.outer }

func BriefingActive_450560() int { return int(briefingStorage.active) }

func BriefingMode_450570() int { return int(briefingStorage.mode) }

func SetBriefingActive_69F4B0(active int) { briefingStorage.active = uint32(active) }

func CloseBriefingWindow_4505E0() {
	closeClientBriefingScreen(func(drawable *client.Drawable) int32 {
		return int32(GetClient().FreeDrawable_45A4B0(drawable))
	})
}

func closeClientBriefingScreen(deleteDrawable func(*client.Drawable) int32) int32 {
	state := briefingStorage
	if win := state.outer; win != nil {
		destroyQuickbarWindow(win)
		state.outer, state.panel = nil, nil
	}
	state.active = 0
	return state.releaseBriefingPreviewDrawables_450620(deleteDrawable)
}

func (state *briefingStateNative) releaseBriefingPreviewDrawables_450620(deleteDrawable func(*client.Drawable) int32) int32 {
	state.textSlot = 0
	state.previewFont = nil
	var result int32
	// GAME.EXE 00450620 releases the first four icons in this order, then the rest by slot.
	for _, slot := range [...]int{
		questPreviewSoulGate, questPreviewBeholderGenerator, questPreviewAnkh, questPreviewGauntletExit,
		questPreviewSilverKey, questPreviewGoldKey, questPreviewGoldChest, questPreviewGoldPile,
		questPreviewDunMirChest, questPreviewWarHammer, questPreviewHastePotion, questPreviewConjurerSpellBook,
	} {
		if drawable := questPreviewDrawables[slot]; drawable != nil {
			deleted := deleteDrawable(drawable)
			if slot == questPreviewConjurerSpellBook {
				result = deleted
			}
		}
		questPreviewDrawables[slot] = nil
	}
	return result
}
