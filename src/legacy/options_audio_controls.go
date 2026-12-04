package legacy

import (
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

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
	variant, _ := GetServer().S().Strings().GetVariantInFile(strman.ID(alloc.GoString(key)), source)
	*counter = uint32(int32(*counter) % 3)
	Dialogs.QueueDialogFile_44D900(variant.Str2, 100)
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
