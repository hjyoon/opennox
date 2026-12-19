package music

import (
	"path/filepath"
	"strings"
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/client/audio/ail"
	"github.com/opennox/opennox/v1/legacy/timer"
)

// GAME.EXE 0043D460 reads the playback phase at 0069BA70 before dispatch.
const (
	PlaybackIdle = iota
	PlaybackPlaying
	PlaybackFadingOut
	PlaybackPaused
	PlaybackPausing
)

// MusicState stores the track index, volume, and Miles resume byte position at PE32 offsets 0, 4, and 8.
// The fourth DWORD at offset 12 travels with music requests and save data.
type MusicState struct {
	TrackIndex, Volume, Position, SavedWord12 uint32
}

var _ = [1]struct{}{}[16-unsafe.Sizeof(MusicState{})]

type MusicBlock struct {
	Request MusicState // PE32 offset 0.
	Started uint32     // PE32 offset 16.
}

var _ = [1]struct{}{}[20-unsafe.Sizeof(MusicBlock{})]

type Module struct {
	dir string

	// Playback state and original GAME.EXE addresses.
	playingTrack_69B970            MusicState
	pauseDepth_69BA78              uint32
	lastMasterVolume_59DBF0        int32
	masterVolumeChangedTick_69BA90 uint64
	trackFadeTimers_69B9A8         timer.TimerGroup
	trackSlotIndex_69BA74          uint32
	trackSlots_69B980              [2]MusicBlock
	playingStream_69BA80           ail.Stream
	overrideActive_69BA6C          uint32
	postOverrideTrack_69B950       MusicState

	// Shared state supplied by the client.
	musicStackDepth_69BA84    *uint32
	musicScopeDepth_69BA88    *uint32
	musicDriver_69BA8C        *ail.Driver
	musicEnabled_59DBE4       *uint32
	usingCDInstallPath_59DBE8 *uint32
	initialized_69BA68        *uint32
	musicVolumeTimers_69BA08  *timer.TimerGroup
	masterVolumeTimers_59ACE8 **timer.TimerGroup
	playbackPhase_69BA70      *uint32

	getDigitalAudioDriver      func() ail.Driver
	dialogBlocksCDFallback     func() bool
	LegacyCDInstallPath_413890 func() string
	PlatformTicks              func() uint64
}

var trackFiles_59DA78 = []string{
	"",
	"chap1", "chap2wiz", "chap2con", "chap2war", "chap3", "chap4", "chap5", "chap6", "chap7", "chap8",
	"chap9", "chapa", "chapb", "title", "town1", "town2", "town3", "sub1", "sub2", "sub3",
	"wander1", "wander2", "wander3", "credits", "shell", "action1", "action2", "action3", "wander4",
}

func NewModule(
	dir string,
	musicStackDepth_69BA84 *uint32,
	musicScopeDepth_69BA88 *uint32,
	musicDriver_69BA8C *ail.Driver,
	musicEnabled_59DBE4 *uint32,
	usingCDInstallPath_59DBE8 *uint32,
	initialized_69BA68 *uint32,
	musicVolumeTimers_69BA08 *timer.TimerGroup,
	masterVolumeTimers_59ACE8 **timer.TimerGroup,
	playbackPhase_69BA70 *uint32,
	getDigitalAudioDriver func() ail.Driver,
	dialogBlocksCDFallback func() bool,
	LegacyCDInstallPath_413890 func() string,
	PlatformTicks func() uint64,
) *Module {
	m := &Module{
		dir:                     dir,
		lastMasterVolume_59DBF0: -1,

		musicStackDepth_69BA84:     musicStackDepth_69BA84,
		musicScopeDepth_69BA88:     musicScopeDepth_69BA88,
		musicDriver_69BA8C:         musicDriver_69BA8C,
		musicEnabled_59DBE4:        musicEnabled_59DBE4,
		usingCDInstallPath_59DBE8:  usingCDInstallPath_59DBE8,
		initialized_69BA68:         initialized_69BA68,
		musicVolumeTimers_69BA08:   musicVolumeTimers_69BA08,
		masterVolumeTimers_59ACE8:  masterVolumeTimers_59ACE8,
		playbackPhase_69BA70:       playbackPhase_69BA70,
		getDigitalAudioDriver:      getDigitalAudioDriver,
		dialogBlocksCDFallback:     dialogBlocksCDFallback,
		LegacyCDInstallPath_413890: LegacyCDInstallPath_413890,
		PlatformTicks:              PlatformTicks,
	}
	return m
}

