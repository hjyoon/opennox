package ail

type Driver uintptr
type Sample uintptr
type Stream uintptr
type Timer uintptr

// Sample states used by the original Miles WaveOut driver.
const (
	sampleStatusFree           = 1
	SampleStatusDone           = 2
	SampleStatusPlaying        = 4
	SampleStatusPaused         = 8
	SampleStatusDeviceReleased = 16
)
