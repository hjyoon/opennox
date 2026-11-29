package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/timer"
)

type clientAudioState struct {
	effects_timer           unsafe.Pointer
	music_timer             unsafe.Pointer
	music_state             uint32
	music_enabled           uint32
	music_idle              uint32
	music_initialized       uint32
	music_word_816368       uint32
	music_word_816372       uint32
	dialog_state            uint32
	dialog_flag             uint32
	dialog_initialized      uint32
	soundset_reference_head uint32
}

var clientAudioStorage = func() *clientAudioState {
	state, _ := alloc.New(clientAudioState{})
	state.music_enabled = 1
	state.music_idle = 1
	return state
}()

var game2AudioWords = struct {
	effectsEnabled uint32
	initialized    uint32
}{effectsEnabled: 1}

func game2AudioFXFlag() uint32     { return game2AudioWords.effectsEnabled }
func game2AudioSetFXFlag(v uint32) { game2AudioWords.effectsEnabled = v }

func game2AudioSetInitialized(v bool) {
	if v {
		game2AudioWords.initialized = 1
	} else {
		game2AudioWords.initialized = 0
	}
}

func game2AudioFXMaster() *timer.TimerGroup {
	return (*timer.TimerGroup)(clientAudioStorage.effects_timer)
}
