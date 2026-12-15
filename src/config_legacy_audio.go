package opennox

import (
	"fmt"
	"strconv"

	"github.com/opennox/libs/cfg"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/timer"
)

type VolumeControl int

const VolumeMax = 0x4000

const (
	VolumeFX     VolumeControl = iota // GAME.EXE 005ACDA8.
	VolumeDialog                      // GAME.EXE 005ACDAC.
	VolumeMusic                       // GAME.EXE 005ACDB0.
	configuredAudioChannelCount
)

const configuredAudioVolumesOffset_5ACDA8 = 0x5ACDA8 - 0x587000

// GAME.EXE 00432CB0 calls the PE32 atoi at 004023C2 before clamping to 0..0x4000.
func applyLegacyAudioVolume_432CB0(setting cfg.KeyValue, channel VolumeControl) error {
	if setting.Value == "" {
		return fmt.Errorf("cannot parse %s: missing volume", setting.Key)
	}
	volume, _, _ := legacycrt.ScanDecimalInt32(setting.Value)
	setConfiguredVolume_486670(int(min(max(volume, 0), VolumeMax)), channel)
	return nil
}

func setConfiguredVolume_486670(volume int, channel VolumeControl) {
	if channel >= VolumeFX && channel < configuredAudioChannelCount {
		*memmap.PtrInt32(0x587000, configuredAudioVolumesOffset_5ACDA8+4*uintptr(channel)) = int32(volume)
	}
}

func configuredVolume_4866A0(channel VolumeControl) int {
	if channel >= VolumeFX && channel < configuredAudioChannelCount {
		return int(memmap.Int32(0x587000, configuredAudioVolumesOffset_5ACDA8+4*uintptr(channel)))
	}
	return VolumeMax
}

func configGetVolumeGain(channel VolumeControl) float32 {
	return float32(configuredVolume_4866A0(channel)) / float32(VolumeMax)
}

func writeLegacyAudioConfig(sect *cfg.Section) {
	effectsVolume := 0
	if legacy.EffectsAudioEnabled_453070() == 1 {
		effectsVolume = int((*timer.Timer)(legacy.EffectsVolumeTimers_5A601C()).Current >> 16)
	}
	sect.Set("FXVolume", strconv.Itoa(effectsVolume))

	dialogVolume := 0
	if legacy.DialogAudioEnabled_44D990() == 1 {
		dialogVolume = int((*timer.Timer)(legacy.DialogVolumeTimers_5A4FE4()).Current >> 16)
	}
	sect.Set("DialogVolume", strconv.Itoa(dialogVolume))

	musicVolume := 0
	if legacy.MusicEnabled_43DC30() == 1 {
		musicVolume = int((*timer.Timer)(legacy.MusicVolumeTimers_59DBEC()).Current >> 16)
	}
	sect.Set("MusicVolume", strconv.Itoa(musicVolume))
}
