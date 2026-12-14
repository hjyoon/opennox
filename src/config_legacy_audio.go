package opennox

import (
	"fmt"
	"strconv"

	"github.com/opennox/libs/cfg"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/timer"
)

func applyLegacyAudioVolume(kv cfg.KeyValue, channel VolumeControl) error {
	if err := configParseVolume(kv.Value, channel); err != nil {
		return fmt.Errorf("cannot parse %s: %w", kv.Key, err)
	}
	return nil
}

type VolumeControl int

const (
	VolumeMax = 0x4000
)

const (
	VolumeFX     = VolumeControl(0)
	VolumeDialog = VolumeControl(1)
	VolumeMusic  = VolumeControl(2)
)

func configParseVolume(val string, ind VolumeControl) error {
	v, err := strconv.ParseUint(val, 10, 32)
	if err != nil {
		return err
	}
	if v < 0 {
		v = 0
	} else if v > VolumeMax {
		v = VolumeMax
	}
	configSetVolume(int(v), ind)
	return nil
}

func configSetVolume(val int, ind VolumeControl) {
	switch ind {
	case VolumeFX:
		*memmap.PtrInt32(0x587000, 155048) = int32(val)
	case VolumeDialog:
		*memmap.PtrInt32(0x587000, 155052) = int32(val)
	case VolumeMusic:
		*memmap.PtrInt32(0x587000, 155056) = int32(val)
	}
}

func configGetVolume(ind VolumeControl) int {
	switch ind {
	case VolumeFX:
		return int(memmap.Int32(0x587000, 155048))
	case VolumeDialog:
		return int(memmap.Int32(0x587000, 155052))
	case VolumeMusic:
		return int(memmap.Int32(0x587000, 155056))
	}
	return VolumeMax
}

func configGetVolumeGain(ind VolumeControl) float32 {
	return float32(configGetVolume(ind)) / float32(VolumeMax)
}

func writeLegacyAudioConfig(sect *cfg.Section) {
	v := 0
	if legacy.EffectsAudioEnabled_453070() == 1 {
		v = int((*timer.Timer)(legacy.EffectsVolumeTimers_5A601C()).Current >> 16)
	}
	sect.Set("FXVolume", strconv.Itoa(v))

	v = 0
	if legacy.DialogAudioEnabled_44D990() == 1 {
		v = int((*timer.Timer)(legacy.DialogVolumeTimers_5A4FE4()).Current >> 16)
	}
	sect.Set("DialogVolume", strconv.Itoa(v))

	v = 0
	if legacy.MusicEnabled_43DC30() == 1 {
		v = int((*timer.Timer)(legacy.MusicVolumeTimers_59DBEC()).Current >> 16)
	}
	sect.Set("MusicVolume", strconv.Itoa(v))
}
