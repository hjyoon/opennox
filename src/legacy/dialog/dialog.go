package dialog

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/legacy/client/audio/ail"
	"github.com/opennox/opennox/v1/legacy/timer"
)

func NewDialog(
	dir string,
	enabled_5A4FE0 *uint32, playbackPhase_69F324 *uint32, musicPauseHeld_69F400 *uint32, usingCDInstallPath_5A4FE8 *uint32, initialized_69F3F8 *uint32, audioDriver_69F408 *ail.Driver,
	playingVolume_69F320 *uint32,
	getStrings func() *strman.StringManager,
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
		getStrings:                 getStrings,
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
	requestedFile_69F32C       string
	playingFile_69F390         string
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
	getStrings                 func() *strman.StringManager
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
		d.dir, *d.enabled_5A4FE0, d.requestedVolume_69F328, d.requestedFile_69F32C, d.playingFile_69F390, d.stream_69F404, *d.playbackPhase_69F324, *d.musicPauseHeld_69F400, *d.usingCDInstallPath_5A4FE8, *d.initialized_69F3F8, *d.audioDriver_69F408)
}

func (d *Dialog) IsInitialized() bool {
	return *d.initialized_69F3F8 != 0
}

func (d *Dialog) State() int {
	return int(*d.playbackPhase_69F324)
}

func (d *Dialog) RequestedFile() string {
	return d.requestedFile_69F32C
}

func (d *Dialog) CurrentPlayingFile() string {
	return d.playingFile_69F390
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
	if *d.enabled_5A4FE0 == 0 {
		return false
	}
	if d.requestedFile_69F32C != "" || d.GetStream() != 0 {
		return true
	}
	return false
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
	*d.playbackPhase_69F324 = 0
	d.playingFile_69F390 = ""
	d.requestedFile_69F32C = ""
	d.setInitWord_69F3FC(0)
	*d.musicPauseHeld_69F400 = 0
	*d.initialized_69F3F8 = 1

	v, ok := d.getStrings().GetVariantInFile("Con03B.scr:WorkerHurt", "C:\\NoxPost\\src\\client\\Audio\\AudDiag.c")
	if ok && v.Str2 != "" {
		d.QueueDialogFile_44D900(v.Str2, 0)
	}
	return 1
}

func (d *Dialog) ClearDialogRequest_44D8F0() {
	d.requestedFile_69F32C = ""
	d.playingFile_69F390 = ""
}

func (d *Dialog) ApplyDialogVolume_44D5C0(stream ail.Stream, dialogVolume int) {
	if stream != 0 {
		outputVolume := ((*d.masterVolumeTimers_59ACE8).Timers[0].Current >> 16) *
			((d.fadeTimers_69F330.Timers[0].Current >> 16) *
				((d.volumeTimers_69F398.Timers[0].Current >> 16) *
					uint32(dialogVolume) /
					0x4000) /
				0x4000) /
			0x4000
		d.fadeTimers_69F330.Timers[0].Flags &= 0xFFFFFFFD
		(*d.volumeControlTimers_5A4FE4).Timers[0].Flags &= 0xFFFFFFFD
		stream.SetVolume(int(127 * outputVolume / 100))
	}
}

func (d *Dialog) UpdateDialogAudio_44D3A0() {
	if *d.initialized_69F3F8 == 0 {
		return
	}
	previousStream := d.GetStream()
	switch *d.playbackPhase_69F324 {
	case 0:
		if d.requestedFile_69F32C != "" && *d.enabled_5A4FE0 != 0 {
			if !d.openDialogStream_44D660(d.requestedFile_69F32C) {
				d.requestedFile_69F32C = ""
			} else if *d.usingCDInstallPath_5A4FE8 == 0 || d.musicUsingCDInstallPath() == 0 || *d.musicPauseHeld_69F400 != 0 {
				*d.playbackPhase_69F324 = 2
			} else {
				*d.musicPauseHeld_69F400 = 1
				d.pushMusicPause()
				*d.playbackPhase_69F324 = 1
			}
		} else if *d.musicPauseHeld_69F400 != 0 {
			d.popMusicPause()
			*d.musicPauseHeld_69F400 = 0
		}
	case 1:
		if d.musicStreamActive() == false {
			*d.playbackPhase_69F324 = 2
		}
	case 2:
		d.fadeTimers_69F330.Timers[0].SetRaw(0x4000)
		if d.startDialogStream_44D7E0(int(d.requestedVolume_69F328)) == 0 {
			*d.playbackPhase_69F324 = 0
			d.requestedFile_69F32C = ""
		} else {
			*d.playbackPhase_69F324 = 3
			d.playingFile_69F390 = d.requestedFile_69F32C
			*d.playingVolume_69F320 = d.requestedVolume_69F328
		}
	case 3:
		if *d.enabled_5A4FE0 == 0 || d.playingFile_69F390 == "" || d.requestedFile_69F32C != d.playingFile_69F390 || d.GetStream() == 0 || d.GetStream().Status() == 2 {
			*d.playbackPhase_69F324 = 4
			d.fadeTimers_69F330.Timers[0].SetInterp(uint32(0))
		}
	case 4:
		if previousStream == 0 || previousStream.Status() == 2 || (d.fadeTimers_69F330.Timers[0].Current&0xFFFF0000) == 0 {
			d.closeDialogStream_44D640()
			*d.playbackPhase_69F324 = 0
			if *d.musicPauseHeld_69F400 != 0 {
				d.popMusicPause()
				*d.musicPauseHeld_69F400 = 0
			}
			if d.playingFile_69F390 == d.requestedFile_69F32C {
				d.requestedFile_69F32C = ""
			}
		}
	}
	d.volumeTimers_69F398.Update()
	d.fadeTimers_69F330.Update()
	if previousStream != 0 && ((*d.masterVolumeTimers_59ACE8).Timers[0].Flags&2 != 0 || d.fadeTimers_69F330.Timers[0].Flags&2 != 0 || d.volumeTimers_69F398.Timers[0].Flags&2 != 0) {
		d.ApplyDialogVolume_44D5C0(previousStream, int(*d.playingVolume_69F320))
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

func (d *Dialog) openDialogStream_44D660(file string) bool {
	d.closeDialogStream_44D640()
	*d.usingCDInstallPath_5A4FE8 = 0
	path := filepath.Join(d.dir, file)
	if !strings.Contains(path, ".") {
		path += ".wav"
	}
	stream := d.getDriver().OpenStream(path)
	d.SetStream(stream)
	if stream != 0 {
		return true
	}
	if d.cdInstallDir == nil {
		return true
	}
	cdInstallPath := d.cdInstallDir()
	if cdInstallPath == "" {
		return true
	}
	*d.usingCDInstallPath_5A4FE8 = 1
	cdPath := filepath.Join(cdInstallPath, path)
	stream = d.getDriver().OpenStream(cdPath)
	d.SetStream(stream)
	return stream != 0
}

func (d *Dialog) QueueDialogFile_44D900(file string, volume int) int {
	if *d.enabled_5A4FE0 == 0 || file == "" {
		return 1
	}
	if volume > 100 {
		volume = 100
	}
	d.requestedFile_69F32C = file
	d.requestedVolume_69F328 = uint32(volume)
	return 1
}

func (d *Dialog) startDialogStream_44D7E0(volume int) int {
	stream := d.GetStream()
	if stream == 0 {
		return 0
	}
	d.ApplyDialogVolume_44D5C0(stream, volume)
	stream.Start()
	return 1
}
