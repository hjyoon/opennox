package legacy

import (
	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/timer"
)

const (
	optionsEffectsChannel = iota
	optionsDialogChannel
	optionsMusicChannel
	optionsAudioChannelCount
)

const optionsFirstAudioSliderID = 351

const (
	optionsEffectsCheckboxID = 361 + iota
	optionsDialogCheckboxID
	optionsMusicCheckboxID
)

func optionsAudioVolumeTimer(channel int32) *timer.Timer {
	switch channel {
	case optionsEffectsChannel:
		return (*timer.Timer)(clientAudioStorage.effectsVolumeTimers_5A601C)
	case optionsDialogChannel:
		return (*timer.Timer)(audioPointers.dialogVolumeTimers_5A4FE4)
	default:
		return (*timer.Timer)(clientAudioStorage.musicVolumeTimers_59DBEC)
	}
}

func OptionsAudioCurrent4AA6B0(channel int32) uint32 {
	return optionsAudioVolumeTimer(channel).Current
}

func OptionsAudioEnabled4AA6B0(channel int32) int32 {
	switch channel {
	case optionsEffectsChannel:
		return int32(EffectsAudioEnabled_453070())
	case optionsDialogChannel:
		return int32(DialogAudioEnabled_44D990())
	default:
		return int32(MusicEnabled_43DC30())
	}
}

func activateOptionsAudioCheckbox(id int32) {
	switch id {
	case optionsEffectsCheckboxID:
		setAudioEffectsEnabled(uint32(bool2int(EffectsAudioEnabled_453070() != 1)))
	case optionsDialogCheckboxID:
		if DialogAudioEnabled_44D990() == 1 {
			DisableDialogAudio_44D960()
		} else {
			enableDialogAudio_44D970()
		}
	case optionsMusicCheckboxID:
		if MusicEnabled_43DC30() == 1 {
			DisableMusic_43DC00()
		} else {
			enableMusicAudio_43DC10()
			music := optionsAudioVolumeTimer(optionsMusicChannel)
			music.SetRaw(music.Current >> 16)
		}
	}
}

// changeOptionsAudioSlider shares the slider branches of GAME.EXE 004AABE0
// and 004ADF30. The event supplies a DWORD volume and a window reference.
func changeOptionsAudioSlider(event int, slider *gui.Window, volume uint32, checks *[optionsAudioChannelCount]*gui.Window) bool {
	channel := int32(slider.ID()) - optionsFirstAudioSliderID
	if channel < 0 || channel >= optionsAudioChannelCount ||
		(event == gui.EventSliderCommitted && channel == optionsMusicChannel) {
		return false
	}
	var active *gui.Window
	if event == gui.EventSliderChanged {
		active = GetClient().Cli().GUI.LeftButtonWindow
	}
	optionsAudioVolumeTimer(channel).SetRaw(volume)
	if channel == optionsEffectsChannel && active != nil && active.Parent() == slider {
		return true
	}
	enabled := OptionsAudioEnabled4AA6B0(channel)
	if (volume == 0 && enabled == 1) || (volume != 0 && enabled == 0) {
		checks[channel].DispatchInputEvent(gui.WindowKeyPress{Key: keybind.KeyEnter, Pressed: true})
	}
	if volume != 0 {
		switch channel {
		case optionsEffectsChannel:
			Nox_xxx_clientPlaySoundSpecial_452D80(sound.SoundLeverToggle, 100)
		case optionsDialogChannel:
			optionsDialogCycleNative4AA650()
		}
	}
	return true
}

func optionsDialogCycleNative4AA650() {
	if Dialogs.DialogAudioActive_44D930() {
		return
	}
	counter := memmap.PtrUint32(0x5D4594, 1309744)
	index := *counter
	if index >= 3 {
		return
	}
	key := (*byte)(*memmap.PtrPtr(0x587000, 172892+4*uintptr(index)))
	*counter = index + 1
	const source = `C:\\NoxPost\\src\\client\\shell\\Options.c`
	variant, _ := loadLocalizedVariant(strman.ID(alloc.GoString(key)), source)
	*counter = uint32(int32(*counter) % 3)
	Dialogs.QueueLocalizedDialog_44D900(variant, 100)
}

func enableMusicAudio_43DC10() uint32 {
	value := musicAudioDriverLegacyMirror()
	if value != 0 {
		clientAudioStorage.musicEnabled_59DBE4 = 1
	}
	return value
}

func enableDialogAudio_44D970() uint32 {
	value := dialogAudioDriverLegacyMirror_69F408()
	if value != 0 {
		briefingStorage.dialogEnabled_5A4FE0 = 1
	}
	return value
}
