package dialog

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/legacy/client/audio/ail"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/timer"
)

// GAME.EXE 0044D3B1 dispatches the phase stored at 0069F324.
const (
	dialogIdle = iota
	dialogWaitingForMusic
	dialogReady
	dialogPlaying
	dialogFadingOut
)

type dialogFile struct {
	name string
	ref  *byte
}

func (f dialogFile) filename() string {
	if f.ref != nil {
		return alloc.GoString(f.ref)
	}
	return f.name
}

func (f dialogFile) matches(other dialogFile) bool {
	if f.ref != nil || other.ref != nil {
		// GAME.EXE 0044D4C7 and 0044D547 compare the original request address.
		return f.ref == other.ref
	}
	return f.name == other.name
}

func NewDialog(
	dir string,
	enabled_5A4FE0 *uint32, playbackPhase_69F324 *uint32, musicPauseHeld_69F400 *uint32, usingCDInstallPath_5A4FE8 *uint32, initialized_69F3F8 *uint32, audioDriver_69F408 *ail.Driver,
	playingVolume_69F320 *uint32,
	selectLocalizedVoice func(id strman.ID, source string) (strman.Variant, bool),
	fadeTimers_69F330 *timer.TimerGroup, volumeTimers_69F398 *timer.TimerGroup,
	masterVolumeTimers_59ACE8 *timer.TimerGroup, volumeControlTimers_5A4FE4 *timer.TimerGroup,
	cdInstallDir func() string,

	getDigitalAudioDriver func() ail.Driver, // Shared Miles digital audio driver.
	pushMusicPause func(),
	popMusicPause func(),
	musicStreamActive func() bool,

	setInitWord_69F3FC func(uint32),
	musicUsingCDInstallPath func() uint32,
) *Dialog {
	return &Dialog{
		dir:                        dir,
		enabled_5A4FE0:             enabled_5A4FE0,
		playbackPhase_69F324:       playbackPhase_69F324,
		musicPauseHeld_69F400:      musicPauseHeld_69F400,
		usingCDInstallPath_5A4FE8:  usingCDInstallPath_5A4FE8,
		initialized_69F3F8:         initialized_69F3F8,
		audioDriver_69F408:         audioDriver_69F408,
		selectLocalizedVoice:       selectLocalizedVoice,
		fadeTimers_69F330:          fadeTimers_69F330,
		volumeTimers_69F398:        volumeTimers_69F398,
		masterVolumeTimers_59ACE8:  &masterVolumeTimers_59ACE8,
		volumeControlTimers_5A4FE4: &volumeControlTimers_5A4FE4,
		cdInstallDir:               cdInstallDir,
		playingVolume_69F320:       playingVolume_69F320,

		getDigitalAudioDriver: getDigitalAudioDriver,
		pushMusicPause:        pushMusicPause,
		popMusicPause:         popMusicPause,
		musicStreamActive:     musicStreamActive,

		setInitWord_69F3FC:      setInitWord_69F3FC,
		musicUsingCDInstallPath: musicUsingCDInstallPath,
	}
}

type Dialog struct {
	dir                        string
	enabled_5A4FE0             *uint32
	requestedVolume_69F328     uint32
	requestedFile_69F32C       dialogFile
	playingFile_69F390         dialogFile
	stream_69F404              ail.Stream
	playbackPhase_69F324       *uint32
	musicPauseHeld_69F400      *uint32
	usingCDInstallPath_5A4FE8  *uint32
	initialized_69F3F8         *uint32
	audioDriver_69F408         *ail.Driver
	fadeTimers_69F330          *timer.TimerGroup
	volumeTimers_69F398        *timer.TimerGroup
	masterVolumeTimers_59ACE8  **timer.TimerGroup
	volumeControlTimers_5A4FE4 **timer.TimerGroup
	selectLocalizedVoice       func(id strman.ID, source string) (strman.Variant, bool)
	cdInstallDir               func() string // Original CD install directory provider.
	playingVolume_69F320       *uint32

	getDigitalAudioDriver func() ail.Driver // Shared Miles digital audio driver.
	pushMusicPause        func()
	popMusicPause         func()
	musicStreamActive     func() bool

	setInitWord_69F3FC      func(uint32) // The original initializes this word to zero at 0044D87D.
	musicUsingCDInstallPath func() uint32
}

func (d *Dialog) GoString() string {
	return fmt.Sprintf("Dialog{dir: %v, isEnabled: %v, volume: %v, fileToRead: %v, currentPlayingFile: %v, currentStream: %v, state: %v, someFlag: %v, isFallbackMode: %v, isInitialized: %v, audioDriver: %v}",
		d.dir, *d.enabled_5A4FE0, d.requestedVolume_69F328, d.RequestedFile(), d.CurrentPlayingFile(), d.stream_69F404, *d.playbackPhase_69F324, *d.musicPauseHeld_69F400, *d.usingCDInstallPath_5A4FE8, *d.initialized_69F3F8, *d.audioDriver_69F408)
}

