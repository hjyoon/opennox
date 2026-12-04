package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/timer"
)

type clientAudioState struct {
	effectsVolumeTimers_5A601C     unsafe.Pointer
	musicVolumeTimers_59DBEC       unsafe.Pointer
	musicPlaybackPhase_69BA70      uint32
	musicEnabled_59DBE4            uint32
	musicUsingCDInstallPath_59DBE8 uint32
	musicInitialized_69BA68        uint32
	musicStackDepth_69BA84         uint32
	musicScopeDepth_69BA88         uint32
	dialogPlaybackPhase_69F324     uint32
	dialogMusicPauseHeld_69F400    uint32
	dialogInitialized_69F3F8       uint32
	soundset_reference_head        uint32
}

var clientAudioStorage = func() *clientAudioState {
	state, _ := alloc.New(clientAudioState{})
	state.musicEnabled_59DBE4 = 1
	state.musicUsingCDInstallPath_59DBE8 = 1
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
	return (*timer.TimerGroup)(clientAudioStorage.effectsVolumeTimers_5A601C)
}
