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

func restoreScriptMusic_43DAD0() {
	if clientAudioStorage.musicStackDepth_69BA84 > 0 {
		clientAudioStorage.musicStackDepth_69BA84--
		MusicModule.QueueMusicRequest_43D9E0(*(*music.MusicState)(scriptMusicStackSlot_43DB40(clientAudioStorage.musicStackDepth_69BA84)))
	}
	clientAudioStorage.musicStackDepth_69BA84 = 0
}
