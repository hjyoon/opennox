package legacy

import (
	"fmt"
	"io"

	crypt "github.com/opennox/noxcrypt"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

const (
	savePreviewFileNameDefaultOffset_655304 = 527728 // GAME.EXE 0x41A006 reads the default first byte of the file name.
)
const (
	clientSaveSectionTableOffset_594A80 = 55936 // GAME.EXE 0x41A505 starts the table here.
	clientSaveSectionDescriptorSize     = 12    // PE32 label +0, section ID +4, transfer function +8.
	clientSaveInfoSectionID             = 1
)

func clientSaveSectionEntry(index int) (id uint32, present bool) {
	offset := clientSaveSectionTableOffset_594A80 + uintptr(index)*clientSaveSectionDescriptorSize
	return memmap.Uint32(0x587000, offset+4), memmap.Uint32(0x587000, offset) != 0
}

func readSaveSectionHeader(cf *cryptfile.CryptFile) (id uint32, size int64, err error) {
	id, err = cf.ReadU32()
	if err != nil || id == 0 {
		return id, 0, err
	}
	raw, err := cf.ReadAlignedU32()
	return id, int64(int32(raw)), err
}

func copyClientSavePath(buf []byte, path string) error {
	if len(path) >= len(buf) {
		return fmt.Errorf("player save path requires %d bytes", len(path)+1)
	}
	buf[copy(buf, path)] = 0
	return nil
}

func readPlayerSavePreview_41A000(path string, output *server.SaveGameInfo) error {
	output.FileNameBuf[0] = memmap.Uint8(0x5D4594, savePreviewFileNameDefaultOffset_655304)
	if err := cryptfile.OpenGlobal(path, cryptfile.ReadOnly, crypt.SaveKey); err != nil {
		return err
	}
	if err := readSavePreviewSections_41A03F(cryptfile.Global(), output); err != nil {
		return err
	}
	return copyClientSavePath(output.PathBuf[:], path)
}

func readSavePreviewSections_41A03F(cf *cryptfile.CryptFile, output *server.SaveGameInfo) error {
	// The original closes the stream before copying the caller's path.
	defer cryptfile.Close()
	for {
		id, size, err := readSaveSectionHeader(cf)
		if err != nil {
			return err
		}
		if id == 0 {
			return nil
		}
		if id != clientSaveInfoSectionID {
			if err := cf.Seek(size, io.SeekCurrent); err != nil {
				return err
			}
			continue
		}

		var info server.SaveGameInfo
		info.CopyPE32FieldsFrom(clientSaveFileInfo())
		_, first := clientSaveSectionEntry(0)
		_, second := clientSaveSectionEntry(1)
		if first && second {
			if err := saveFileInfoSection(cf, &info); err != nil {
				return err
			}
		} else if err := cf.Seek(size, io.SeekCurrent); err != nil {
			return err
		}
		output.CopyPE32FieldsFrom(&info)
	}
}

func loadClientSaveHeader(path string) error {
	if err := cryptfile.OpenGlobal(path, cryptfile.ReadOnly, crypt.SaveKey); err != nil {
		return err
	}
	if err := loadClientSaveSections_41A4CB(cryptfile.Global()); err != nil {
		return err
	}
	return copyClientSavePath(clientSaveFileInfo().PathBuf[:], path)
}

func loadClientSaveSections_41A4CB(cf *cryptfile.CryptFile) error {
	defer cryptfile.Close()
	ClearQuickbarSlots_4602F0()

	for {
		id, size, err := readSaveSectionHeader(cf)
		if err != nil {
			return err
		}
		if id == 0 {
			return nil
		}
		found := false
		for index := range clientSaveSections {
			sectionID, present := clientSaveSectionEntry(index)
			if !present {
				break
			}
			if id == sectionID {
				if err := clientSaveSections[index].transfer(cf); err != nil {
					return err
				}
				found = true
				break
			}
		}
		if !found {
			if err := cf.Seek(size, io.SeekCurrent); err != nil {
				return err
			}
		}
	}
}

// WriteClientPlayerSave_41CEE0 publishes the supplied record before opening
// the file and writes either every registered section or just the preview.
func WriteClientPlayerSave_41CEE0(input *server.SaveGameInfo, includeAllSections bool) error {
	info := clientSaveFileInfo()
	info.CopyPE32FieldsFrom(input)
	if err := cryptfile.OpenGlobal(info.Path(), cryptfile.WriteOnly, crypt.SaveKey); err != nil {
		return err
	}
	defer cryptfile.Close()
	cf := cryptfile.Global()
	for index := range clientSaveSections {
		id, present := clientSaveSectionEntry(index)
		if !present {
			break
		}
		if !includeAllSections && id != clientSaveInfoSectionID {
			continue
		}
		if err := cf.WriteU32(id); err != nil {
			return err
		}
		if err := writeClientSaveSectionPayload(cf, clientSaveSections[index].transfer); err != nil {
			return err
		}
	}
	return cf.WriteU32(0)
}

func ReadPlayerSavePreview_41A000(path string, info *server.SaveGameInfo) int {
	return bool2int(readPlayerSavePreview_41A000(path, info) == nil)
}

func LoadClientPlayerSave_41A480(path string) int {
	return bool2int(loadClientSaveHeader(path) == nil)
}
