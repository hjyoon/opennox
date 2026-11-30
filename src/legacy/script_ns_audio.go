package legacy

import "github.com/opennox/opennox/v1/legacy/music"

func Sub_43DA80() {
	pushScriptMusic()
}

func Sub_43DAD0() {
	restoreScriptMusic()
}

func pushScriptMusic() int32 {
	if int32(clientAudioStorage.music_word_816368) < 6 {
		*(*music.MusicState)(game1MusicFrame(clientAudioStorage.music_word_816368)) = MusicModule.GetCurrentBlock()
		clientAudioStorage.music_word_816368++
		return 1
	}
	clientAudioStorage.music_word_816368 = 6
	return 0
}

func restoreScriptMusic() {
	if clientAudioStorage.music_word_816368 > 0 {
		clientAudioStorage.music_word_816368--
		MusicModule.SetNextMusic(*(*music.MusicState)(game1MusicFrame(clientAudioStorage.music_word_816368)))
	}
	clientAudioStorage.music_word_816368 = 0
}