func (m *Module) UpdateMusicVolume_43D2D0() {
	if *m.initialized_69BA68 == 0 {
		return
	}
	if m.playingStream_69BA80 == 0 {
		return
	}

	m.musicVolumeTimers_69BA08.Update()
	m.trackFadeTimers_69B9A8.Update()

	masterVolume := (*m.masterVolumeTimers_59ACE8).Timers[0].Current >> 16
	if m.lastMasterVolume_59DBF0 == int32(masterVolume) {
		if (m.PlatformTicks() - m.masterVolumeChangedTick_69BA90) > 0x32 {
			(*m.masterVolumeTimers_59ACE8).Timers[0].Flags &= 0xFFFFFFFD
			(*m.masterVolumeTimers_59ACE8).Timers[1].Flags &= 0xFFFFFFFD
			(*m.masterVolumeTimers_59ACE8).Timers[2].Flags &= 0xFFFFFFFD
		}
	} else {
		m.masterVolumeChangedTick_69BA90 = m.PlatformTicks()
		m.lastMasterVolume_59DBF0 = int32(masterVolume)
	}

	if m.playingStream_69BA80 != 0 {
		if (*m.masterVolumeTimers_59ACE8).Timers[0].Flags&2 != 0 || m.trackFadeTimers_69B9A8.Timers[0].Flags&2 != 0 || m.musicVolumeTimers_69BA08.Timers[0].Flags&2 != 0 {
			m.applyTrackVolume_43D3C0(m.playingStream_69BA80, m.playingTrack_69B970.Volume)
		}
	}
}

func (m *Module) applyTrackVolume_43D3C0(stream ail.Stream, trackVolume uint32) {
	if stream == 0 {
		return
	}
	const fullVolume = 0x4000
	control := &m.musicVolumeTimers_69BA08.Timers[0]
	fade := &m.trackFadeTimers_69B9A8.Timers[0]
	volume := (control.Current >> 16) * trackVolume / fullVolume
	volume = (fade.Current >> 16) * volume / fullVolume
	volume = ((*m.masterVolumeTimers_59ACE8).Timers[0].Current >> 16) * volume / fullVolume
	fade.Flags &^= 2
	control.Flags &^= 2
	stream.SetVolume(int(127 * volume / 100))
}

func (m *Module) pauseStream_43D680() {
	if s := m.playingStream_69BA80; s != 0 {
		s.Pause(true)
	}
}

func (m *Module) resumeStream_43D6A0() {
	if s := m.playingStream_69BA80; s != 0 {
		s.Pause(false)
	}
}

// CurrentMusicRequest_43DD10 includes the live position when the requested track is playing.
func (m *Module) CurrentMusicRequest_43DD10() MusicState {
	request := m.trackSlots_69B980[m.trackSlotIndex_69BA74].Request
	if m.playingStream_69BA80 != 0 {
		if request.TrackIndex == m.playingTrack_69B970.TrackIndex {
			request.Position = uint32(m.playingStream_69BA80.Position())
		}
	}
	return request
}

func (m *Module) CloseMusicStream_43D650() {
	if s := m.playingStream_69BA80; s != 0 {
		// GAME.EXE clears the published handle before entering Miles.
		m.playingStream_69BA80 = 0
		s.Close()
	}
	m.playingTrack_69B970.TrackIndex = 0
}