func (d *Dialog) IsInitialized() bool {
	return *d.initialized_69F3F8 != 0
}

func (d *Dialog) State() int {
	return int(*d.playbackPhase_69F324)
}

func (d *Dialog) RequestedFile() string {
	return d.requestedFile_69F32C.filename()
}

func (d *Dialog) CurrentPlayingFile() string {
	return d.playingFile_69F390.filename()
}

func (d *Dialog) GetStream() ail.Stream {
	return d.stream_69F404
}

func (d *Dialog) SetStream(stream ail.Stream) {
	d.stream_69F404 = stream
}

// BindVolumeTimerSlots supplies the live timer references loaded by GAME.EXE
// at 0044D571, 0044D5E2 and 0044D606.
func (d *Dialog) BindVolumeTimerSlots(master, control **timer.TimerGroup) {
	d.masterVolumeTimers_59ACE8 = master
	d.volumeControlTimers_5A4FE4 = control
}

func (d *Dialog) getDriver() ail.Driver {
	return *d.audioDriver_69F408
}

func (d *Dialog) IsFallbackMode() int {
	return int(*d.usingCDInstallPath_5A4FE8)
}

func (d *Dialog) DialogAudioActive_44D930() bool {
	return *d.enabled_5A4FE0 != 0 && (d.requestedFile_69F32C != (dialogFile{}) || d.GetStream() != 0)
}

func (d *Dialog) InitDialogAudio_44D810() int32 {
	if *d.initialized_69F3F8 != 0 {
		return 1
	}
	*d.audioDriver_69F408 = d.getDigitalAudioDriver()
	if *d.audioDriver_69F408 != 0 {
		*d.enabled_5A4FE0 = 1
	} else {
		*d.enabled_5A4FE0 = 0
	}
	d.fadeTimers_69F330.Init()
	d.fadeTimers_69F330.Timers[0].SetParams(uint32(0x1F4), uint32(0x4000))
	*d.playbackPhase_69F324 = dialogIdle
	d.ClearDialogRequest_44D8F0()
	d.setInitWord_69F3FC(0)
	*d.musicPauseHeld_69F400 = 0
	*d.initialized_69F3F8 = 1

	v, ok := d.selectLocalizedVoice("Con03B.scr:WorkerHurt", "C:\\NoxPost\\src\\client\\Audio\\AudDiag.c")
	if ok {
		d.QueueLocalizedDialog_44D900(v, 0)
	}
	return 1
}

func (d *Dialog) ClearDialogRequest_44D8F0() {
	d.requestedFile_69F32C = dialogFile{}
	d.playingFile_69F390 = dialogFile{}
}

func (d *Dialog) ApplyDialogVolume_44D5C0(stream ail.Stream, dialogVolume int) {
	if stream == 0 {
		return
	}
	const fullVolume = 0x4000
	dialogLevel := d.volumeTimers_69F398.Timers[0].Current >> 16
	fade := &d.fadeTimers_69F330.Timers[0]
	fadeLevel := fade.Current >> 16
	// 0044D5C0 truncates after each successive volume multiplication.
	volume := dialogLevel * uint32(dialogVolume) / fullVolume
	volume = fadeLevel * volume / fullVolume
	masterLevel := (*d.masterVolumeTimers_59ACE8).Timers[0].Current >> 16
	volume = masterLevel * volume / fullVolume
	fade.Flags &^= 2
	(*d.volumeControlTimers_5A4FE4).Timers[0].Flags &^= 2
	stream.SetVolume(int(127 * volume / 100))
}

