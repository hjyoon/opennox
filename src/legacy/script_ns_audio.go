package legacy

import "github.com/opennox/opennox/v1/legacy/music"

func PushScriptMusic_43DA80() {
	pushScriptMusic_43DA80()
}

func RestoreScriptMusic_43DAD0() {
	restoreScriptMusic_43DAD0()
}

func scriptMusicStackDepth_43DB20() uint32 { return clientAudioStorage.musicStackDepth_69BA84 }

func setScriptMusicStackDepth_43DB30(depth uint32) uint32 {
	clientAudioStorage.musicStackDepth_69BA84 = depth
	return depth
}

func pushScriptMusic_43DA80() int32 {
	if depth := scriptMusicStackDepth_43DB20(); int32(depth) < 6 {
		*(*music.MusicState)(scriptMusicStackSlot_43DB40(depth)) = MusicModule.CurrentMusicRequest_43DD10()
		setScriptMusicStackDepth_43DB30(scriptMusicStackDepth_43DB20() + 1)
		return 1
	}
	setScriptMusicStackDepth_43DB30(6)
	return 0
}

// restoreScriptMusic_43DAD0 restores the top request in the active scope.
// GAME.EXE PE32 file offset 0x03DAD0.
func restoreScriptMusic_43DAD0() {
	depth := scriptMusicStackDepth_43DB20()
	if int32(depth) <= 0 {
		setScriptMusicStackDepth_43DB30(0)
		return
	}
	stackIndex := depth - 1
	setScriptMusicStackDepth_43DB30(stackIndex)
	request := (*music.MusicState)(scriptMusicStackSlot_43DB40(stackIndex))
	MusicModule.QueueMusicRequestRecord_43D9E0(request)
}