func (m *Module) startTrack_43D6C0(request *MusicState) bool {
	trackIndex := request.TrackIndex
	if trackIndex == 0 || trackIndex >= uint32(len(trackFiles_59DA78)) {
		return false
	}
	trackFile := trackFiles_59DA78[trackIndex]
	m.CloseMusicStream_43D650()
	*m.usingCDInstallPath_59DBE8 = 0
	if *m.musicDriver_69BA8C == 0 {
		return false
	}
	path := filepath.Join(m.dir, trackFile)
	// A dot in the directory does not give the music filename an extension.
	if !strings.Contains(trackFile, ".") {
		path += ".wav"
	}
	stream := m.musicDriver_69BA8C.OpenMusicStream(path)
	if stream == 0 {
		if m.dialogBlocksCDFallback() {
			return false
		}
		cdInstallDir := m.LegacyCDInstallPath_413890()
		if cdInstallDir == "" {
			return false
		}
		*m.usingCDInstallPath_59DBE8 = 1
		cdPath := filepath.Join(cdInstallDir, path)
		stream = m.musicDriver_69BA8C.OpenMusicStream(cdPath)
		if stream == 0 {
			return false
		}
	}
	stream.SetPosition(int(request.Position))
	m.trackFadeTimers_69B9A8.Timers[0].SetRaw(0)
	m.trackFadeTimers_69B9A8.Timers[0].SetInterp(0x4000)
	m.applyTrackVolume_43D3C0(stream, request.Volume)
	stream.Start()
	m.playingTrack_69B970 = *request
	request.Position = 0
	m.playingStream_69BA80 = stream
	return true
}

func (m *Module) InitPlayback_43D8E0() {
	if *m.initialized_69BA68 != 0 {
		return
	}
	driver := m.getDigitalAudioDriver()
	*m.musicDriver_69BA8C = driver
	if driver != 0 {
		*m.musicEnabled_59DBE4 = 1
	} else {
		*m.musicEnabled_59DBE4 = 0
	}
	m.trackFadeTimers_69B9A8.Init()
	m.trackFadeTimers_69B9A8.Timers[0].SetParams(0x3E8, 0x4000)
	*m.playbackPhase_69BA70 = PlaybackIdle
	m.playingTrack_69B970.TrackIndex = 0
	m.trackSlotIndex_69BA74 = 0
	m.trackSlots_69B980[0].Request.TrackIndex = 0
	m.pauseDepth_69BA78 = 0
	*m.musicScopeDepth_69BA88 = 0
	*m.musicStackDepth_69BA84 = 0
	m.playingStream_69BA80 = 0
	*m.initialized_69BA68 = 1
}

