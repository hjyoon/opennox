package legacy

import (
	"errors"
	"fmt"
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy/music"
)

func saveMusicStateIO(cf *cryptfile.CryptFile, state *[4]uint32) error {
	for _, i := range [...]int{3, 2, 0, 1} {
		value, err := cf.ReadWriteU32(state[i])
		if err != nil {
			return err
		}
		state[i] = value
	}
	return nil
}

func saveClientMusicSection(cf *cryptfile.CryptFile) error {
	if cf == nil {
		return errors.New("music save data requires an open crypt file")
	}
	version, err := cf.ReadWriteU16(11)
	if err != nil {
		return err
	}
	if int16(version) > 11 {
		return fmt.Errorf("unsupported music save version %d", version)
	}
	online := noxflags.HasGame(noxflags.GameOnline)
	if int16(version) == 11 {
		enabled, err := cf.ReadWriteU8(byte(bool2int(!online)))
		if err != nil || enabled == 0 {
			return err
		}
	}
	var current [4]uint32
	var count uint32
	if !cf.ReadOnly() {
		*(*music.MusicState)(unsafe.Pointer(&current)) = MusicModule.GetCurrentBlock()
		count = clientAudioStorage.music_word_816368
	}
	if err := saveMusicStateIO(cf, &current); err != nil {
		return err
	}
	count, err = cf.ReadWriteU32(count)
	if err != nil {
		return err
	}
	const maxMusicFrames = 6
	if count > maxMusicFrames {
		return fmt.Errorf("invalid saved music count %d", count)
	}
	if cf.ReadOnly() {
		var frames [maxMusicFrames][4]uint32
		for i := range count {
			if err := saveMusicStateIO(cf, &frames[i]); err != nil {
				return err
			}
		}
		for i := range count {
			*(*[4]uint32)(game1MusicFrame(i)) = frames[i]
		}
		if !online {
			MusicModule.SetNextMusic(*(*music.MusicState)(unsafe.Pointer(&current)))
			clientAudioStorage.music_word_816368 = count
		}
	} else {
		for i := range count {
			if err := saveMusicStateIO(cf, (*[4]uint32)(game1MusicFrame(i))); err != nil {
				return err
			}
		}
	}
	return nil
}

func Sub_41C780(cf *cryptfile.CryptFile) error {
	return saveClientMusicSection(cf)
}
func game1MusicFrame(index uint32) unsafe.Pointer {
	return memmap.PtrOff(0x5D4594, 815772+uintptr(16*(index+6*uint32(clientAudioStorage.music_word_816372))))
}
