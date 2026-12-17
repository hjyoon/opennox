package ail

type Driver uintptr
type Sample uintptr
type Stream uintptr
type Timer uintptr

// InvalidTimer represents an exhausted Miles timer table.
const InvalidTimer Timer = 0xffffffff

// StereoSampleDefaultPan is the initial pan for Nox's stereo Miles driver.
const StereoSampleDefaultPan = 64

// DefaultMixLead is the normal number of fragments queued ahead of playback.
const DefaultMixLead = 8

// Sample states used by the original Miles WaveOut driver.
const (
	sampleStatusFree           = 1
	SampleStatusDone           = 2
	SampleStatusPlaying        = 4
	SampleStatusPaused         = 8
	SampleStatusDeviceReleased = 16
)