func (m *Module) UpdatePlayback_43D440() {
	requestSlot := &m.trackSlots_69B980[m.trackSlotIndex_69BA74]
	if *m.initialized_69BA68 == 0 {
		return
	}

	switch *m.playbackPhase_69BA70 {
	case PlaybackIdle:
		if m.pauseDepth_69BA78 != 0 && *m.musicEnabled_59DBE4 != 0 {
			*m.playbackPhase_69BA70 = PlaybackPaused
			break
		}
		if requestSlot.Request.TrackIndex == 0 {
			break
		}
		if *m.musicEnabled_59DBE4 != 0 {
			m.trackFadeTimers_69B9A8.Timers[0].SetRaw(0x4000)
			if m.startTrack_43D6C0(&requestSlot.Request) {
				*m.playbackPhase_69BA70 = PlaybackPlaying
				requestSlot.Started = 1
			} else {
				requestSlot.Request.TrackIndex = 0
			}
		}
	case PlaybackPlaying:
		if *m.musicEnabled_59DBE4 != 0 && requestSlot.Request.TrackIndex == m.playingTrack_69B970.TrackIndex && m.playingStream_69BA80 != 0 && m.playingStream_69BA80.Status() != ail.SampleStatusDone {
			if m.pauseDepth_69BA78 != 0 {
				*m.playbackPhase_69BA70 = PlaybackPausing
				m.trackFadeTimers_69B9A8.Timers[0].SetInterp(0)
			}
		} else {
			*m.playbackPhase_69BA70 = PlaybackFadingOut
			m.trackFadeTimers_69B9A8.Timers[0].SetInterp(0)
		}
	case PlaybackFadingOut:
		if m.playingStream_69BA80 == 0 || m.playingStream_69BA80.Status() == ail.SampleStatusDone || (m.trackFadeTimers_69B9A8.Timers[0].Current&0xFFFF0000) == 0 {
			m.CloseMusicStream_43D650()
			*m.playbackPhase_69BA70 = PlaybackIdle
		}
	case PlaybackPaused:
		if m.pauseDepth_69BA78 != 0 && *m.musicEnabled_59DBE4 != 0 {
			break
		}
		if *m.musicEnabled_59DBE4 == 0 || requestSlot.Request.TrackIndex != m.playingTrack_69B970.TrackIndex || m.playingStream_69BA80 == 0 || m.playingStream_69BA80.Status() == ail.SampleStatusDone {
			m.CloseMusicStream_43D650()
			*m.playbackPhase_69BA70 = PlaybackIdle
		} else {
			m.trackFadeTimers_69B9A8.Timers[0].SetInterp(0x4000)
			m.resumeStream_43D6A0()
			*m.playbackPhase_69BA70 = PlaybackPlaying
		}
	case PlaybackPausing:
		if m.playingStream_69BA80 != 0 && m.playingStream_69BA80.Status() != ail.SampleStatusDone {
			if m.trackFadeTimers_69B9A8.Timers[0].Current&0xFFFF0000 == 0 {
				m.pauseStream_43D680()
				*m.playbackPhase_69BA70 = PlaybackPaused
			}
		} else {
			m.CloseMusicStream_43D650()
			*m.playbackPhase_69BA70 = PlaybackIdle
		}
	}
}

func (m *Module) QueueMusicRequest_43D9E0(request MusicState) {
	m.QueueMusicRequestRecord_43D9E0(&request)
}

// QueueMusicRequestRecord_43D9E0 clamps the signed volume in the request
// record before queueing it. GAME.EXE PE32 file offset 0x03D9E0.
func (m *Module) QueueMusicRequestRecord_43D9E0(request *MusicState) {
	request.Volume = uint32(min(100, max(0, int32(request.Volume))))
	if m.overrideActive_69BA6C != 0 {
		m.postOverrideTrack_69B950 = *request
	} else {
		m.trackSlotIndex_69BA74 ^= 1
		m.trackSlots_69B980[m.trackSlotIndex_69BA74] = MusicBlock{Request: *request}
	}
}

func (m *Module) PushMusicPause_43DBD0() {
	m.pauseDepth_69BA78 += 1
	m.UpdatePlayback_43D440()
}

func (m *Module) PopMusicPause_43DBE0() {
	if m.pauseDepth_69BA78 > 0 {
		m.pauseDepth_69BA78 -= 1
	}
	m.UpdatePlayback_43D440()
}

func (m *Module) MusicStreamActive_43DC40() bool {
	if *m.initialized_69BA68 == 0 {
		return false
	}
	if *m.playbackPhase_69BA70 != PlaybackPlaying && *m.playbackPhase_69BA70 != PlaybackPausing && *m.playbackPhase_69BA70 != PlaybackFadingOut {
		return false
	}
	return true
}

func (m *Module) BeginMusicOverride_43DD70(trackIndex, volume uint32) {
	m.postOverrideTrack_69B950 = m.CurrentMusicRequest_43DD10()
	m.QueueMusicRequest_43D9E0(MusicState{TrackIndex: trackIndex, Volume: volume, Position: 0, SavedWord12: 0})
	m.overrideActive_69BA6C = 1
}

func (m *Module) EndMusicOverride_43DDA0() {
	m.overrideActive_69BA6C = 0
	m.QueueMusicRequest_43D9E0(m.postOverrideTrack_69B950)
}
