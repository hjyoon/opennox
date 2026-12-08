package legacy

// Sub_43BE50_get_video_mode_id is the existing Go callback slot.
//
// Deprecated: Use CurrentVideoModeID_43BE50 to read the mode.
var Sub_43BE50_get_video_mode_id func() int

// CurrentVideoModeID_43BE50 reads the video-mode identifier used by GAME.EXE
// at 0043BE50 (PE32 file offset 0x03BE50).
func CurrentVideoModeID_43BE50() int {
	return Sub_43BE50_get_video_mode_id()
}
