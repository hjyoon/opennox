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

var clientGestureDrawC unsafe.Pointer

// PhonemeFlashFramesOffset_6E0128 locates the eight frames written by GAME.EXE 00476E00.
const PhonemeFlashFramesOffset_6E0128 = 1096596

var (
	clientGestureImages   [8]*noxrender.Image
	clientGestureProgress *server.PhonemeLeaf
)

func clientGestureFrame(index int) *uint32 {
	return memmap.PtrUint32(0x5D4594, PhonemeFlashFramesOffset_6E0128+4*uintptr(index))
}

func setClientGestureFrame(gesture int32) int32 {
	if gesture >= 0 && int(gesture) < len(clientGestureImages) {
		*clientGestureFrame(int(gesture)) = gameFrame()
	}
	return gesture
}

func Sub_476E20() unsafe.Pointer { return createClientGestureWindow().C() }

func createClientGestureWindow() *gui.Window {
	names := [...]string{
		"SpellGestureNW", "SpellGestureN", "SpellGestureNE", "SpellGestureW",
		"SpellGestureE", "SpellGestureSW", "SpellGestureS", "SpellGestureSE",
	}
	for i, name := range names {
		img := Nox_xxx_gLoadImg(name)
		clientGestureImages[i] = img
		if img == nil {
			return nil
		}
	}
	display := clientDisplayStorageNative
	win := GetClient().Cli().GUI.NewWindowRaw(nil, gui.StatusBelow, int((display.width-100)/2), int((display.height-100)/2), 1, 1, nil)
	win.AnchorToCanvas(gui.CanvasCenter, gui.CanvasCenter)
	if win != nil {
		win.SetInputProc(nil)
		if clientGestureDrawC != nil {
			win.SetDrawC(clientGestureDrawC)
		} else {
			win.SetDraw(drawClientGestureWindow)
		}
		win.SetTooltipFunc(nil)
	}
	return win
}

func drawClientGestureWindow(_ *gui.Window, _ *gui.WindowData) int {
	offsets := memmap.PtrT[[8][2]int32](0x587000, 151208)
	origin := image.Pt(int(clientDisplayStorageNative.width)/2-16, int(clientDisplayStorageNative.height)/2-41)
	for i, img := range clientGestureImages {
		start := clientGestureFrame(i)
		if *start == 0 {
			continue
		}
		offset := offsets[i]
		at := origin.Add(image.Pt(int(offset[0]), int(offset[1])))
		GetClient().R2().DrawImageAt(img, at)
		if gameFrame()-*start > 3 {
			*start = 0
		}
	}
	return 1
}

func Sub_49BB80(id byte) { startClientSpellGesture(id) }

func startClientSpellGesture(id byte) *server.PhonemeLeaf {
	*memmap.PtrUint8(0x5D4594, 1303504), *memmap.PtrUint8(0x5D4594, 1303512) = id, 0
	*memmap.PtrUint32(0x5D4594, 1303516) = gameFrame()
	clientGestureProgress = GetServer().S().Spells.PhonemeTree()
	return clientGestureProgress
}

func Sub_49BBB0() {
	*memmap.PtrUint8(0x5D4594, 1303504) = 0
}

func Sub_49BBC0() {
	id := spell.ID(*memmap.PtrUint8(0x5D4594, 1303504))
	if id == 0 {
		return
	}
	if clientGestureProgress == nil {
		Sub_49BBB0()
		return
	}
	index := memmap.PtrUint8(0x5D4594, 1303512)
	phoneme := GetServer().S().Spells.Phoneme(id, int(*index))
	if !phoneme.Valid() {
		Sub_49BBB0()
		return
	}
	nextFrame := memmap.PtrUint32(0x5D4594, 1303516)
	if gameFrame() >= *nextFrame {
		soundID := Nox_xxx_spellGetPhoneme_4FE1C0(uint32(ClientPlayerNetCode()), int8(phoneme))
		Nox_xxx_clientPlaySoundSpecial_452D80(sound.ID(soundID), 100)
		gesture := memmap.Uint32(0x587000, 163576+4*uintptr(phoneme))
		setClientGestureFrame(int32(gesture))
		*nextFrame = gameFrame() + 3
		clientGestureProgress = clientGestureProgress.Next(phoneme)
		*index = *index + 1
	}
	if clientGestureProgress == nil || clientGestureProgress.Ind == int32(id) {
		Sub_49BBB0()
	}
}
