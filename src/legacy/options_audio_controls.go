package legacy

import (
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func optionsDialogCycleNative4AA650() {
	if Dialogs.Sub_44D930() {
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
	Dialogs.PlayFile(variant.Str2, 100)
}

func enableMusicVolume() uint32 {
	value := musicAudioDriverLegacyMirror()
	if value != 0 {
		clientAudioStorage.musicEnabled_59DBE4 = 1
	}
	return value
}

func enableDialogVolume() uint32 {
	value := dialogAudioDriverLegacyMirror()
	if value != 0 {
		briefingStorage.dialogEnabled = 1
	}
	return value
}
