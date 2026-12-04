package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/timer"
)

func TestClientAudioStateNativeLayout(t *testing.T) {
	var state clientAudioState
	wordStart := 2 * unsafe.Sizeof(unsafe.Pointer(nil))
	if unsafe.Offsetof(state.musicPlaybackPhase_69BA70) != wordStart || unsafe.Sizeof(state) != wordStart+40 {
		t.Fatal("client audio timer and DWORD layout changed")
	}

	master, free := alloc.New(timer.TimerGroup{})
	t.Cleanup(free)
	before, beforeWords := *clientAudioStorage, game2AudioWords
	t.Cleanup(func() { *clientAudioStorage, game2AudioWords = before, beforeWords })
	clientAudioStorage.effectsVolumeTimers_5A601C = nil
	if game2AudioFXMaster() != nil {
		t.Fatal("absent effects timer")
	}
	clientAudioStorage.effectsVolumeTimers_5A601C = unsafe.Pointer(master)
	if game2AudioFXMaster() != master {
		t.Fatal("effects timer identity changed")
	}
	game2AudioSetFXFlag(0xffffffff)
	game2AudioSetInitialized(true)
	if game2AudioFXFlag() != 0xffffffff || game2AudioWords.initialized != 1 {
		t.Fatal("audio flag and initialization widths changed")
	}
	game2AudioSetInitialized(false)
	if game2AudioWords.initialized != 0 {
		t.Fatal("audio initialization word did not clear")
	}
}
