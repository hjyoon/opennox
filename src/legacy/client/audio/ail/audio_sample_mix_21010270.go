//go:build !server

package ail

// milesStereoGains_21010270 is the WaveOut stereo mixer in Nox's mss32.dll
// (RVA 0x10270). GAME.EXE 0043EAF8 enables this mixer through preference 33.
func milesStereoGains_21010270(volume, pan int) (left, right float32) {
	leftScale, rightScale := milesStereoScales_21010270(volume, pan)
	return float32(leftScale) / 2048, float32(rightScale) / 2048
}

func milesStereoScales_21010270(volume, pan int) (left, right int32) {
	volume = min(127, max(0, volume))
	pan = min(127, max(0, pan))
	leftScale := milesChannelScale_21041F34(volume, 127-pan)
	rightScale := milesChannelScale_21041F34(volume, pan)
	if leftScale == 2047 && rightScale == 2047 {
		// 2100E971 skips multiplication when both channels are at maximum.
		return 2048, 2048
	}
	return int32(leftScale), int32(rightScale)
}

func milesChannelScale_21041F34(volume, pan int) int {
	// The original table is 0, 2, ..., 124, then 128 from index 63 on.
	if pan < 63 {
		return volume * pan / 4
	}
	if volume == 127 {
		return 2047
	}
	return volume * 16
}
