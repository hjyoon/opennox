package legacy

import "github.com/opennox/opennox/v1/legacy/music"

func PushScriptMusic_43DA80() {
	pushScriptMusic_43DA80()
}

func RestoreScriptMusic_43DAD0() {
	restoreScriptMusic_43DAD0()
}

func pushScriptMusic_43DA80() int32 {
	if int32(clientAudioStorage.musicStackDepth_69BA84) < 6 {
		*(*music.MusicState)(scriptMusicStackSlot_43DB40(clientAudioStorage.musicStackDepth_69BA84)) = MusicModule.CurrentMusicRequest_43DD10()
		clientAudioStorage.musicStackDepth_69BA84++
		return 1
	}
	clientAudioStorage.musicStackDepth_69BA84 = 6
	return 0
}

// restoreScriptMusic_43DAD0 restores the top request in the active scope.
// GAME.EXE PE32 file offset 0x03DAD0.
func restoreScriptMusic_43DAD0() {
	depth := clientAudioStorage.musicStackDepth_69BA84
	if int32(depth) <= 0 {
		clientAudioStorage.musicStackDepth_69BA84 = 0
		return
	}
	stackIndex := depth - 1
	clientAudioStorage.musicStackDepth_69BA84 = stackIndex
	request := (*music.MusicState)(scriptMusicStackSlot_43DB40(stackIndex))
	MusicModule.QueueMusicRequestRecord_43D9E0(request)
}
