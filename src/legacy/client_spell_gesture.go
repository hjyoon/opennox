package legacy

import (
	"image"
	"unsafe"

	"github.com/opennox/libs/spell"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/server"
)

var clientSpellGestureDrawC_476E90 unsafe.Pointer

const (
	// PhonemeFlashFramesOffset_6E0128 locates the eight frames written by GAME.EXE 00476E00.
	PhonemeFlashFramesOffset_6E0128 = 1096596
	phonemeIconOffsets_5ABEA8       = 151208 // Eight screen offset pairs read by 00476E90.
	phonemeIconIndices_5AEEF8       = 163576 // Maps phonemes to flash slots at 0049BC26.
	gestureProgressOffset_712964    = 1303504
)

type clientSpellGestureProgress struct {
	spellID          byte // PE32 +0x00. Written by 0049BB8A and 0049BBB0.
	_                [3]byte
	_                uint32 // PE32 +0x04. The native tree pointer uses clientGestureNode_712968.
	phonemeIndex     byte   // PE32 +0x08. Incremented at 0049BC5C.
	_                [3]byte
	nextPhonemeFrame uint32 // PE32 +0x0C. First eligible frame for the next phoneme.
}

var (
	clientGestureImages_6E0108 [8]*noxrender.Image
	clientGestureNode_712968   *server.PhonemeLeaf
)

func clientSpellGestureProgress_712964() *clientSpellGestureProgress {
	return memmap.PtrT[clientSpellGestureProgress](0x5D4594, gestureProgressOffset_712964)
}

func clientPhonemeFlashFrames_6E0128() *[8]uint32 {
	return memmap.PtrT[[8]uint32](0x5D4594, PhonemeFlashFramesOffset_6E0128)
}

func setClientPhonemeFlashFrame_476E00(iconIndex int32) int32 {
	if iconIndex >= 0 && int(iconIndex) < len(clientGestureImages_6E0108) {
		clientPhonemeFlashFrames_6E0128()[iconIndex] = gameFrame()
	}
	return iconIndex
}

// CreateClientSpellGestureWindow_476E20 loads the eight gesture icons and registers their draw callback.
func CreateClientSpellGestureWindow_476E20() unsafe.Pointer {
	return createClientSpellGestureWindow().C()
}

func createClientSpellGestureWindow() *gui.Window {
	iconNames := [...]string{
		"SpellGestureNW", "SpellGestureN", "SpellGestureNE", "SpellGestureW",
		"SpellGestureE", "SpellGestureSW", "SpellGestureS", "SpellGestureSE",
	}
	for iconIndex, name := range iconNames {
		icon := Nox_xxx_gLoadImg(name)
		clientGestureImages_6E0108[iconIndex] = icon
		if icon == nil {
			return nil
		}
	}
	display := clientDisplayStorageNative
	win := GetClient().Cli().GUI.NewWindowRaw(nil, gui.StatusBelow, int((display.width-100)/2), int((display.height-100)/2), 1, 1, nil)
	win.AnchorToCanvas(gui.CanvasCenter, gui.CanvasCenter)
	if win != nil {
		win.SetInputProc(nil)
		if clientSpellGestureDrawC_476E90 != nil {
			win.SetDrawC(clientSpellGestureDrawC_476E90)
		} else {
			win.SetDraw(drawClientSpellGestureWindow_476E90)
		}
		win.SetTooltipFunc(nil)
	}
	return win
}

func drawClientSpellGestureWindow_476E90(_ *gui.Window, _ *gui.WindowData) int {
	iconOffsets := memmap.PtrT[[8][2]int32](0x587000, phonemeIconOffsets_5ABEA8)
	flashFrames := clientPhonemeFlashFrames_6E0128()
	for iconIndex := range clientGestureImages_6E0108 {
		flashStart := &flashFrames[iconIndex]
		if *flashStart == 0 {
			continue
		}
		// 00476EA3 through 00476EC5 reload the canvas and image for each flash.
		origin := image.Pt(int(clientDisplayStorageNative.width)/2-16, int(clientDisplayStorageNative.height)/2-41)
		offset := iconOffsets[iconIndex]
		position := origin.Add(image.Pt(int(offset[0]), int(offset[1])))
		GetClient().R2().DrawImageAt(clientGestureImages_6E0108[iconIndex], position)
		if gameFrame()-*flashStart > 3 {
			*flashStart = 0
		}
	}
	return 1
}

// StartClientSpellGesture_49BB80 starts the spell's phoneme sequence at the current frame.
func StartClientSpellGesture_49BB80(spellID byte) { startClientSpellGesture_49BB80(spellID) }

func startClientSpellGesture_49BB80(spellID byte) *server.PhonemeLeaf {
	progress := clientSpellGestureProgress_712964()
	progress.spellID, progress.phonemeIndex = spellID, 0
	progress.nextPhonemeFrame = gameFrame()
	clientGestureNode_712968 = GetServer().S().Spells.PhonemeTree()
	return clientGestureNode_712968
}

// ClearClientSpellGesture_49BBB0 clears the active spell byte.
func ClearClientSpellGesture_49BBB0() {
	clientSpellGestureProgress_712964().spellID = 0
}

// AdvanceClientSpellGesture_49BBC0 plays and displays the next due phoneme.
func AdvanceClientSpellGesture_49BBC0() {
	progress := clientSpellGestureProgress_712964()
	spellID := spell.ID(progress.spellID)
	if spellID == 0 {
		return
	}
	if clientGestureNode_712968 == nil {
		ClearClientSpellGesture_49BBB0()
		return
	}
	phoneme := GetServer().S().Spells.Phoneme(spellID, int(progress.phonemeIndex))
	if !phoneme.Valid() {
		ClearClientSpellGesture_49BBB0()
		return
	}
	advanceClientSpellPhoneme_49BBFF(progress, phoneme)
}

// advanceClientSpellPhoneme_49BBFF processes a resolved phoneme and checks
// completion against the live spell at GAME.EXE 0049BC67 (PE32 0x09BC67).
func advanceClientSpellPhoneme_49BBFF(progress *clientSpellGestureProgress, phoneme spell.Phoneme) {
	if gameFrame() >= progress.nextPhonemeFrame {
		soundID := ResolvePhonemeSound_4FE1C0(uint32(ClientPlayerNetCode()), int8(phoneme))
		Nox_xxx_clientPlaySoundSpecial_452D80(sound.ID(soundID), 100)
		iconIndex := memmap.Uint32(0x587000, phonemeIconIndices_5AEEF8+4*uintptr(phoneme))
		setClientPhonemeFlashFrame_476E00(int32(iconIndex))
		progress.nextPhonemeFrame = gameFrame() + 3
		clientGestureNode_712968 = clientGestureNode_712968.Next(phoneme)
		progress.phonemeIndex++
	}
	if clientGestureNode_712968 == nil || clientGestureNode_712968.SpellID == int32(progress.spellID) {
		progress.spellID = 0
	}
}
