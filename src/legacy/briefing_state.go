package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type briefingStateNative struct {
	outer, panel                                          *gui.Window
	previewFont                                           unsafe.Pointer
	dialogPath                                            *byte
	mode, readyForDialogEnd, active, dialogEnabled_5A4FE0 uint32
	textSlot                                              uintptr
}

var briefingStorage = func() *briefingStateNative {
	state, _ := alloc.New(briefingStateNative{})
	state.dialogEnabled_5A4FE0 = 1
	return state
}()

func DisableDialogAudio_44D960() { briefingStorage.dialogEnabled_5A4FE0 = 0 }

func DialogAudioEnabled_44D990() int { return int(briefingStorage.dialogEnabled_5A4FE0) }

func Get_dword_5d4594_831236() *gui.Window { return briefingStorage.outer }

func Sub_4505E0() {
	closeClientBriefingScreen(func(drawable *client.Drawable) int32 {
		return int32(GetClient().Nox_xxx_spriteDelete_45A4B0(drawable))
	})
}

func closeClientBriefingScreen(deleteDrawable func(*client.Drawable) int32) int32 {
	state := briefingStorage
	if win := state.outer; win != nil {
		destroyQuickbarWindow(win)
		state.outer, state.panel = nil, nil
	}
	state.active = 0
	state.textSlot = 0
	state.previewFont = nil
	slots := questPreviewSlots44E110()
	var result int32
	for _, index := range [...]int{3, 0, 2, 1, 4, 5, 6, 7, 8, 9, 10, 11} {
		slot := slots[index]
		if *slot != nil {
			deleted := deleteDrawable(*slot)
			if index == 11 {
				result = deleted
			}
		}
		*slot = nil
	}
	return result
}