func (d *Dialog) UpdateDialogAudio_44D3A0() {
	if *d.initialized_69F3F8 == 0 {
		return
	}
	switch *d.playbackPhase_69F324 {
	case dialogIdle:
		if d.requestedFile_69F32C != (dialogFile{}) && *d.enabled_5A4FE0 != 0 {
			if !d.openDialogStream_44D660(d.requestedFile_69F32C) {
				d.requestedFile_69F32C = dialogFile{}
			} else if *d.usingCDInstallPath_5A4FE8 == 0 || d.musicUsingCDInstallPath() == 0 || *d.musicPauseHeld_69F400 != 0 {
				*d.playbackPhase_69F324 = dialogReady
			} else {
				*d.musicPauseHeld_69F400 = 1
				d.pushMusicPause()
				*d.playbackPhase_69F324 = dialogWaitingForMusic
			}
		} else if *d.musicPauseHeld_69F400 != 0 {
			d.popMusicPause()
			*d.musicPauseHeld_69F400 = 0
		}
	case dialogWaitingForMusic:
		if !d.musicStreamActive() {
			*d.playbackPhase_69F324 = dialogReady
		}
	case dialogReady:
		d.fadeTimers_69F330.Timers[0].SetRaw(0x4000)
		if d.startDialogStream_44D7E0(int(d.requestedVolume_69F328)) == 0 {
			*d.playbackPhase_69F324 = dialogIdle
			d.requestedFile_69F32C = dialogFile{}
		} else {
			*d.playbackPhase_69F324 = dialogPlaying
			d.playingFile_69F390 = d.requestedFile_69F32C
			*d.playingVolume_69F320 = d.requestedVolume_69F328
		}
	case dialogPlaying:
		if *d.enabled_5A4FE0 == 0 || d.playingFile_69F390 == (dialogFile{}) || !d.requestedFile_69F32C.matches(d.playingFile_69F390) || d.GetStream() == 0 || d.GetStream().Status() == ail.SampleStatusDone {
			*d.playbackPhase_69F324 = dialogFadingOut
			d.fadeTimers_69F330.Timers[0].SetInterp(uint32(0))
		}
	case dialogFadingOut:
		if stream := d.GetStream(); stream == 0 || stream.Status() == ail.SampleStatusDone || (d.fadeTimers_69F330.Timers[0].Current&0xFFFF0000) == 0 {
			d.closeDialogStream_44D640()
			*d.playbackPhase_69F324 = dialogIdle
			if *d.musicPauseHeld_69F400 != 0 {
				d.popMusicPause()
				*d.musicPauseHeld_69F400 = 0
			}
			if d.playingFile_69F390.matches(d.requestedFile_69F32C) {
				d.requestedFile_69F32C = dialogFile{}
			}
		}
	}
	d.volumeTimers_69F398.Update()
	d.fadeTimers_69F330.Update()
	// 0044D565 reloads the handle after the phase transition.
	if stream := d.GetStream(); stream != 0 && ((*d.masterVolumeTimers_59ACE8).Timers[0].Flags&2 != 0 || d.fadeTimers_69F330.Timers[0].Flags&2 != 0 || d.volumeTimers_69F398.Timers[0].Flags&2 != 0) {
		d.ApplyDialogVolume_44D5C0(stream, int(*d.playingVolume_69F320))
	}
}

func (d *Dialog) ShutdownDialogAudio_44D8C0() {
	if *d.initialized_69F3F8 != 0 {
		d.ClearDialogRequest_44D8F0()
		d.closeDialogStream_44D640()
		d.UpdateDialogAudio_44D3A0()
		*d.initialized_69F3F8 = 0
	}
}

func (d *Dialog) closeDialogStream_44D640() {
	if stream := d.GetStream(); stream != 0 {
		stream.Close()
		d.SetStream(0)
	}
}

func (d *Dialog) openDialogStream_44D660(request dialogFile) bool {
	d.closeDialogStream_44D640()
	*d.usingCDInstallPath_5A4FE8 = 0
	file := request.filename()
	if !strings.Contains(file, ".") {
		file += ".wav"
	}
	path := filepath.Join(d.dir, file)
	stream := d.getDriver().OpenDialogStream(path)
	d.SetStream(stream)
	if stream != 0 {
		return true
	}
	if d.cdInstallDir == nil {
		return false
	}
	cdInstallPath := d.cdInstallDir()
	if cdInstallPath == "" {
		return false
	}
	*d.usingCDInstallPath_5A4FE8 = 1
	cdPath := filepath.Join(cdInstallPath, path)
	stream = d.getDriver().OpenDialogStream(cdPath)
	d.SetStream(stream)
	return stream != 0
}

func (d *Dialog) QueueDialogFile_44D900(file string, volume int) int {
	file, _, _ = strings.Cut(file, "\x00")
	return d.queueDialogFile_44D900(dialogFile{name: file}, volume)
}

// QueueDialogFileRef_44D900 borrows the native filename reference. The caller
// keeps it valid through playback. 0044D660 reads the filename at stream open.
func (d *Dialog) QueueDialogFileRef_44D900(file *byte, volume int) int {
	return d.queueDialogFile_44D900(dialogFile{ref: file}, volume)
}

func (d *Dialog) queueDialogFile_44D900(file dialogFile, volume int) int {
	if *d.enabled_5A4FE0 == 0 || file == (dialogFile{}) {
		return 1
	}
	d.requestedFile_69F32C = file
	d.requestedVolume_69F328 = uint32(min(int32(volume), 100))
	return 1
}

func (d *Dialog) startDialogStream_44D7E0(volume int) int {
	stream := d.GetStream()
	if stream == 0 {
		return 0
	}
	d.ApplyDialogVolume_44D5C0(stream, volume)
	// 0044D7F4 reads the current handle after the volume callback.
	d.GetStream().Start()
	return 1
}
